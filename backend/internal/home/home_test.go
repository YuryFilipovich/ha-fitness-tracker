package home

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
	"net/netip"
)

type fakeHA struct {
	states  map[string]string
	sent    []string
	cleared int
	removed int
	down    bool
}

var errDown = errors.New("no answer")

func (f *fakeHA) SetState(_ context.Context, id, state string, _ map[string]any) error {
	if f.down {
		return errDown
	}
	f.states[id] = state
	return nil
}
func (f *fakeHA) RemoveState(_ context.Context, id string) error {
	if f.down {
		return errDown
	}
	f.removed++
	delete(f.states, id)
	return nil
}
func (f *fakeHA) Phones(context.Context) ([]string, error) {
	return []string{"mobile_app_annas_iphone"}, nil
}
func (f *fakeHA) Notify(_ context.Context, phone string, n ha.Notification) error {
	if f.down {
		return errDown
	}
	f.sent = append(f.sent, phone+": "+n.Title+" | "+n.Message)
	return nil
}
func (f *fakeHA) Clear(context.Context, string, string) error {
	f.cleared++
	return nil
}

type world struct {
	t   *testing.T
	db  *sql.DB
	ha  *fakeHA
	s   *Service
	now time.Time
	mux http.Handler
}

func newWorld(t *testing.T, now string) *world {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	w := &world{t: t, db: db, ha: &fakeHA{states: map[string]string{}}}
	w.at(now)
	w.s = New(db, w.ha, func() time.Time { return w.now })
	mux := http.NewServeMux()
	w.s.Register(mux)
	w.mux = ingress.Guard(netip.MustParseAddr("127.0.0.1"), mux)
	// 3,650,000 steps in 2027 are 10,000 a day.
	w.exec(`INSERT INTO people (id, name, colour, step_sensor, ha_user_id) VALUES
		(1, 'Łucja O''Neil', '#ff7a1a', 'sensor.example_steps', 'u1'), (2, 'Юрий', '#ff7a1a', '', NULL);
		INSERT INTO step_goals VALUES (1, 2027, 3650000)`)
	return w
}

func (w *world) at(s string) {
	w.t.Helper()
	t, err := time.ParseInLocation("2006-01-02 15:04", s, day.Location())
	if err != nil {
		w.t.Fatal(err)
	}
	w.now = t
}

func (w *world) exec(q string, args ...any) {
	w.t.Helper()
	if _, err := w.db.Exec(q, args...); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) steps(date string, n int) {
	w.exec(`INSERT INTO daily_metrics (person_id, date, steps_auto, last_sync) VALUES (1, ?1, ?2, '')
		ON CONFLICT (person_id, date) DO UPDATE SET steps_auto = ?2`, date, n)
	w.exec(`INSERT INTO sensor_readings VALUES (1, 'steps', 'sensor.example_steps', ?1, ?2, ?3)
		ON CONFLICT (person_id, metric) DO UPDATE SET synced_at = ?3`, n, date, w.now.UTC().Format(time.RFC3339))
}

func (w *world) send(user, method, path, body string) (int, string) {
	w.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = "127.0.0.1:1"
	if user != "" {
		r.Header.Set("X-Remote-User-Id", user)
	}
	out := httptest.NewRecorder()
	w.mux.ServeHTTP(out, r)
	return out.Code, out.Body.String()
}

func (w *world) ok(user, method, path, body string) string {
	w.t.Helper()
	code, out := w.send(user, method, path, body)
	if code >= 300 {
		w.t.Fatalf("%s %s: %d %s", method, path, code, out)
	}
	return out
}

func (w *world) tick() {
	w.t.Helper()
	if err := w.s.Tick(w.t.Context()); err != nil && !w.ha.down {
		w.t.Fatal(err)
	}
}

// every minute from one time to another, both included
func (w *world) between(from, to string) {
	w.at(to)
	end := w.now
	for w.at(from); !w.now.After(end); w.now = w.now.Add(time.Minute) {
		w.tick()
	}
}

func (w *world) sent(want ...string) {
	w.t.Helper()
	if !slices.Equal(w.ha.sent, want) {
		w.t.Fatalf("sent\n%s\nwant\n%s", strings.Join(w.ha.sent, "\n"), strings.Join(want, "\n"))
	}
	w.ha.sent = nil
}

