package body

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/metrics"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

const weightID, fatID = "sensor.example_weight", "sensor.example_body_fat"

type world struct {
	t       *testing.T
	db      *sql.DB
	s       *Service
	h       http.Handler
	now     time.Time
	started time.Time
	sensors map[string]metrics.SensorState
}

func (w *world) Template(context.Context, string) (string, error) {
	out, err := json.Marshal(map[string]any{"started": w.started.Format(time.RFC3339Nano), "sensors": w.sensors})
	return string(out), err
}

func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, day.Location())
	if err != nil {
		panic(err)
	}
	return t
}

func newWorld(t *testing.T) *world {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`INSERT INTO people (id, name, colour, ha_user_id) VALUES (1, 'Ann', '#ffffff', 'ann')`); err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, db: db, now: at("2027-03-10 12:00"), started: at("2027-03-01 00:00"), sensors: map[string]metrics.SensorState{}}
	w.s = New(db, w, func() time.Time { return w.now })
	mux := http.NewServeMux()
	w.s.Register(mux)
	w.h = ingress.Guard(ingress.SupervisorAddr, mux)
	w.ok("PUT", "", `{"on":true}`)
	return w
}

func (w *world) ok(method, path, in string) {
	w.t.Helper()
	r := httptest.NewRequest(method, "/api/people/1/body"+path, strings.NewReader(in))
	r.RemoteAddr = "172.30.32.2:1234"
	r.Header.Set("X-Remote-User-Id", "ann")
	out := httptest.NewRecorder()
	w.h.ServeHTTP(out, r)
	if out.Code != 200 {
		w.t.Fatalf("%s %s: %d %s", path, in, out.Code, out.Body)
	}
}

// send is the phone sending a value, read right away. measured is empty for an iPhone.
func (w *world) send(when, id, value, unit, measured string) {
	w.t.Helper()
	w.now = at(when)
	stamp := w.now.Format(time.RFC3339Nano)
	s := w.sensors[id]
	if s.State != value {
		s = metrics.SensorState{State: value, Unit: unit, Changed: stamp}
	}
	s.Reported = stamp
	s.Date = ""
	if measured != "" {
		s.Date = at(measured).UTC().Format(time.RFC3339Nano)
	}
	w.sensors[id] = s
	w.poll()
}

// restart shows every sensor with new times and the given value, like Home Assistant does.
func (w *world) restart(when, id, value string) {
	w.t.Helper()
	w.now = at(when)
	w.started = w.now
	s := w.sensors[id]
	s.State = value
	s.Changed = w.now.Add(2 * time.Second).Format(time.RFC3339Nano)
	s.Reported = s.Changed
	w.sensors[id] = s
	w.poll()
}

func (w *world) poll() {
	w.t.Helper()
	if err := w.s.Poll(context.Background()); err != nil {
		w.t.Fatal(err)
	}
}

// want lists all days as "date weight fat", with * for a value from a sensor.
func (w *world) want(days ...string) {
	w.t.Helper()
	rows, err := w.db.Query(`SELECT date || ' ' || ifnull(weight_g || iif(weight_auto, '*', ''), '-') || ' ' ||
		ifnull(fat_permille || iif(fat_auto, '*', ''), '-') FROM body_measurements ORDER BY date`)
	if err != nil {
		w.t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			w.t.Fatal(err)
		}
		got = append(got, s)
	}
	if strings.Join(got, "\n") != strings.Join(days, "\n") {
		w.t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(days, "\n"))
	}
}

const both = `{"weight":"` + weightID + `","fat":"` + fatID + `"}`

