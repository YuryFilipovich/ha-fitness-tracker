package progress

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

// The example in the specification.
func TestGoalExample(t *testing.T) {
	g := Goal(2027, 5_000_000, 860_000, "2027-03-02")
	if g.Expected != 821_918 || g.DaysAhead != 2.8 || g.Status != "ahead" || g.Left != 4_140_000 ||
		g.NeededPerDay != 13_574 || g.DailyTarget != 13_699 || *g.Finish != "2027-12-15" {
		t.Errorf("got %+v, finish %s", g, *g.Finish)
	}
}

func TestGoalEdges(t *testing.T) {
	if g := Goal(2027, 5_000_000, 0, "2026-12-22"); g.Started || g.NeededPerDay != 13_699 || g.Finish != nil {
		t.Errorf("before the year: %+v", g)
	}
	if g := Goal(2027, 5_000_000, 0, "2027-01-01"); !g.Started || g.Status != "on_track" || g.DaysAhead != 0 || g.Finish != nil {
		t.Errorf("first morning: %+v", g)
	}
	if g := Goal(2027, 365_000, 58_000, "2027-03-02"); g.Status != "behind" || g.DaysAhead != -2 {
		t.Errorf("behind: %+v", g)
	}
	if g := Goal(2027, 365_000, 59_000, "2027-03-02"); g.Status != "on_track" {
		t.Errorf("exactly one day behind: %+v", g)
	}
	// Exactly a fifth of the goal after a fifth of the year.
	if g := Goal(2027, 7_118_000, 1_423_600, "2027-03-15"); *g.Finish != "2027-12-31" {
		t.Errorf("even pace finishes on %s", *g.Finish)
	}
	if g := Goal(2027, 100, 120, "2027-12-31"); g.Left != 0 || g.NeededPerDay != 0 || g.Finish != nil {
		t.Errorf("reached: %+v", g)
	}
}

