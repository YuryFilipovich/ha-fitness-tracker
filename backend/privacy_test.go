package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/badges"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/body"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/daysoff"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/exercises"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/export"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/goals"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/home"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/household"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/imports"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/island"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/journey"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/metrics"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/running"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/wrapped"
)

// scales answers the sensor template.
type scales map[string]metrics.SensorState

func (s scales) Template(context.Context, string) (string, error) {
	for id, x := range s {
		x.Changed, x.Reported = "2027-12-17T08:00:00Z", "2027-12-17T08:00:00Z"
		s[id] = x
	}
	out, err := json.Marshal(map[string]any{"started": "2027-12-01T00:00:00Z", "sensors": s})
	return string(out), err
}

// Weight, body fat, waist and the reasons of days off may reach only the login they belong to. This goes through every
// address that hands out records, so it fails if any of them starts to include them.
func TestPrivateRecordsReachOnlyTheirOwner(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO people (id, name, colour, ha_user_id) VALUES
		(1, 'Ann', '#ffffff', 'ann'), (2, 'Bob', '#ffffff', 'bob'), (3, 'Cleo', '#ffffff', NULL)`); err != nil {
		t.Fatal(err)
	}
	now := func() time.Time { return time.Date(2027, 12, 20, 12, 0, 0, 0, time.UTC) }
	mux := http.NewServeMux()
	people.Register(mux, db, nil, now)
	exercises.Register(mux, db, now)
	progress.Register(mux, db, now)
	wrapped.Register(mux, db, now)
	running.Register(mux, db, now)
	household.Register(mux, db, now)
	badges.Register(mux, db, now)
	export.Register(mux, db, now)
	goals.Register(mux, db, now)
	journey.Register(mux, db, now, journey.NewServices("", ""))
	island.Register(mux, db, now)
	scale := scales{"sensor.example_weight": {State: "87.654", Unit: "kg", Date: "2027-12-17T07:00:00Z"}, "sensor.example_body_fat": {State: "31.7", Unit: "%", Date: "2027-12-17T07:00:00Z"}}
	body.New(db, scale, now).Register(mux)
	daysoff.Register(mux, db, now)
	imports.Register(mux, db, now)
	metrics.New(db, nil, now).Register(mux)
	home.New(db, ha.New("http://127.0.0.1:1/", ""), now).Register(mux)
	h := ingress.Guard(ingress.SupervisorAddr, mux)
	call := func(user, method, path, in string) (int, string) {
		t.Helper()
		r := httptest.NewRequest(method, "/api/"+path, strings.NewReader(in))
		r.RemoteAddr = "172.30.32.2:1234"
		if user != "" {
			r.Header.Set("X-Remote-User-Id", user)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		out := w.Body.Bytes()
		if w.Header().Get("Content-Type") != "application/zip" {
			return w.Code, string(out)
		}
		archive, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
		if err != nil {
			t.Fatal(err)
		}
		var all strings.Builder
		for _, f := range archive.File {
			in, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			text, _ := io.ReadAll(in)
			all.WriteString(f.Name + "\n" + string(text))
		}
		return w.Code, all.String()
	}
	// Numbers that appear nowhere else, in the stored unit and as they are shown.
	holds := func(out string) bool {
		for _, secret := range []string{"87654", "87.654", "9137", "913.7", "317", "31.7", "sensor.example_weight", "sensor.example_body_fat", "measurements.csv"} {
			if strings.Contains(out, secret) {
				return true
			}
		}
		return false
	}

	if code, out := call("ann", "PUT", "people/1/body", `{"on":true}`); code != 200 {
		t.Fatal(code, out)
	}
	if code, out := call("ann", "PUT", "people/1/body/2027-12-19", `{"weight_g":87654,"waist_mm":913}`); code != 200 || !strings.Contains(out, "87654") {
		t.Fatal(code, out)
	}
	if code, out := call("ann", "PUT", "people/1/body/sensors", `{"weight":"sensor.example_weight","fat":"sensor.example_body_fat"}`); code != 200 || !strings.Contains(out, `"date":"2027-12-17","weight_g":87654,"waist_mm":null,"fat_permille":317,"weight_auto":true,"fat_auto":true`) {
		t.Fatal(code, out)
	}
	// Why a day was off is private in the same way. That it was off is not.
	reasons := func(out string) bool { return strings.Contains(out, "sick") || strings.Contains(out, "holiday") }
	if code, out := call("ann", "PUT", "people/1/days-off", `{"days":{"2027-12-18":"sick","2027-12-24":"holiday"}}`); code != 200 || !reasons(out) {
		t.Fatal(code, out)
	}
	if _, out := call("ann", "GET", "people/1/export", ""); !strings.Contains(out, "days_off.csv\n\uFEFFdate,reason\n2027-12-18,sick\n") {
		t.Errorf("own export: %s", out)
	}
	if _, out := call("ann", "GET", "people/1/export", ""); !strings.Contains(out, "measurements.csv\n\uFEFFdate,weight_kg,waist_cm,body_fat_percent\n2027-12-17,87.654,,31.7\n2027-12-19,87.654,91.3,\n") {
		t.Errorf("own export: %s", out)
	}

	strangers := func(when string) {
		t.Helper()
		for _, user := range []string{"bob", "cleo", ""} {
			for _, c := range [][3]string{
				{"GET", "people/1/body", ""}, {"PUT", "people/1/body", `{"on":false}`}, {"DELETE", "people/1/body", ""},
				{"PUT", "people/1/body/2027-12-19", `{"weight_g":60000}`}, {"GET", "people/3/body", ""},
				{"PUT", "people/1/body/sensors", `{"weight":"","fat":""}`},
			} {
				if code, out := call(user, c[0], c[1], c[2]); code != 403 || holds(out) {
					t.Errorf("%s: %q %s %s got %d %s", when, user, c[0], c[1], code, out)
				}
			}
			if code, out := call(user, "PUT", "people/1/days-off", `{"days":{"2027-12-18":null}}`); code != 403 {
				t.Errorf("%s: %q removed a day off: %d %s", when, user, code, out)
			}
			if _, out := call(user, "GET", "people/1/days-off", ""); !strings.Contains(out, `{"date":"2027-12-18","reason":null}`) {
				t.Errorf("%s: %q sees days off as %s", when, user, out)
			}
			for _, path := range []string{
				"people/1/days-off", "me", "people", "people/1/progress", "people/1/progress/2027-12-18", "people/1/wrapped?year=2027", "people/1/household", "people/2/household",
				"people/1/badges", "people/1/running", "people/1/export", "people/1/weekly-goals", "people/1/imports",
				"people/1/exercises", "people/1/exercise-days/2027-12-19", "people/1/days", "people/1/sensor-status",
				"people/1/home", "people/1/island", "people/1/weekly", "people/1/journeys", "people/2/journeys", "people/1/weeks/2027-12-13",
			} {
				if code, out := call(user, "GET", path, ""); code != 200 || holds(out) || reasons(out) {
					t.Errorf("%s: %q at %s got %d %s", when, user, path, code, out)
				}
			}
		}
	}
	strangers("linked")

	// Ann opens the app as Cleo for a while, and Bob takes the free profile.
	call("ann", "PUT", "me", `{"person_id":3}`)
	if code, _ := call("ann", "GET", "people/1/body", ""); code != 403 {
		t.Errorf("an unlinked profile opened: %d", code)
	}
	if code, _ := call("bob", "PUT", "me", `{"person_id":1}`); code != 200 {
		t.Fatalf("bob could not take the profile: %d", code)
	}
	call("bob", "PUT", "people/1/body", `{"on":true}`)
	if _, out := call("bob", "GET", "people/1/days-off", ""); reasons(out) || !strings.Contains(out, "2027-12-18") {
		t.Errorf("reasons of a profile that changed hands: %s", out)
	}
	if code, out := call("bob", "GET", "people/1/body", ""); code != 200 || holds(out) || !strings.Contains(out, `"saved":0`) {
		t.Errorf("a profile that changed hands: %d %s", code, out)
	}
	call("bob", "PUT", "people/1/body/2027-12-19", `{"weight_g":70000}`)
	call("bob", "DELETE", "people/1/body", "")
	if _, out := call("bob", "GET", "people/1/export", ""); strings.Contains(out, "87.654") {
		t.Error("the export of a profile that changed hands holds the old measurements")
	}

	// Back at home everything is still there.
	call("bob", "PUT", "me", `{"person_id":2}`)
	call("ann", "PUT", "me", `{"person_id":1}`)
	if _, out := call("ann", "GET", "people/1/body", ""); !strings.Contains(out, "87654") {
		t.Errorf("after linking again: %s", out)
	}
	if _, out := call("ann", "GET", "people/1/days-off", ""); !strings.Contains(out, "sick") {
		t.Errorf("reasons after linking again: %s", out)
	}
	strangers("linked again")

	// Switched off, nothing is handed out, but it is kept.
	if _, out := call("ann", "PUT", "people/1/body", `{"on":false}`); strings.Contains(out, "2027-12-1") || !strings.Contains(out, `"saved":2`) {
		t.Errorf("switched off: %s", out)
	}
	for _, c := range []struct {
		in   string
		want int
	}{
		{`{"weight_g":805}`, 400}, {`{"waist_mm":85}`, 400}, {`{"fat_permille":12}`, 400}, {`{"fat_permille":751}`, 400},
		{`{"weight_g":80500}`, 200}, {`{"waist_mm":null}`, 200}, {`{"weight_g":null}`, 200},
	} {
		if code, _ := call("ann", "PUT", "people/1/body/2027-12-19", c.in); code != c.want {
			t.Errorf("%s got %d", c.in, code)
		}
	}
	if code, _ := call("ann", "PUT", "people/1/body/2027-12-21", `{"weight_g":80500}`); code != 400 {
		t.Errorf("a future day got %d", code)
	}
	if _, out := call("ann", "GET", "people/1/body", ""); !strings.Contains(out, `"saved":1`) {
		t.Errorf("an empty day stays: %s", out)
	}
}
