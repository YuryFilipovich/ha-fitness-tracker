package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/household"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/island"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/journey"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/metrics"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/unchanged"
)

// An answer may only be skipped while it is still right: after anything was saved, on a
// new day and for another login it is worked out again.
func TestUnchangedAnswersAreSkipped(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	changes, err := store.Watch(db)
	if err != nil {
		t.Fatal(err)
	}
	defer changes.Close()
	if _, err := db.Exec(`INSERT INTO people (id, name, colour, ha_user_id) VALUES (1, 'Ann', '#ffffff', 'ann'), (2, 'Bob', '#ffffff', 'bob');
		INSERT INTO household_members VALUES (1, ''), (2, '');
		INSERT INTO journey_settings VALUES (1, 1, NULL);
		INSERT INTO daily_metrics (person_id, date, steps_auto) VALUES (1, '2027-03-01', 9000)`); err != nil {
		t.Fatal(err)
	}
	clock := time.Date(2027, 3, 2, 7, 0, 0, 0, time.UTC)
	now := func() time.Time { return clock }
	mux := http.NewServeMux()
	progress.Register(mux, db, now)
	household.Register(mux, db, now)
	journey.Register(mux, db, now, journey.NewServices("", ""))
	island.Register(mux, db, now)
	metrics.New(db, nil, now).Register(mux)
	worked := 0
	h := ingress.Guard(ingress.SupervisorAddr, unchanged.Skip(changes.Version, func() string { return day.Of(clock) },
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			worked++
			mux.ServeHTTP(w, r)
		})))
	call := func(user, method, path, tag, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/people/1/"+path, strings.NewReader(body))
		r.RemoteAddr = "172.30.32.2:1234"
		r.Header.Set("X-Remote-User-Id", user)
		if tag != "" {
			r.Header.Set("If-None-Match", tag)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, path := range []string{"progress", "household", "journeys", "island"} {
		clock = time.Date(2027, 3, 2, 7, 0, 0, 0, time.UTC)
		first := call("ann", "GET", path, "", "")
		tag := first.Header().Get("ETag")
		if first.Code != 200 || tag == "" {
			t.Fatalf("%s: %d %q", path, first.Code, tag)
		}
		// These answers may not depend on the time of day.
		clock = clock.Add(14 * time.Hour)
		if later := call("ann", "GET", path, "", ""); later.Header().Get("ETag") != tag {
			t.Errorf("%s changes during the day", path)
		}
		worked = 0
		if same := call("ann", "GET", path, "W/"+tag, ""); same.Code != 304 || same.Body.Len() != 0 || worked != 0 {
			t.Errorf("%s, nothing saved: %d, worked out %d times", path, same.Code, worked)
		}
		if other := call("ann", "GET", path, `"older"`, ""); other.Code != 200 || worked != 1 {
			t.Errorf("%s, the page has something else: %d", path, other.Code)
		}
		if bob := call("bob", "GET", path, tag, ""); worked != 2 {
			t.Errorf("%s, another login: %d", path, bob.Code)
		}
		call("ann", "PUT", "days/2027-03-01", "", `{"steps":12000}`)
		worked = 0
		if call("ann", "GET", path, tag, ""); worked != 1 {
			t.Errorf("%s was not worked out again after a change", path)
		}
		tag = call("ann", "GET", path, "", "").Header().Get("ETag")
		clock = clock.Add(5 * time.Hour)
		if next := call("ann", "GET", path, tag, ""); next.Code != 200 {
			t.Errorf("%s on the next day: %d", path, next.Code)
		}
		call("ann", "PUT", "days/2027-03-01", "", `{"steps":null}`)
	}
}

// A page that was closed meanwhile is no error for the log, and what others get stays right.
func TestClosedPageLeavesNothingBehind(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	changes, err := store.Watch(db)
	if err != nil {
		t.Fatal(err)
	}
	defer changes.Close()
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'Ann', '#ffffff')`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	progress.Register(mux, db, time.Now)
	h := unchanged.Skip(changes.Version, func() string { return day.Of(time.Now()) }, mux)
	closed, cancel := context.WithCancel(context.Background())
	cancel()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/people/1/progress", nil).WithContext(closed))
	for range 2 {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/people/1/progress", nil))
		if w.Code != 200 || w.Body.Len() == 0 {
			t.Errorf("%d %s", w.Code, w.Body)
		}
	}
}
