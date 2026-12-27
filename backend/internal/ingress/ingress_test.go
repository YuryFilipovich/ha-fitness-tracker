package ingress

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuard(t *testing.T) {
	var got User
	var known bool
	h := Guard(SupervisorAddr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, known = UserFrom(r.Context())
	}))
	call := func(method, addr string, headers map[string]string) int {
		got, known = User{}, false
		r := httptest.NewRequest(method, "/", nil)
		r.RemoteAddr = addr
		for k, v := range headers {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}

	for _, addr := range []string{"172.30.32.1:1", "172.30.33.5:1", "127.0.0.1:1", "[::1]:1", "bad"} {
		// X-Forwarded-For must not open the door.
		if code := call("GET", addr, map[string]string{"X-Forwarded-For": "172.30.32.2"}); code != 403 {
			t.Errorf("%s got %d, want 403", addr, code)
		}
	}
	for _, addr := range []string{"172.30.32.2:1", "[::ffff:172.30.32.2]:1"} {
		if code := call("GET", addr, nil); code != 200 || known {
			t.Errorf("%s got %d, known %v", addr, code, known)
		}
	}
	call("GET", "172.30.32.2:1", map[string]string{"X-Remote-User-Id": "u1", "X-Remote-User-Name": "login", "X-Remote-User-Display-Name": "Zoë"})
	if got != (User{"u1", "Zoë"}) {
		t.Errorf("user = %+v", got)
	}
	call("GET", "172.30.32.2:1", map[string]string{"X-Remote-User-Id": "u1", "X-Remote-User-Name": "login"})
	if got.Name != "login" {
		t.Errorf("name without display name = %q", got.Name)
	}
	for _, site := range []string{"cross-site", "same-site"} {
		if code := call("POST", "172.30.32.2:1", map[string]string{"Sec-Fetch-Site": site}); code != 403 {
			t.Errorf("%s POST got %d", site, code)
		}
	}
	if code := call("POST", "172.30.32.2:1", map[string]string{"Sec-Fetch-Site": "same-origin"}); code != 200 {
		t.Errorf("same-origin POST got %d", code)
	}
}

func TestGuardSecret(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	call := func(guard http.Handler, addr, sent string) (int, string) {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = addr
		r.Header.Set("X-Remote-User-Id", "u1")
		if sent != "" {
			r.Header.Set(SecretHeader, sent)
		}
		w := httptest.NewRecorder()
		guard.ServeHTTP(w, r)
		return w.Code, w.Header().Get("X-User")
	}
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, _ := UserFrom(r.Context())
		w.Header().Set("X-User", u.ID)
	})
	h := GuardSecret(secret, inner)
	if code, user := call(h, "192.168.1.5:1", secret); code != 200 || user != "u1" {
		t.Errorf("the right secret got %d %q", code, user)
	}
	// Not even the Supervisor's address helps without the secret.
	for _, sent := range []string{"", "wrong", secret + "0"} {
		if code, _ := call(h, SupervisorAddr.String()+":1", sent); code != 403 {
			t.Errorf("secret %q got %d, want 403", sent, code)
		}
	}
	if code, _ := call(GuardSecret("", inner), "192.168.1.5:1", ""); code != 403 {
		t.Errorf("an empty secret got %d, want 403", code)
	}
	// In a Home Assistant app a secret is no way around the address.
	if code, _ := call(Guard(SupervisorAddr, inner), "192.168.1.5:1", secret); code != 403 {
		t.Errorf("a secret from a wrong address got %d, want 403", code)
	}
}