func TestAndroidTellsWhenItWasMeasured(t *testing.T) {
	w := newWorld(t)
	w.sensors[weightID] = metrics.SensorState{State: "80449.6", Unit: "g", Changed: "2027-03-10T10:00:00Z", Reported: "2027-03-10T10:00:00Z", Date: "2027-03-08T06:30:00.123Z"}
	w.sensors[fatID] = metrics.SensorState{State: "18.52", Unit: "%", Changed: "2027-03-10T10:00:00Z", Reported: "2027-03-10T10:00:00Z", Date: "2027-03-08T23:30:00Z"} // already the 9th here
	w.ok("PUT", "/sensors", both)
	w.want("2027-03-08 80450* -", "2027-03-09 - 185*")

	// The same weight again on another day, a second one that day, and a restart.
	w.send("2027-03-11 07:10", weightID, "80449.6", "g", "2027-03-11 07:00")
	w.want("2027-03-08 80450* -", "2027-03-09 - 185*", "2027-03-11 80450* -")
	w.send("2027-03-11 20:10", weightID, "81000", "g", "2027-03-11 20:00")
	w.restart("2027-03-12 09:00", weightID, "81000")
	w.want("2027-03-08 80450* -", "2027-03-09 - 185*", "2027-03-11 81000* -")

	// What a phone sends late still goes to its own day.
	w.send("2027-03-15 09:00", weightID, "80200", "g", "2027-03-13 07:00")
	w.want("2027-03-08 80450* -", "2027-03-09 - 185*", "2027-03-11 81000* -", "2027-03-13 80200* -")

	// A clock that is ahead: it waits until that day has come.
	w.send("2027-03-15 10:00", weightID, "80100", "g", "2027-03-16 07:00")
	w.want("2027-03-08 80450* -", "2027-03-09 - 185*", "2027-03-11 81000* -", "2027-03-13 80200* -")
	w.now = at("2027-03-16 08:00")
	w.poll()
	w.want("2027-03-08 80450* -", "2027-03-09 - 185*", "2027-03-11 81000* -", "2027-03-13 80200* -", "2027-03-16 80100* -")
}

func TestIPhoneDoesNotTellWhenItWasMeasured(t *testing.T) {
	w := newWorld(t)
	w.ok("PUT", "/sensors", both)
	// The first value can be a year old.
	w.send("2027-03-10 13:00", weightID, "80.4", "kg", "")
	w.want()
	w.send("2027-03-11 07:00", weightID, "80.4", "kg", "")
	w.want()
	w.send("2027-03-12 07:00", weightID, "79.9", "kg", "")
	w.want("2027-03-12 79900* -")
	w.send("2027-03-13 07:00", weightID, "unavailable", "kg", "")
	w.send("2027-03-13 08:00", weightID, "79.9", "kg", "")
	w.want("2027-03-12 79900* -")

	// After a power cut Home Assistant can come back with an older value.
	w.restart("2027-03-14 08:00", weightID, "80.4")
	w.now = at("2027-03-14 12:00")
	w.poll()
	w.want("2027-03-12 79900* -")
	w.send("2027-03-14 13:00", weightID, "79.5", "kg", "")
	w.want("2027-03-12 79900* -", "2027-03-14 79500* -")
}

func TestUnsavedReadingsSayWhy(t *testing.T) {
	w := newWorld(t)
	w.ok("PUT", "/sensors", both)
	unsaved := func(want string) {
		t.Helper()
		r := httptest.NewRequest("GET", "/api/people/1/body", nil)
		r.RemoteAddr = "172.30.32.2:1234"
		r.Header.Set("X-Remote-User-Id", "ann")
		out := httptest.NewRecorder()
		w.h.ServeHTTP(out, r)
		if _, got, _ := strings.Cut(strings.TrimSpace(out.Body.String()), `"unsaved":`); got != want+"}" {
			t.Errorf("got %s, want %s", got, want)
		}
	}
	fat := `{"field":"fat_permille","reason":"no_value","value":null}`
	w.send("2027-03-10 13:00", weightID, "80.44", "kg", "")
	unsaved(`[{"field":"weight_g","reason":"undated","value":80440},` + fat + `]`)
	w.s = New(w.db, w, w.s.now) // the app starts again
	mux := http.NewServeMux()
	w.s.Register(mux)
	w.h = ingress.Guard(ingress.SupervisorAddr, mux)
	w.poll()
	unsaved(`[{"field":"weight_g","reason":"undated","value":80440},` + fat + `]`)
	// Typed as it is shown, with one decimal.
	w.ok("PUT", "/2027-03-09", `{"weight_g":80400}`)
	unsaved(`[` + fat + `]`)

	w.restart("2027-03-11 08:00", weightID, "79")
	unsaved(`[{"field":"weight_g","reason":"restart","value":79000},` + fat + `]`)
	w.send("2027-03-11 13:00", weightID, "79", "kg", "")
	w.send("2027-03-11 13:00", fatID, "20", "%", "2027-03-11 12:00")
	unsaved(`[]`)
	w.want("2027-03-09 80400 -", "2027-03-11 79000* 200*")
	w.ok("PUT", "", `{"on":false}`)
	unsaved(`[]`)
}

