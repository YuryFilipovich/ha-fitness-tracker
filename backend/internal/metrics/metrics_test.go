package metrics

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

const (
	stepsID    = "sensor.example_steps"
	distanceID = "sensor.example_distance"
	sleepID    = "sensor.example_sleep"
)

// fakeHA copies how Home Assistant 2026.12.3 behaved in a test with a real
// installation: a restart or reload restores the value with new timestamps, and
// an unchanged value from the phone moves only last_reported.
type fakeHA struct {
	started time.Time
	sensors map[string]sensorState
	err     error
}

func (f *fakeHA) Template(context.Context, string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	b, err := json.Marshal(snapshot{Started: f.started.Format(time.RFC3339Nano), Sensors: f.sensors})
	return string(b), err
}

type world struct {
	t   *testing.T
	ha  *fakeHA
	db  *sql.DB
	s   *Service
	mux *http.ServeMux
	now time.Time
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
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`INSERT INTO people (id, name, colour, step_sensor, distance_sensor, sleep_sensor)
		VALUES (1, 'A', '#fff', ?, ?, ?)`, stepsID, distanceID, sleepID); err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, db: db, mux: http.NewServeMux(),
		ha: &fakeHA{started: at("2027-01-01 00:00"), sensors: map[string]sensorState{}}}
	w.s = New(db, w.ha, func() time.Time { return w.now })
	w.s.Register(w.mux)
	return w
}

var units = map[string]string{stepsID: "steps", distanceID: "km", sleepID: "min"}

func (w *world) poll(when string) {
	w.t.Helper()
	w.now = at(when)
	if err := w.s.Poll(context.Background()); err != nil {
		w.t.Fatal(err)
	}
}

// sync is the phone sending a value; the app polls right after it.
func (w *world) sync(when, id, value string) {
	w.t.Helper()
	ts := at(when).Format(time.RFC3339Nano)
	s := w.ha.sensors[id]
	if s.State != value {
		s = sensorState{State: value, Unit: units[id], Changed: ts}
	}
	s.Reported = ts
	w.ha.sensors[id] = s
	w.poll(when)
}

// restore gives every sensor new timestamps, and optionally older values, as a
// restart after a power cut does.
func (w *world) restore(when string, older map[string]string) {
	w.t.Helper()
	ts := at(when).Add(2 * time.Second).Format(time.RFC3339Nano)
	for id, s := range w.ha.sensors {
		if v, ok := older[id]; ok {
			s.State = v
		}
		s.Changed, s.Reported = ts, ts
		w.ha.sensors[id] = s
	}
}

func (w *world) restart(when string, older map[string]string) {
	w.t.Helper()
	w.ha.started = at(when)
	w.restore(when, older)
	w.poll(when)
}

func (w *world) want(date, col string, want any) {
	w.t.Helper()
	var got any
	err := w.db.QueryRow(`SELECT `+col+` FROM daily_totals WHERE person_id = 1 AND date = ?`, date).Scan(&got)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		w.t.Fatal(err)
	}
	if n, ok := want.(int); ok {
		want = int64(n)
	}
	if got != want {
		w.t.Errorf("%s on %s = %v, want %v", col, date, got, want)
	}
}

func (w *world) put(date, body string, status int) {
	w.t.Helper()
	rec := httptest.NewRecorder()
	w.mux.ServeHTTP(rec, httptest.NewRequest("PUT", "/api/people/1/days/"+date, strings.NewReader(body)))
	if rec.Code != status {
		w.t.Fatalf("PUT %s %s = %d %s, want %d", date, body, rec.Code, rec.Body, status)
	}
}

func TestMidnight(t *testing.T) {
	w := newWorld(t)
	w.sync("2027-03-01 21:00", stepsID, "9000")
	w.sync("2027-03-01 23:58", stepsID, "9800")
	w.poll("2027-03-02 00:01")
	w.want("2027-03-02", "steps", nil)
	w.sync("2027-03-02 00:20", stepsID, "unavailable") // no steps yet today
	w.sync("2027-03-02 07:00", stepsID, "150")
	w.want("2027-03-01", "steps", 9800)
	w.want("2027-03-02", "steps", 150)
}