func TestSensors(t *testing.T) {
	w := newWorld(t, "2027-03-10 12:00")
	w.steps("2027-03-08", 10000)
	w.steps("2027-03-09", 12000)
	w.steps("2027-03-10", 7700)
	w.tick()
	if len(w.ha.states) != 0 {
		t.Fatalf("sensors without anyone asking: %v", w.ha.states)
	}
	out := w.ok("u1", "PUT", "/api/people/1/home/sensors", `{"on":true}`)
	if !strings.Contains(out, "2300 steps") {
		t.Errorf("answer %s", out)
	}
	want := map[string]string{
		"sensor.fitness_tracker_lucja_o_neil_steps_left":             "2300",
		"sensor.fitness_tracker_lucja_o_neil_step_target_progress":   "77",
		"binary_sensor.fitness_tracker_lucja_o_neil_step_target_met": "off",
		"binary_sensor.fitness_tracker_lucja_o_neil_active_today":    "off",
		"sensor.fitness_tracker_lucja_o_neil_streak":                 "2",
		"sensor.fitness_tracker_lucja_o_neil_goal_status":            "behind",
	}
	if !maps.Equal(w.ha.states, want) {
		t.Fatalf("states %v", w.ha.states)
	}

	// Home Assistant restarts and forgets them. The name stays when the person is renamed.
	clear(w.ha.states)
	w.exec(`UPDATE people SET name = 'Lu' WHERE id = 1`)
	w.steps("2027-03-10", 10000)
	w.tick()
	want["sensor.fitness_tracker_lucja_o_neil_steps_left"] = "0"
	want["sensor.fitness_tracker_lucja_o_neil_step_target_progress"] = "100"
	want["binary_sensor.fitness_tracker_lucja_o_neil_step_target_met"] = "on"
	want["binary_sensor.fitness_tracker_lucja_o_neil_active_today"] = "on"
	want["sensor.fitness_tracker_lucja_o_neil_streak"] = "3"
	if !maps.Equal(w.ha.states, want) {
		t.Fatalf("after a restart %v", w.ha.states)
	}

	// Without a goal, what depends on it goes.
	w.exec(`DELETE FROM step_goals`)
	w.tick()
	if len(w.ha.states) != 2 {
		t.Fatalf("without a goal %v", w.ha.states)
	}

	w.s.stop()
	for id, state := range w.ha.states {
		if state != unavailable {
			t.Errorf("%s is %s after the app stopped", id, state)
		}
	}

	// Switched off while Home Assistant is away: removed as soon as it is back, also
	// if the app was started again in between.
	w.ha.down = true
	w.ok("u1", "PUT", "/api/people/1/home/sensors", `{"on":false}`)
	w.ha.down = false
	w.s = New(w.db, w.ha, w.s.now)
	w.tick()
	if len(w.ha.states) != 0 {
		t.Fatalf("left behind %v", w.ha.states)
	}
	removed := w.ha.removed
	w.tick()
	if w.ha.removed != removed {
		t.Error("removed again and again")
	}

	w.ok("", "PUT", "/api/people/2/home/sensors", `{"on":true}`)
	if _, found := w.ha.states["sensor.fitness_tracker_person_2_streak"]; !found || len(w.ha.states) != 2 {
		t.Errorf("a name in another script: %v", w.ha.states)
	}
}

const reminders = `{"phone":"mobile_app_annas_iphone","steps":true,"steps_at":"19:00","streak":true,"streak_at":"21:00","summary":true}`