func TestFindStreak(t *testing.T) {
	const today = "2027-03-05"
	hit := func(d Day) bool { return d.Exercised() }
	for _, c := range []struct {
		name, days string // one letter per day up to today: x is a hit, o a day off, X both
		want       Streak
	}{
		{"nothing", ".....", Streak{}},
		{"today not done yet keeps the run", ".xxx.", Streak{Current: 3, Best: 3, BestFrom: "2027-03-02", BestTo: "2027-03-04"}},
		{"today adds", "..xxx", Streak{Current: 3, Today: true, Best: 3, BestFrom: "2027-03-03", BestTo: today}},
		{"yesterday missed", "xxx..", Streak{Best: 3, BestFrom: "2027-03-01", BestTo: "2027-03-03"}},
		{"restart today", "xx..x", Streak{Current: 1, Today: true, Best: 2, BestFrom: "2027-03-01", BestTo: "2027-03-02"}},
		{"the first of two equal runs is the record", "xx.xx", Streak{Current: 2, Today: true, Best: 2, BestFrom: "2027-03-01", BestTo: "2027-03-02"}},
		{"days off end nothing and add nothing", "xooo.", Streak{Current: 1, Best: 1, BestFrom: "2027-03-01", BestTo: "2027-03-01"}},
		{"across a day off", "xxoxx", Streak{Current: 4, Today: true, Best: 4, BestFrom: "2027-03-01", BestTo: today}},
		{"today off", ".xxxo", Streak{Current: 3, Best: 3, BestFrom: "2027-03-02", BestTo: "2027-03-04"}},
		{"active on a day off counts", ".xXx.", Streak{Current: 3, Best: 3, BestFrom: "2027-03-02", BestTo: "2027-03-04"}},
		{"a missed day beside a day off", "xxo.x", Streak{Current: 1, Today: true, Best: 2, BestFrom: "2027-03-01", BestTo: "2027-03-02"}},
		{"days off alone are no streak", "ooooo", Streak{}},
	} {
		var days []Day
		for i, r := range c.days {
			d := Day{Date: day.Add("2027-03-01", i)}
			d.Off = r == 'o' || r == 'X'
			if r == 'x' || r == 'X' {
				d.Amounts = map[int64]int64{1: 10}
			}
			days = append(days, d)
		}
		if got := FindStreak(days, today, hit); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func newDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func get(t *testing.T, db *sql.DB, now time.Time, path string, status int) answer {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, db, func() time.Time { return now })
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	if rec.Code != status {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var a answer
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil && status == 200 {
		t.Fatal(err)
	}
	return a
}

func TestProgress(t *testing.T) {
	db := newDB(t)
	if _, err := db.Exec(`
		INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff'), (2, 'B', '#ffffff');
		INSERT INTO step_goals VALUES (1, 2027, 3650000);
		INSERT INTO daily_metrics (person_id, date, steps_auto, steps_manual, distance_km_auto) VALUES
			(1, '2026-12-30', 10000, NULL, 7.5), -- measured against the 2027 goal
			(1, '2026-12-31', 9999, NULL, NULL),  -- one step short
			(1, '2027-01-01', 4000, 12000, NULL), -- corrected by hand
			(1, '2027-01-03', 20000, NULL, NULL); -- today
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES
			(1, 1, '2027-01-02', 1, 12, ''), (1, 1, '2027-01-02', 2, 15, ''),
			(1, 1, '2027-01-03', NULL, 40, ''),
			(2, 1, '2027-01-03', 1, 99, '');
		INSERT INTO runs (person_id, date, distance_m, seconds, client_key, created_at) VALUES
			(2, '2027-01-02', 5000, 1800, 'a', '')`); err != nil {
		t.Fatal(err)
	}
	// 00:30 in Warsaw on 3 January is still 2 January in UTC.
	now := time.Date(2027, 1, 2, 23, 30, 0, 0, time.UTC)
	a := get(t, db, now, "/api/people/1/progress", 200)

	if a.Today != "2027-01-03" || a.First != "2026-12-30" {
		t.Errorf("today %s, first %s", a.Today, a.First)
	}
	if len(a.Days) != historyDays || a.Days[historyDays-1].Date != a.Today {
		t.Errorf("%d days, the last is %s", len(a.Days), a.Days[len(a.Days)-1].Date)
	}
	if s := a.Streaks.Active; s.Current != 3 || !s.Today || s.BestFrom != "2027-01-01" {
		t.Errorf("active streak %+v", s)
	}
	if s := a.Streaks.Steps; s == nil || s.Current != 1 || s.Best != 1 {
		t.Errorf("steps streak %+v", s)
	}
	if a.Goal.Done != 12_000 { // neither 2026 nor today
		t.Errorf("done %d", a.Goal.Done)
	}
	if b := a.Records.Steps; b.Value != 20_000 || b.Date != "2027-01-03" {
		t.Errorf("steps record %+v", b)
	}
	x := a.Exercises[0]
	if x.Days["2027-01-02"] != 27 || x.BestDay.Value != 40 || x.BestSet.Value != 15 {
		t.Errorf("push-ups %+v, best day %+v, best set %+v", x, x.BestDay, x.BestSet)
	}

	b := get(t, db, now, "/api/people/2/progress", 200)
	if b.Goal != nil || b.Streaks.Steps != nil || b.Streaks.Active.Current != 2 { // a run, then push-ups
		t.Errorf("without a goal: %+v", b)
	}
	get(t, db, now, "/api/people/3/progress", 404)
	get(t, db, now, "/api/people/x/progress", 404)
}

// Before 0.6.0 a mistyped year was saved. Every refresh then went through centuries.
func TestMistypedYearIsLeftOut(t *testing.T) {
	db := newDB(t)
	if _, err := db.Exec(`
		INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff');
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES
			(1, 1, '0202-12-22', 1, 12, '')`); err != nil {
		t.Fatal(err)
	}
	if first, err := FirstDate(t.Context(), db, 1); err != nil || first != "2000-01-01" {
		t.Errorf("first %q, %v", first, err)
	}
}

// The sensors and reminders read back only as far as the streak goes. Weeks off must not
// hide what came before them.
func TestStreakAcrossManyDaysOff(t *testing.T) {
	db := newDB(t)
	if _, err := db.Exec(`
		INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff');
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES
			(1, 1, '2027-01-01', 1, 12, ''), (1, 1, '2027-01-03', 1, 12, ''), (1, 1, '2027-01-04', 1, 12, '');
		WITH RECURSIVE d(date) AS (SELECT '2027-01-05' UNION ALL SELECT date(date, '+1 day') FROM d WHERE date < '2027-06-30')
			INSERT INTO days_off SELECT 1, date, 'sick', '' FROM d`); err != nil {
		t.Fatal(err)
	}
	for date, want := range map[string]int{"2027-06-30": 2, "2027-07-01": 2, "2027-07-02": 0} {
		now, _ := time.Parse(time.DateOnly, date)
		n, err := Today(t.Context(), db, 1, now)
		if err != nil {
			t.Fatal(err)
		}
		if n.Streak.Current != want || n.Day.Off != (date == "2027-06-30") {
			t.Errorf("%s: %+v, off %v", date, n.Streak, n.Day.Off)
		}
		if a := get(t, db, now, "/api/people/1/progress", 200); a.Streaks.Active.Current != want {
			t.Errorf("%s on the screen: %+v", date, a.Streaks.Active)
		}
	}
}

func TestWeightsCountAsLifted(t *testing.T) {
	db := newDB(t)
	if _, err := db.Exec(`
		INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff');
		INSERT INTO exercises (id, slug, name, unit, position) VALUES (20, 'bench', 'Bench press', 'weight', 20);
		INSERT INTO exercise_choices (person_id, exercise_id, shown, position) VALUES (1, 20, 1, 0), (1, 1, 0, NULL);
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, weight_g, created_at) VALUES
			(1, 20, '2027-01-01', 1, 10, 60000, ''), (1, 20, '2027-01-01', 2, 5, 60000, ''),
			(1, 20, '2027-01-02', 1, 5, 80000, '')`); err != nil {
		t.Fatal(err)
	}
	a := get(t, db, time.Date(2027, 1, 3, 12, 0, 0, 0, time.UTC), "/api/people/1/progress", 200)
	x := a.Exercises[0]
	if x.Slug != "bench" || len(a.Exercises) != 8 { // push-ups are hidden and have no records
		t.Fatalf("%d exercises, first %+v", len(a.Exercises), x)
	}
	if x.Days["2027-01-01"] != 900_000 || *x.BestDay != (Best{"2027-01-01", 900_000}) || *x.BestSet != (Best{"2027-01-02", 80_000}) {
		t.Errorf("%+v, best day %+v, heaviest %+v", x, x.BestDay, x.BestSet)
	}
}

// Without these indexes every open page reads the whole history each minute.
func TestProgressUsesIndexes(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for query, index := range map[string]string{
		`SELECT date, exercise_id, SUM(amount * ifnull(weight_g, 1)) FROM exercise_entries
			WHERE person_id = 1 AND date BETWEEN '2027-01-01' AND '2027-12-31' GROUP BY date, exercise_id`: "COVERING INDEX exercise_entries_by_day",
		`SELECT id FROM exercise_entries WHERE person_id = 1 AND exercise_id = 1 AND set_number IS NOT NULL
			ORDER BY amount DESC, date LIMIT 1`: "exercise_entries_best_set",
	} {
		var id, parent, unused int
		var plan string
		if err := db.QueryRow(`EXPLAIN QUERY PLAN `+query).Scan(&id, &parent, &unused, &plan); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(plan, index) {
			t.Errorf("%s\nis read with: %s", query, plan)
		}
	}
}

func TestReachedGoalAndSingleDay(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'Ann', '#ffffff');
		INSERT INTO step_goals VALUES (1, 2027, 365000), (1, 2028, 3660000);
		INSERT INTO daily_metrics (person_id, date, steps_auto) VALUES
			(1, '2027-05-01', 200000), (1, '2027-05-02', 165000), (1, '2027-05-20', 900), (1, '2028-06-01', 5000);
		INSERT INTO days_off (person_id, date, reason, ha_user_id) VALUES (1, '2027-05-20', 'rest', '')`); err != nil {
		t.Fatal(err)
	}
	get := func(today, path string, code int, out any) {
		t.Helper()
		mux := http.NewServeMux()
		Register(mux, db, func() time.Time { d, _ := time.Parse(time.DateOnly, today); return d.Add(12 * time.Hour) })
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/people/1/progress"+path, nil))
		if w.Code != code {
			t.Fatal(w.Code, w.Body)
		}
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
	var a answer
	get("2027-06-30", "", 200, &a)
	if a.Goal.Reached == nil || *a.Goal.Reached != "2027-05-02" || a.Goal.Finish != nil {
		t.Errorf("goal: %+v", a.Goal)
	}
	// A year later the day still has the target of its own year.
	var d dayJSON
	get("2028-06-01", "/2027-05-20", 200, &d)
	if d.StepTarget != 1000 || d.TargetMet || !d.Off || *d.Steps != 900 {
		t.Errorf("day: %+v", d)
	}
	get("2028-06-01", "/2028-06-01", 200, &d)
	if d.StepTarget != 10000 {
		t.Errorf("today: %+v", d)
	}
	var e map[string]string
	get("2028-06-01", "/2028-06-02", 400, &e)
	get("2028-06-01", "/soon", 400, &e)
}

// A locked phone can send its sleep again without its steps.
func TestLastSyncIsThatOfTheSteps(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'A', '#fff');
		INSERT INTO sensor_readings VALUES (1, 'steps', 'sensor.example_steps', 9000, '2027-03-01', '2027-03-01T21:40:00Z'),
			(1, 'sleep', 'sensor.example_sleep', 430, '2027-03-01', '2027-03-01T23:05:00Z')`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, db, func() time.Time { return time.Date(2027, 3, 2, 0, 10, 0, 0, day.Location()) })
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/people/1/progress", nil))
	if !strings.Contains(rec.Body.String(), `"last_sync":"2027-03-01T21:40:00Z"`) {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}

// Both ways of reading the days must agree on which of them count.
func TestLoadPlainAgreesWithLoad(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
		INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ff0000'), (2, 'B', '#00ff00');
		INSERT INTO daily_metrics (person_id, date, steps_auto, sleep_min_auto) VALUES (1, '2027-03-01', 9000, 400), (1, '2027-03-04', 10, NULL);
		INSERT INTO runs (person_id, date, distance_m, seconds, note, client_key, created_at) VALUES (1, '2027-03-02', 5000, 1800, '', 'a', '');
		INSERT INTO days_off VALUES (1, '2027-03-03', 'rest', '');
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES
			(1, 1, '2027-03-04', 1, 10, ''), (1, 1, '2027-03-04', 2, 12, ''), (1, 3, '2027-03-04', NULL, 60, ''),
			(1, 1, '2027-03-06', 1, 10, ''), (2, 1, '2027-03-05', 1, 10, '')`); err != nil {
		t.Fatal(err)
	}
	full, err := Load(t.Context(), db, 1, "2027-02-28", "2027-03-05")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := LoadPlain(t.Context(), db, 1, "2027-02-28", "2027-03-05")
	if err != nil {
		t.Fatal(err)
	}
	logged := ""
	for i, d := range full {
		if len(d.Amounts) > 0 {
			logged += d.Date + " "
			full[i].Amounts, full[i].Logged = nil, true
		}
	}
	if logged != "2027-03-04 " || !reflect.DeepEqual(full, plain) {
		t.Errorf("logged on %q\nLoad      %+v\nLoadPlain %+v", logged, full, plain)
	}
}