func TestTypedValuesWinOverTheSensor(t *testing.T) {
	w := newWorld(t)
	w.ok("PUT", "/sensors", both)
	w.ok("PUT", "/2027-03-10", `{"weight_g":80000}`)
	w.send("2027-03-10 13:00", weightID, "81", "kg", "2027-03-10 12:50")
	w.send("2027-03-10 13:00", fatID, "20", "%", "2027-03-10 12:50")
	w.want("2027-03-10 80000 200*")
	// A page that does not know the new value sends only what was typed.
	w.ok("PUT", "/2027-03-10", `{"waist_mm":800}`)
	w.want("2027-03-10 80000 200*")
	// A deleted day stays deleted, also when the same sensors are saved again.
	w.ok("PUT", "/2027-03-10", `{"weight_g":null,"waist_mm":null,"fat_permille":null}`)
	w.poll()
	w.ok("PUT", "/sensors", both)
	w.want()
}

func TestReadingsThatAreNoMeasurement(t *testing.T) {
	w := newWorld(t)
	w.ok("PUT", "/sensors", both)
	for _, x := range [][3]string{{weightID, "0", "kg"}, {weightID, "80", "W"}, {weightID, "unknown", "kg"}, {weightID, "500", "kg"}, {weightID, "80", ""},
		{fatID, "0", "%"}, {fatID, "99", "%"}, {fatID, "20", "kg"}} {
		w.send("2027-03-10 13:00", x[0], x[1], x[2], "2027-03-10 12:50")
	}
	w.want()
	w.send("2027-03-10 13:00", weightID, "177.4", "lb", "2027-03-10 12:50")
	w.want("2027-03-10 80467* -")
	w.send("2027-03-10 13:00", weightID, "12.6", "st", "2027-03-10 12:55")
	w.want("2027-03-10 80014* -")
}

func TestSensorsAreReadOnlyWhileInUse(t *testing.T) {
	w := newWorld(t)
	w.ok("PUT", "/sensors", both)
	w.send("2027-03-10 13:00", weightID, "80", "kg", "2027-03-10 12:50")
	w.ok("PUT", "", `{"on":false}`)
	w.send("2027-03-11 13:00", weightID, "81", "kg", "2027-03-11 12:50")
	w.want("2027-03-10 80000* -")
	w.ok("PUT", "", `{"on":true}`)
	w.want("2027-03-10 80000* -", "2027-03-11 81000* -")

	// The profile no longer belongs to this login.
	if _, err := w.db.Exec(`UPDATE people SET ha_user_id = 'bob'`); err != nil {
		t.Fatal(err)
	}
	w.send("2027-03-12 13:00", weightID, "82", "kg", "2027-03-12 12:50")
	w.want("2027-03-10 80000* -", "2027-03-11 81000* -")
	if _, err := w.db.Exec(`UPDATE people SET ha_user_id = 'ann'`); err != nil {
		t.Fatal(err)
	}

	// Without a sensor the values stay.
	w.ok("PUT", "/sensors", `{"weight":"","fat":""}`)
	w.send("2027-03-13 13:00", weightID, "83", "kg", "2027-03-13 12:50")
	w.want("2027-03-10 80000* -", "2027-03-11 81000* -")
}
