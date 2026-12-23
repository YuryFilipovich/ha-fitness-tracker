// Package unchanged saves working out an answer that the page already has.
//
// An open page asks for the same few things every minute, and each of them goes
// through years of records. As long as nothing was saved and the day is the same, the
// answer cannot have changed.
package unchanged

import (
	"context"
	"net/http"
	"path"
	"strings"
	"sync"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
)

// answers are the last parts of the addresses this is for. Such an answer may depend
// only on the address, the login, the records and the date, not on the time of day.
var answers = map[string]bool{"progress": true, "household": true, "journeys": true, "island": true}

// maxKnown is far more than a household needs.
const maxKnown = 500

type question struct{ user, address string }

// given is an answer that was handed out, by its tag, and when it was true.
type given struct {
	tag     string
	version int64
	date    string
}

// Skip answers 304 in place of next if the page still has the right answer. version
// changes with every saved record, see store.Changes.
func Skip(version func(context.Context) (int64, error), today func() string, next http.Handler) http.Handler {
	var mu sync.Mutex
	known := map[question]given{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !answers[path.Base(r.URL.Path)] {
			next.ServeHTTP(w, r)
			return
		}
		// Both are read before the answer is worked out. If something is saved
		// meanwhile, the next request works it out again.
		date := today()
		now, err := version(r.Context())
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		user, _ := ingress.UserFrom(r.Context())
		q := question{user.ID, r.URL.RequestURI()}
		mu.Lock()
		last, ok := known[q]
		mu.Unlock()
		if ok && last.version == now && last.date == date && strings.TrimPrefix(r.Header.Get("If-None-Match"), "W/") == last.tag {
			w.Header().Set("ETag", last.tag)
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusNotModified)
			return
		}
		next.ServeHTTP(w, r)
		tag := w.Header().Get("ETag") // only a good answer has one
		if tag == "" {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if len(known) >= maxKnown {
			clear(known)
		}
		known[q] = given{tag, now, date}
	})
}