func TestRemindersHelpAndDoNotNag(t *testing.T) {
	w := newWorld(t, "2027-03-10 12:00") // a Wednesday
	w.steps("2027-03-08", 10000)
	w.steps("2027-03-09", 12000)
	w.steps("2027-03-10", 7700)
	w.between("2027-03-10 18:50", "2027-03-10 23:59")
	w.sent() // nobody asked

	w.at("2027-03-10 12:00")
	w.ok("u1", "PUT", "/api/people/1/home/reminders", reminders)
	w.between("2027-03-10 18:00", "2027-03-10 18:59")
	w.sent()
	w.at("2027-03-10 18:55")
	w.steps("2027-03-10", 7700)
	w.between("2027-03-10 19:00", "2027-03-10 20:30")
	w.sent("mobile_app_annas_iphone: 2,300 steps left today | 7,700 of 10,000 so far.")
	w.between("2027-03-10 20:31", "2027-03-10 23:59")
	w.sent("mobile_app_annas_iphone: Your 2-day streak ends today | Log any exercise or walk 2,300 more steps to keep it.")
	if w.ha.cleared != 0 {
		t.Fatal("cleared too early")
	}
	w.steps("2027-03-10", 10000) // the last walk of the day
	w.tick()
	if w.ha.cleared != 1 {
		t.Fatal("the reminder stayed on the phone after the day was done")
	}

	// A finished day stays quiet.
	w.steps("2027-03-11", 10001)
	w.between("2027-03-11 00:00", "2027-03-11 23:59")
	w.sent()

	// Old steps are shown with their time.
	w.at("2027-03-12 14:05")
	w.steps("2027-03-12", 9999)
	w.exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, amount, created_at) VALUES (1, 1, '2027-03-12', 20, '')`)
	w.between("2027-03-12 18:00", "2027-03-12 23:59")
	w.sent("mobile_app_annas_iphone: 1 step left today | 9,999 of 10,000 at 14:05, when your phone last sent its steps.")

	// Without steps nothing is known about them, but the streak is.
	w.between("2027-03-13 00:00", "2027-03-13 23:59")
	w.sent("mobile_app_annas_iphone: Your 5-day streak ends today | Log any exercise to keep it.")
	if w.ha.cleared != 2 {
		t.Errorf("cleared %d times, yesterday's reminder should go at midnight", w.ha.cleared)
	}
}

// A marked day pauses the streak, so neither reminder is needed, and one that is already
// on the phone goes.
func TestNoRemindersOnADayOff(t *testing.T) {
	w := newWorld(t, "2027-03-09 12:00")
	w.steps("2027-03-08", 10000)
	w.steps("2027-03-09", 12000)
	w.exec(`INSERT INTO days_off VALUES (1, '2027-03-10', 'sick', 'u1')`)
	w.ok("u1", "PUT", "/api/people/1/home/reminders", reminders)
	w.ok("u1", "PUT", "/api/people/1/home/sensors", `{"on":true}`)
	w.at("2027-03-10 18:55")
	w.steps("2027-03-10", 900)
	w.between("2027-03-10 18:56", "2027-03-10 23:59")
	w.sent()
	if s := w.ha.states["sensor.fitness_tracker_lucja_o_neil_streak"]; s != "2" {
		t.Errorf("the streak on a day off is %s", s)
	}

	w.at("2027-03-11 18:55")
	w.steps("2027-03-11", 900)
	w.between("2027-03-11 18:56", "2027-03-11 21:05")
	if len(w.ha.sent) != 2 || !strings.Contains(w.ha.sent[1], "Your 2-day streak ends today") {
		t.Fatalf("the day after: %v", w.ha.sent)
	}
	cleared := w.ha.cleared
	w.exec(`INSERT INTO days_off VALUES (1, '2027-03-11', 'rest', 'u1')`)
	w.tick()
	if w.ha.cleared != cleared+1 {
		t.Error("the reminder stayed after the day was marked")
	}
}

func TestReminderAfterTroubleAndChanges(t *testing.T) {
	w := newWorld(t, "2027-03-10 19:30")
	w.steps("2027-03-10", 4000)
	w.ok("u1", "PUT", "/api/people/1/home/reminders", reminders)
	w.between("2027-03-10 19:30", "2027-03-10 20:10")
	w.sent() // choosing a time that has passed sets nothing off
	w.ok("u1", "PUT", "/api/people/1/home/reminders", strings.Replace(reminders, "19:00", "20:30", 1))
	w.between("2027-03-10 20:11", "2027-03-10 20:59")
	if len(w.ha.sent) != 1 { // but one still to come counts today
		t.Fatalf("a later time: %v", w.ha.sent)
	}
	w.ha.sent = nil
	w.ok("u1", "PUT", "/api/people/1/home/reminders", reminders)

	w.at("2027-03-11 18:59")
	w.steps("2027-03-11", 4000)
	w.ha.down = true
	w.between("2027-03-11 19:00", "2027-03-11 19:20")
	w.ha.down = false
	w.between("2027-03-11 19:21", "2027-03-11 20:30")
	if len(w.ha.sent) != 1 {
		t.Fatalf("after a short break: %v", w.ha.sent)
	}
	w.ha.sent = nil

	w.at("2027-03-12 18:59")
	w.steps("2027-03-12", 4000)
	w.between("2027-03-12 20:00", "2027-03-12 20:59") // the app was off at seven
	w.sent()

	w.ok("u1", "PUT", "/api/people/1/home/reminders", strings.Replace(reminders, "mobile_app_annas_iphone", "", 1))
	w.at("2027-03-13 18:59")
	w.steps("2027-03-13", 4000)
	w.between("2027-03-13 19:00", "2027-03-13 23:00")
	w.sent()
}

func TestWeeklySummary(t *testing.T) {
	w := newWorld(t, "2027-03-10 12:00")
	for d := 1; d <= 14; d++ { // Monday 1 March to Sunday 14 March
		w.steps(fmt.Sprintf("2027-03-%02d", d), 8000+d/8*2000)
	}
	w.exec(`INSERT INTO runs (person_id, date, distance_m, seconds, note, client_key, created_at) VALUES (1, '2027-03-13', 12340, 4000, '', 'a', '')`)
	w.ok("u1", "PUT", "/api/people/1/home/reminders", strings.ReplaceAll(reminders, `"steps":true,`, `"steps":false,`))
	w.between("2027-03-14 19:55", "2027-03-14 21:30")
	w.sent() // the summary itself is off

	w.at("2027-03-10 12:00")
	w.ok("u1", "PUT", "/api/people/1/weekly", `{"on":true,"ready_at":"20:00"}`)
	w.between("2027-03-13 19:55", "2027-03-13 20:30")
	w.sent() // a Saturday
	w.at("2027-03-14 19:59")
	if out := w.ok("u1", "GET", "/api/people/1/weekly", ""); !strings.Contains(out, `"ready":"2027-03-01","first":"2027-03-01","seen":false`) {
		t.Errorf("before it is ready: %s", out)
	}
	w.between("2027-03-14 19:55", "2027-03-14 21:30")
	w.sent("mobile_app_annas_iphone: Your week: 70,000 steps | 25% more than the week before · 7 active days · exercise on 1 day · 12.3 km run")
	if out := w.ok("u1", "GET", "/api/people/1/weekly", ""); !strings.Contains(out, `"ready":"2027-03-08"`) {
		t.Errorf("when it is ready: %s", out)
	}
	w.ok("u1", "PUT", "/api/people/1/weekly/seen", `{"week":"2027-03-08"}`)
	if out := w.ok("u1", "GET", "/api/people/1/weekly", ""); !strings.Contains(out, `"seen":true`) {
		t.Errorf("after opening it: %s", out)
	}
	out := w.ok("", "GET", "/api/people/1/weeks/2027-03-08", "")
	for _, part := range []string{`"steps":70000`, `"steps_change":25`, `"active_days":7`, `"target_days":7`, `"streak":7`, `"run_m":12340`, `"distance_km":null`} {
		if !strings.Contains(out, part) {
			t.Errorf("%s is missing in %s", part, out)
		}
	}
	for _, bad := range []string{"2027-03-09", "2027-03-15", "x"} {
		if code, _ := w.send("", "GET", "/api/people/1/weeks/"+bad, ""); code != http.StatusBadRequest {
			t.Errorf("%s gave %d", bad, code)
		}
	}
}

func TestOnlyThePersonDecides(t *testing.T) {
	w := newWorld(t, "2027-03-10 12:00")
	w.ok("u1", "PUT", "/api/people/1/home/reminders", reminders)
	for _, c := range [][3]string{
		{"PUT", "/api/people/1/home/sensors", `{"on":true}`},
		{"PUT", "/api/people/1/home/reminders", reminders},
		{"POST", "/api/people/1/home/test", ""},
		{"PUT", "/api/people/1/weekly", `{"on":true,"ready_at":"20:00"}`},
		{"PUT", "/api/people/1/weekly/seen", `{"week":"2027-03-08"}`},
	} {
		if code, _ := w.send("u2", c[0], c[1], c[2]); code != http.StatusForbidden {
			t.Errorf("%s %s by someone else gave %d", c[0], c[1], code)
		}
	}
	if out := w.ok("u2", "GET", "/api/people/1/home", ""); strings.Contains(out, "iphone") || !strings.Contains(out, `"may_change":false`) {
		t.Errorf("someone else sees %s", out)
	}
	if out := w.ok("u1", "GET", "/api/people/1/home", ""); !strings.Contains(out, `"name":"Annas iPhone"`) {
		t.Errorf("the owner sees %s", out)
	}
	w.ok("u1", "POST", "/api/people/1/home/test", "")
	w.sent("mobile_app_annas_iphone: Fitness Tracker | This phone gets your reminders.")
	for _, bad := range []string{
		strings.Replace(reminders, "19:00", "24:00", 1),
		strings.Replace(reminders, "mobile_app_annas_iphone", "notify", 1),
		strings.Replace(reminders, "mobile_app_annas_iphone", "mobile_app_x/../../light/turn_on", 1),
	} {
		if code, _ := w.send("u1", "PUT", "/api/people/1/home/reminders", bad); code != http.StatusBadRequest {
			t.Errorf("%s gave %d", bad, code)
		}
	}
}