func TestChangeBeforeMidnightReadAfterIt(t *testing.T) {
	w := newWorld(t)
	w.sync("2027-03-01 21:00", stepsID, "9000")
	ts := at("2027-03-01 23:59").Format(time.RFC3339Nano)
	w.ha.sensors[stepsID] = sensorState{State: "9900", Unit: "steps", Changed: ts, Reported: ts}
	w.poll("2027-03-02 00:01")
	w.want("2027-03-01", "steps", 9900)
	w.want("2027-03-02", "steps", nil)
}

func TestHighestValueWins(t *testing.T) {
	w := newWorld(t)
	w.sync("2027-03-01 12:00", stepsID, "5000")
	w.sync("2027-03-01 13:00", stepsID, "4900")
	w.want("2027-03-01", "steps", 5000)
}

func TestRestartAfterMidnight(t *testing.T) {
	w := newWorld(t)
	w.sync("2027-03-01 23:00", stepsID, "9800")
	w.sync("2027-03-01 23:00", distanceID, "7.1")
	w.restart("2027-03-02 03:00", nil)
	w.poll("2027-03-02 06:00")
	w.want("2027-03-02", "steps", nil)
	w.want("2027-03-02", "distance_km", nil)
	w.sync("2027-03-02 07:00", stepsID, "300")
	w.want("2027-03-01", "steps", 9800)
	w.want("2027-03-02", "steps", 300)
}

func TestPowerCutRestoresOlderValue(t *testing.T) {
	w := newWorld(t)
	w.sync("2027-03-01 23:00", stepsID, "9800")
	w.restart("2027-03-02 03:00", map[string]string{stepsID: "9500"})
	w.poll("2027-03-02 06:00")
	w.want("2027-03-02", "steps", nil)
	w.sync("2027-03-02 07:00", stepsID, "300")
	w.want("2027-03-01", "steps", 9800)
	w.want("2027-03-02", "steps", 300)
}

func TestRestartDuringTheDay(t *testing.T) {
	w := newWorld(t)
	w.sync("2027-03-01 12:00", stepsID, "5000")
	w.restart("2027-03-01 13:00", map[string]string{stepsID: "4800"})
	w.sync("2027-03-01 13:05", stepsID, "5600") // still inside the start-up window
	w.want("2027-03-01", "steps", 5600)
}

func TestIntegrationReloadAfterMidnight(t *testing.T) {
	w := newWorld(t)
	w.sync("2027-03-01 23:00", stepsID, "9800")
	w.restore("2027-03-02 05:00", nil) // no restart, so the start time is old
	w.poll("2027-03-02 05:01")
	w.want("2027-03-02", "steps", nil)
}

func TestFirstRunJustAfterRestart(t *testing.T) {
	w := newWorld(t)
	w.ha.sensors[stepsID] = sensorState{State: "9800", Unit: "steps"}
	w.restart("2027-03-02 03:00", nil)
	w.want("2027-03-02", "steps", nil)
	w.sync("2027-03-02 07:00", stepsID, "300")
	w.want("2027-03-02", "steps", 300)
}

func TestSyncDuringStartupIsSavedOncePhoneRepeatsIt(t *testing.T) {
	w := newWorld(t)
	w.sync("2027-03-01 08:00", sleepID, "450")
	w.restart("2027-03-02 07:00", nil)
	w.sync("2027-03-02 07:04", sleepID, "415")
	w.want("2027-03-02", "sleep_min", nil)
	w.sync("2027-03-02 07:30", sleepID, "415")
	w.want("2027-03-02", "sleep_min", 415)
	w.want("2027-03-01", "sleep_min", 450)
}

