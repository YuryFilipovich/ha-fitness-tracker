// Package ingress guards the web server and reads who is logged in.
//
// Home Assistant checks the login, then its Supervisor forwards the request
// from one fixed address and names the user in X-Remote-User-* headers. The
// Supervisor removes copies of those headers sent by a browser, so they can be
// trusted once the address has been checked.
// https://contributors.home-assistant.io/apps/guides/ingress/
package ingress

import (
	"context"
	"net/http"
	"net/netip"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

// SupervisorAddr is the only address that may reach the app.
var SupervisorAddr = netip.MustParseAddr("172.30.32.2")

// User is the Home Assistant account behind a request.
type User struct {
	ID   string `json:"id"`
	Name string `json:"name"` // display name, else username, else empty
}

type userKey struct{}

// Guard refuses requests that do not come from allowed, refuses writes started
// by another website, and stores the user in the request context. Another port of the
// same machine counts as another website too.
func Guard(allowed netip.Addr, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		peer, err := netip.ParseAddrPort(r.RemoteAddr)
		if err != nil || peer.Addr().Unmap() != allowed {
			web.Error(w, http.StatusForbidden, "Open this app from Home Assistant.")
			return
		}
		site := r.Header.Get("Sec-Fetch-Site") // older browsers send none
		if r.Method != http.MethodGet && r.Method != http.MethodHead && (site == "cross-site" || site == "same-site") {
			web.Error(w, http.StatusForbidden, "Requests from other websites are not accepted.")
			return
		}
		if id := r.Header.Get("X-Remote-User-Id"); id != "" {
			u := User{ID: id, Name: r.Header.Get("X-Remote-User-Display-Name")}
			if u.Name == "" {
				u.Name = r.Header.Get("X-Remote-User-Name")
			}
			r = r.WithContext(context.WithValue(r.Context(), userKey{}, u))
		}
		next.ServeHTTP(w, r)
	})
}

// UserFrom returns the logged-in user, or false if Home Assistant sent none.
func UserFrom(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userKey{}).(User)
	return u, ok
}
