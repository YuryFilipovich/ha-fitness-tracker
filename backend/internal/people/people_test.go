package people

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

type noSensors struct{}

func (noSensors) Sensors(context.Context) ([]ha.State, error) { return nil, errors.New("down") }

// newCaller returns a function that calls the API as the given login.
func newCaller(t *testing.T, now time.Time) func(user, method, path, body string) (int, map[string]any) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	mux := http.NewServeMux()
	Register(mux, db, noSensors{}, func() time.Time { return now })
	h := ingress.Guard(ingress.SupervisorAddr, mux)
	return func(user, method, path, body string) (int, map[string]any) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.RemoteAddr = "172.30.32.2:1234"
		if user != "" {
			r.Header.Set("X-Remote-User-Id", user)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var v any
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		if list, ok := v.([]any); ok {
			v = map[string]any{"list": list}
		}
		return w.Code, v.(map[string]any)
	}
}

func TestPeopleAndGoals(t *testing.T) {
	call := newCaller(t, time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC))
	code, p := call("u1", "POST", "/api/people", `{"name":" Ann ","colour":"#ff7a1a","step_sensor":"sensor.example_steps","step_goal":5000000}`)
	if code != 201 || p["name"] != "Ann" || p["goal_year"] != 2027.0 || p["step_goal"] != 5e6 {
		t.Fatalf("create: %d %v", code, p)
	}
	for _, bad := range []string{
		`{"name":"","colour":"#ff7a1a"}`,
		`{"name":"Bob","colour":"red"}`,
		`{"name":"Bob","colour":"#ff7a1a","step_sensor":"light.kitchen"}`,
		`{"name":"Bob","colour":"#ff7a1a","step_goal":0}`,
		`{"name":"Bob","colour":"#ff7a1a","typo":1}`,
	} {
		if code, _ := call("u1", "POST", "/api/people", bad); code != 400 {
			t.Errorf("%s got %d, want 400", bad, code)
		}
	}
	if code, _ := call("u1", "POST", "/api/people", `{"name":"ANN","colour":"#ff7a1a"}`); code != 409 {
		t.Errorf("same name got %d", code)
	}
	// Switching the goal off removes it.
	if code, _ := call("u1", "PUT", "/api/people/1", `{"name":"Ann","colour":"#00aa88","step_goal":null}`); code != 200 {
		t.Fatalf("update got %d", code)
	}
	_, list := call("u1", "GET", "/api/people", "")
	got := list["list"].([]any)[0].(map[string]any)
	if got["step_goal"] != nil || got["colour"] != "#00aa88" || got["step_sensor"] != "" {
		t.Errorf("after update: %v", got)
	}
	if code, _ := call("u1", "PUT", "/api/people/9", `{"name":"Zed","colour":"#00aa88"}`); code != 404 {
		t.Errorf("missing person got %d", code)
	}
}

func TestGoalYearFollowsWarsawNewYear(t *testing.T) {
	call := newCaller(t, time.Date(2027, 12, 31, 23, 30, 0, 0, time.UTC))
	if _, p := call("", "POST", "/api/people", `{"name":"Ann","colour":"#ff7a1a"}`); p["goal_year"] != 2028.0 {
		t.Errorf("goal year = %v", p["goal_year"])
	}
}