func TestLatePhoneSync(t *testing.T) {
	t.Run("total sent before midnight, delivered after it", func(t *testing.T) {
		w := newWorld(t)
		w.sync("2027-03-01 21:00", stepsID, "9000")
		w.sync("2027-03-01 21:00", distanceID, "6.5")
		w.sync("2027-03-02 00:05", stepsID, "9900")
		w.sync("2027-03-02 00:05", distanceID, "7.2")
		w.want("2027-03-01", "steps", 9900)
		w.want("2027-03-01", "distance_km", 7.2)
		w.want("2027-03-02", "steps", nil)
		w.sync("2027-03-02 00:09", stepsID, "400")
		w.want("2027-03-02", "steps", 400)
	})
	t.Run("phone silent for two days", func(t *testing.T) {
		w := newWorld(t)
		w.sync("2027-03-01 21:00", stepsID, "9000")
		w.poll("2027-03-02 12:00")
		w.sync("2027-03-03 10:00", stepsID, "2500")
		w.want("2027-03-01", "steps", 9000)
		w.want("2027-03-02", "steps", nil)
		w.want("2027-03-03", "steps", 2500)
	})
	t.Run("app was stopped over midnight", func(t *testing.T) {
		w := newWorld(t)
		w.sync("2027-03-01 21:00", stepsID, "9000")
		ts := at("2027-03-01 23:30").Format(time.RFC3339Nano)
		w.ha.sensors[stepsID] = sensorState{State: "9700", Unit: "steps", Changed: ts, Reported: ts}
		w.poll("2027-03-02 09:00")
		w.want("2027-03-01", "steps", 9700)
		w.want("2027-03-02", "steps", nil)
	})
}

func TestSleepDate(t *testing.T) {
	t.Run("a night belongs to the morning it ends", func(t *testing.T) {
		w := newWorld(t)
		w.sync("2027-03-02 07:00", sleepID, "380")
		w.sync("2027-03-02 07:30", sleepID, "430")
		w.sync("2027-03-02 09:00", sleepID, "425") // a later reading may correct down
		w.want("2027-03-01", "sleep_min", nil)
		w.want("2027-03-02", "sleep_min", 425)
	})
	t.Run("a night without data stays empty, also after a restart", func(t *testing.T) {
		w := newWorld(t)
		w.sync("2027-03-02 07:00", sleepID, "430")
		w.poll("2027-03-03 09:00")
		w.restart("2027-03-03 10:00", nil)
		w.restart("2027-03-03 11:00", map[string]string{sleepID: "400"})
		w.poll("2027-03-03 17:00")
		w.want("2027-03-03", "sleep_min", nil)
	})
	t.Run("the phone repeats the last recorded night until there is a new one", func(t *testing.T) {
		w := newWorld(t)
		w.sync("2027-03-02 21:00", sleepID, "430")
		for _, when := range []string{"2027-03-02 23:40", "2027-03-03 00:20", "2027-03-03 09:30", "2027-03-03 23:55", "2027-03-04 00:05"} {
			w.sync(when, sleepID, "430")
		}
		w.want("2027-03-02", "sleep_min", 430)
		w.want("2027-03-03", "sleep_min", nil)
		w.want("2027-03-04", "sleep_min", nil)
	})
	t.Run("last night synced in the evening", func(t *testing.T) {
		w := newWorld(t)
		w.sync("2027-03-02 19:00", sleepID, "430")
		w.want("2027-03-02", "sleep_min", 430)
		w.want("2027-03-03", "sleep_min", nil)
	})
	t.Run("last night synced after midnight", func(t *testing.T) {
		w := newWorld(t)
		w.sync("2027-03-03 00:30", sleepID, "430")
		w.want("2027-03-02", "sleep_min", 430)
		w.want("2027-03-03", "sleep_min", nil)
	})
	t.Run("evening nap does not replace the night", func(t *testing.T) {
		w := newWorld(t)
		w.sync("2027-03-02 07:00", sleepID, "430")
		w.sync("2027-03-02 19:00", sleepID, "40")
		w.want("2027-03-02", "sleep_min", 430)
		w.want("2027-03-03", "sleep_min", nil)
		w.sync("2027-03-03 07:00", sleepID, "460")
		w.want("2027-03-02", "sleep_min", 430)
		w.want("2027-03-03", "sleep_min", 460)
	})
	t.Run("short night that ended before three", func(t *testing.T) {
		w := newWorld(t)
		w.sync("2027-03-03 02:00", sleepID, "200")
		w.want("2027-03-03", "sleep_min", nil)
		w.poll("2027-03-03 03:00")
		w.want("2027-03-03", "sleep_min", 200)
	})
}

