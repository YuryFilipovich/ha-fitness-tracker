package styles

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

func TestOwnCSS(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO people (id, name, colour, ha_user_id) VALUES (1, 'Ann', '#ff7a1a', 'u1'), (2, 'Bob', '#ff7a1a', NULL)`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, db, true)
	h := ingress.Guard(ingress.SupervisorAddr, mux)
	call := func(user, method, person, css string, want int) string {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"css": css})
		r := httptest.NewRequest(method, "/api/people/"+person+"/css", strings.NewReader(string(body)))
		r.RemoteAddr = "172.30.32.2:1234"
		if user != "" {
			r.Header.Set("X-Remote-User-Id", user)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s for %s as %q got %d %s, want %d", method, person, user, w.Code, w.Body, want)
		}
		var got style
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got.CSS
	}

	if got := call("u1", "GET", "1", "", 200); got != "" {
		t.Errorf("before saving: %q", got)
	}
	call("u1", "PUT", "1", ".card { color: red }", 200)
	call("u1", "PUT", "1", ".card { color: blue }", 200)
	if got := call("u1", "GET", "1", "", 200); got != ".card { color: blue }" {
		t.Errorf("after saving: %q", got)
	}
	if got := call("u1", "GET", "2", "", 200); got != "" {
		t.Errorf("another person got %q", got)
	}
	// Another login, or none, cannot change Ann's look. Bob has no login.
	call("u2", "PUT", "1", "* { display: none }", 403)
	call("", "PUT", "1", "", 403)
	call("", "PUT", "2", "b{}", 200)
	call("u1", "PUT", "9", "b{}", 404)
	call("u1", "PUT", "1", strings.Repeat("a", maxCSS+1), 400)
	call("u1", "PUT", "1", " \n", 200)
	if got := call("u1", "GET", "1", "", 200); got != "" {
		t.Errorf("after going back: %q", got)
	}
}

func TestAllowed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "options.json")
	if !Allowed(path) {
		t.Error("no file switched it off")
	}
	for body, want := range map[string]bool{`{}`: true, `{"custom_css":true}`: true, `{"custom_css":false}`: false, `broken`: true} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if Allowed(path) != want {
			t.Errorf("%s: got %v", body, !want)
		}
	}
}