func TestLoginLink(t *testing.T) {
	call := newCaller(t, time.Now())
	call("u1", "POST", "/api/people", `{"name":"Ann","colour":"#ff7a1a"}`)
	call("u1", "POST", "/api/people", `{"name":"Bob","colour":"#ff7a1a"}`)

	if _, me := call("", "GET", "/api/me", ""); me["user"] != nil || me["person_id"] != nil {
		t.Errorf("no login: %v", me)
	}
	if code, _ := call("", "PUT", "/api/me", `{"person_id":1}`); code != 409 {
		t.Errorf("link without login got %d", code)
	}
	if _, me := call("u1", "GET", "/api/me", ""); me["user"] == nil || me["person_id"] != nil {
		t.Errorf("before link: %v", me)
	}
	if code, _ := call("u1", "PUT", "/api/me", `{"person_id":1}`); code != 200 {
		t.Fatalf("link got %d", code)
	}
	if code, _ := call("u2", "PUT", "/api/me", `{"person_id":1}`); code != 409 {
		t.Errorf("taking another login's profile got %d", code)
	}
	if code, _ := call("u1", "PUT", "/api/me", `{"person_id":99}`); code != 409 {
		t.Errorf("linking a missing person got %d", code)
	}
	if _, me := call("u1", "GET", "/api/me", ""); me["person_id"] != 1.0 {
		t.Errorf("a failed link changed the old one: %v", me)
	}
	if code, _ := call("u1", "PUT", "/api/me", `{"person_id":2}`); code != 200 {
		t.Fatalf("moving the link got %d", code)
	}
	if code, _ := call("u2", "PUT", "/api/me", `{"person_id":1}`); code != 200 {
		t.Errorf("linking the freed profile got %d", code)
	}
}

func TestSensorListFailureIsReported(t *testing.T) {
	call := newCaller(t, time.Now())
	if code, body := call("u1", "GET", "/api/sensors", ""); code != web.StatusElsewhere || body["error"] == "" {
		t.Errorf("got %d %v", code, body)
	}
}

func TestRunningIsOnUntilSwitchedOff(t *testing.T) {
	call := newCaller(t, time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC))
	if _, p := call("", "POST", "/api/people", `{"name":"Ann","colour":"#ff7a1a"}`); p["running"] != true {
		t.Fatalf("created: %v", p)
	}
	if code, p := call("", "PUT", "/api/people/1/running", `{"running":false}`); code != 200 || p["running"] != false {
		t.Fatalf("switch: %d %v", code, p)
	}
	// Changing something else leaves it alone.
	if code, p := call("", "PUT", "/api/people/1", `{"name":"Anna","colour":"#ff7a1a"}`); code != 200 || p["running"] != false {
		t.Errorf("edit: %d %v", code, p)
	}
	if code, _ := call("", "PUT", "/api/people/1/running", `{}`); code != 400 {
		t.Errorf("empty request: %d", code)
	}
	if code, _ := call("", "PUT", "/api/people/9/running", `{"running":true}`); code != 404 {
		t.Errorf("unknown person: %d", code)
	}
}

func TestUnitsBelongToThePerson(t *testing.T) {
	call := newCaller(t, time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC))
	_, p := call("u1", "POST", "/api/people", `{"name":"Ann","colour":"#ff7a1a"}`)
	if p["distance_unit"] != "km" || p["weight_unit"] != "kg" {
		t.Fatalf("a new person: %v", p)
	}
	call("u1", "PUT", "/api/me", `{"person_id":1}`)
	if code, _ := call("u2", "PUT", "/api/people/1/units", `{"distance_unit":"mi","weight_unit":"lb"}`); code != 403 {
		t.Errorf("someone else got %d", code)
	}
	for _, bad := range []string{`{}`, `{"distance_unit":"ft","weight_unit":"lb"}`, `{"distance_unit":"mi"}`} {
		if code, _ := call("u1", "PUT", "/api/people/1/units", bad); code != 400 {
			t.Errorf("%s got %d", bad, code)
		}
	}
	if code, _ := call("u1", "PUT", "/api/people/1/units", `{"distance_unit":"mi","weight_unit":"kg"}`); code != 200 {
		t.Fatalf("units got %d", code)
	}
	// Editing the profile keeps them.
	if _, p := call("u1", "PUT", "/api/people/1", `{"name":"Anna","colour":"#ff7a1a"}`); p["distance_unit"] != "mi" || p["weight_unit"] != "kg" {
		t.Errorf("after an edit: %v", p)
	}
	_, list := call("u1", "GET", "/api/people", "")
	if p := list["list"].([]any)[0].(map[string]any); p["distance_unit"] != "mi" {
		t.Errorf("list: %v", p)
	}
}

func TestDistanceText(t *testing.T) {
	for want, u := range map[string]Units{"12.3 km": {"km", "kg"}, "7.7 mi": {"mi", "kg"}} {
		if got := u.DistanceText(12340); got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}