func TestCorrections(t *testing.T) {
	w := newWorld(t)
	w.sync("2027-03-01 21:00", distanceID, "6.5")
	w.sync("2027-03-01 21:00", stepsID, "9000")
	w.poll("2027-03-02 00:01")
	w.put("2027-03-01", `{"steps":9950}`, 200)
	w.want("2027-03-01", "steps", 9950)
	w.sync("2027-03-02 00:05", stepsID, "9900") // late reading for the corrected day
	w.want("2027-03-01", "steps", 9950)
	w.sync("2027-03-02 00:06", distanceID, "7.2") // the other values stay automatic
	w.want("2027-03-01", "distance_km", 7.2)
	w.put("2027-03-01", `{"steps":100}`, 200) // lower is allowed by hand
	w.want("2027-03-01", "steps", 100)
	w.put("2027-03-01", `{"steps":null}`, 200) // back to automatic
	w.want("2027-03-01", "steps", 9900)
	w.want("2027-03-01", "corrected", 0)

	w.put("2027-02-10", `{"steps":4000,"distance_km":3.2,"sleep_min":400}`, 200) // before launch
	w.want("2027-02-10", "steps", 4000)
	w.put("2027-02-10", `{"sleep_min":0}`, 200) // clears a night
	w.want("2027-02-10", "sleep_min", nil)
	w.want("2027-02-10", "steps", 4000)

	w.put("2027-03-02", `{"steps":1}`, 400) // today
	w.put("2027-02-30", `{"steps":1}`, 400)
	w.put("2027-03-01", `{"steps":-1}`, 400)
	w.put("2027-03-01", `{"steps":1.5}`, 400)
	w.put("2027-03-01", `{"steps":"x"}`, 400)
	w.put("2027-03-01", `{"distance_km":301}`, 400)
	w.put("2027-03-01", `{"sleep_min":1441}`, 400)
}

func TestClockChanges(t *testing.T) {
	// 28 March 2027 has 23 hours and 31 October 2027 has 25.
	for _, tc := range []struct{ before, date, after string }{
		{"2027-03-27", "2027-03-28", "2027-03-29"},
		{"2027-10-30", "2027-10-31", "2027-11-01"},
	} {
		t.Run(tc.date, func(t *testing.T) {
			w := newWorld(t)
			w.sync(tc.before+" 23:59", stepsID, "8000")
			w.sync(tc.date+" 00:10", stepsID, "30")
			w.sync(tc.date+" 07:00", sleepID, "410")
			w.sync(tc.date+" 23:59", stepsID, "11000")
			w.sync(tc.after+" 00:05", stepsID, "11050") // delivered late
			w.sync(tc.after+" 00:10", stepsID, "20")
			w.want(tc.before, "steps", 8000)
			w.want(tc.date, "steps", 11050)
			w.want(tc.after, "steps", 20)
			w.want(tc.date, "sleep_min", 410)
		})
	}
	// 02:30 happens twice in October; both belong to the same date.
	w := newWorld(t)
	first := time.Date(2027, 10, 31, 0, 30, 0, 0, time.UTC)
	for i, v := range []string{"100", "180"} {
		ts := first.Add(time.Duration(i) * time.Hour)
		w.ha.sensors[stepsID] = sensorState{State: v, Unit: "steps",
			Changed: ts.Format(time.RFC3339), Reported: ts.Format(time.RFC3339)}
		w.now = ts
		if err := w.s.Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	w.want("2027-10-31", "steps", 180)
}

func TestUnitsAndBadStates(t *testing.T) {
	w := newWorld(t)
	set := func(id, state, unit string) {
		ts := at("2027-03-02 12:00").Format(time.RFC3339)
		w.ha.sensors[id] = sensorState{State: state, Unit: unit, Changed: ts, Reported: ts}
	}
	set(distanceID, "3.0", "mi")
	set(sleepID, "7.5", "h")
	for _, bad := range []string{"unknown", "unavailable", "", "NaN", "inf", "-5"} {
		set(stepsID, bad, "steps")
		w.poll("2027-03-02 12:01")
	}
	w.want("2027-03-02", "steps", nil)
	w.want("2027-03-02", "distance_km", 4.828)
	w.want("2027-03-02", "sleep_min", 450)
}

func TestOnlySensorNamesReachTheTemplate(t *testing.T) {
	w := newWorld(t)
	if _, err := w.db.Exec(`UPDATE people SET step_sensor = 'sensor.a'']}}', distance_sensor = 'light.x'`); err != nil {
		t.Fatal(err)
	}
	got, err := w.s.sensors(context.Background())
	if err != nil || len(got) != 1 || got[0].metric != Sleep {
		t.Fatalf("sensors = %v, %v", got, err)
	}
}

func TestHomeAssistantDown(t *testing.T) {
	w := newWorld(t)
	w.ha.err = errors.New("down")
	if err := w.s.Poll(context.Background()); err == nil {
		t.Fatal("want an error")
	}
	w.ha.err = nil
	w.sync("2027-03-01 12:00", stepsID, "5000")
	w.want("2027-03-01", "steps", 5000)
}

func TestListDays(t *testing.T) {
	w := newWorld(t)
	w.sync("2027-03-01 21:00", stepsID, "9000")
	w.sync("2027-03-01 21:40", stepsID, "9000") // nothing new, but the phone did sync
	w.poll("2027-03-02 08:00")
	get := func(url string, status int) (out struct {
		Days     []Day  `json:"days"`
		LastSync string `json:"last_sync"`
	}) {
		t.Helper()
		rec := httptest.NewRecorder()
		w.mux.ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
		if rec.Code != status {
			t.Fatalf("GET %s = %d %s", url, rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	got := get("/api/people/1/days", 200)
	if len(got.Days) != 14 || got.Days[0].Date != "2027-03-02" || got.Days[0].Steps != nil ||
		*got.Days[1].Steps != 9000 {
		t.Errorf("days = %+v", got.Days)
	}
	if got.LastSync != "2027-03-01T20:40:00Z" {
		t.Errorf("last_sync = %s", got.LastSync)
	}
	get("/api/people/2/days", 404)
	get("/api/people/x/days", 404)
	get("/api/people/1/days?from=2027-13-01", 400)
	get("/api/people/1/days?from=2025-01-01", 400)
	get("/api/people/1/days?from=2027-03-05&to=2027-03-01", 400)
}

func (w *world) status(m Metric) Status {
	w.t.Helper()
	rec := httptest.NewRecorder()
	w.mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/people/1/sensor-status", nil))
	var got map[Metric]Status
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		w.t.Fatal(err)
	}
	return got[m]
}

func TestSensorStatus(t *testing.T) {
	w := newWorld(t)
	check := func(step string, c Condition, value float64, day string) {
		t.Helper()
		s := w.status(Sleep)
		if s.Condition != c || s.Day != day || (s.Value == nil) != (value == 0) || (s.Value != nil && *s.Value != value) {
			t.Errorf("%s: %+v, value %v", step, s, s.Value)
		}
	}
	check("before the first poll", Unread, 0, "")
	w.poll("2027-03-02 20:00")
	check("no such sensor", NoValue, 0, "")

	// The sensor is chosen in the evening, after Home Assistant was restarted.
	w.ha.started = at("2027-03-02 19:00")
	w.ha.sensors[sleepID] = sensorState{State: "432", Unit: "min",
		Changed: at("2027-03-02 19:00").Format(time.RFC3339), Reported: at("2027-03-02 19:00").Format(time.RFC3339)}
	w.poll("2027-03-02 20:01")
	check("after a restart", WaitingRestart, 432, "")
	w.want("2027-03-02", "sleep_min", nil)
	w.put("2027-03-02", `{"sleep_min":432}`, 200) // the person says it was last night
	w.want("2027-03-02", "sleep_min", 432)

	w.sync("2027-03-02 20:10", sleepID, "432")
	check("the phone repeats it", Saved, 432, "2027-03-02")
	w.sync("2027-03-02 23:30", sleepID, "40")
	check("a nap", WaitingNight, 40, "")
	w.ha.err = errors.New("down")
	if w.s.Poll(context.Background()) == nil {
		t.Error("no error")
	}
	check("Home Assistant is down", Unreachable, 0, "")

	if _, err := w.db.Exec(`UPDATE people SET sleep_sensor = 'sensor.example_other'`); err != nil {
		t.Fatal(err)
	}
	check("another sensor was chosen", Unread, 0, "")
}

func TestTodayOnlyTakesSleep(t *testing.T) {
	w := newWorld(t)
	w.now = at("2027-03-02 20:00")
	w.put("2027-03-02", `{"steps":5}`, 400)
	w.put("2027-03-02", `{"sleep_min":400,"distance_km":null}`, 400)
	w.put("2027-03-03", `{"sleep_min":400}`, 400)
	w.put("2027-03-02", `{"sleep_min":400}`, 200)
}

// A sensor that counts for life, or a broken one, must not leave a record that no real
// day can beat. A number beyond any integer even stopped every page from loading.
func TestImpossibleReadingsAreNotSaved(t *testing.T) {
	w := newWorld(t)
	for id, states := range map[string][]string{
		stepsID: {"200001", "5000000", "1e300"}, distanceID: {"301"}, sleepID: {"1441"},
	} {
		for _, state := range states {
			w.now = at("2027-03-02 12:00")
			when := w.now.Format(time.RFC3339)
			w.ha.sensors = map[string]sensorState{id: {State: state, Unit: units[id], Changed: when, Reported: when}}
			if err := w.s.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			var rows int
			if err := w.db.QueryRow(`SELECT (SELECT COUNT(*) FROM daily_metrics) + (SELECT COUNT(*) FROM sensor_readings)`).Scan(&rows); err != nil || rows != 0 {
				t.Errorf("%s = %s was saved, %v", id, state, err)
			}
			answer := httptest.NewRecorder()
			w.mux.ServeHTTP(answer, httptest.NewRequest("GET", "/api/people/1/sensor-status", nil))
			if !strings.Contains(answer.Body.String(), `"too_high"`) {
				t.Errorf("%s = %s: %s", id, state, answer.Body)
			}
		}
	}
	// The next good value is saved as if nothing had happened.
	when := at("2027-03-02 12:05").Format(time.RFC3339)
	w.now = at("2027-03-02 12:05")
	w.ha.sensors = map[string]sensorState{stepsID: {State: "6000", Unit: "steps", Changed: when, Reported: when}}
	if err := w.s.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	var date string
	var steps int
	if err := w.db.QueryRow(`SELECT date, steps FROM daily_totals`).Scan(&date, &steps); err != nil || date != "2027-03-02" || steps != 6000 {
		t.Errorf("%s: %d, %v", date, steps, err)
	}
}
