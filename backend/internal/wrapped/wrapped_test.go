package wrapped

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/yuryfilipovich/fitness-tracker/backend/internal/progress"
	"github.com/yuryfilipovich/fitness-tracker/backend/internal/store"
)

type env struct {
	t   *testing.T
	db  *sql.DB
	mux *http.ServeMux
	now time.Time
}

func newEnv(t *testing.T, now string) *env {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	e := &env{t: t, db: db, mux: http.NewServeMux()}
	if e.now, err = time.Parse(time.RFC3339, now); err != nil {
		t.Fatal(err)
	}
	e.exec(`INSERT INTO people (id, name, colour) VALUES (901, 'First', '#ff8800'), (902, 'Second', '#0088ff')`)
	Register(e.mux, db, func() time.Time { return e.now })
	return e
}

func (e *env) exec(query string, args ...any) {
	e.t.Helper()
	if _, err := e.db.Exec(query, args...); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) steps(person int, date string, n int) {
	e.t.Helper()
	e.exec(`INSERT INTO daily_metrics (person_id, date, steps_auto) VALUES (?, ?, ?)`, person, date, n)
}

// log stores sets, or one day total if only total is given.
func (e *env) log(person int, date, slug string, total int, sets ...int) {
	e.t.Helper()
	const insert = `INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at)
		VALUES (?, (SELECT id FROM exercises WHERE slug = ?), ?, ?, ?, '2027-01-01T00:00:00Z')`
	for i, n := range sets {
		e.exec(insert, person, slug, date, i+1, n)
	}
	if total > 0 {
		e.exec(insert, person, slug, date, nil, total)
	}
}

func (e *env) get(path string, wantStatus int) (r response) {
	e.t.Helper()
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	if rec.Code != wantStatus {
		e.t.Fatalf("GET %s: status %d, want %d: %s", path, rec.Code, wantStatus, rec.Body)
	}
	if wantStatus == 200 {
		if err := json.NewDecoder(rec.Body).Decode(&r); err != nil {
			e.t.Fatal(err)
		}
	}
	return r
}

func (e *env) summary(person int) *Summary {
	e.t.Helper()
	return e.get(fmt.Sprintf("/api/people/%d/wrapped", person), 200).Summary
}

func best(date string, value float64) progress.Best { return progress.Best{Date: date, Value: value} }

func equal(t *testing.T, what string, got, want any) {
	t.Helper()
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if string(g) != string(w) {
		t.Errorf("%s: got %s, want %s", what, g, w)
	}
}

// A made-up year with rules simple enough to work out every figure by hand:
//   - 10,000 steps and 7.5 km a day, 14,000 steps on the 52 Sundays, 31,000 on
//     24 December and no record at all on 15 January
//   - from 1 February 420 minutes of sleep, but 500 on 28 March
//   - push-ups 12 + 12 + 10 on the 52 Mondays, a plank total of 120 s on the first
//     of each month and one set of 90 s on 15 June
func fullYear(e *env) {
	for d := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() == 2027; d = d.AddDate(0, 0, 1) {
		date := d.Format(time.DateOnly)
		if d.Weekday() == time.Monday {
			e.log(901, date, "push-ups", 0, 12, 12, 10)
		}
		if d.Day() == 1 {
			e.log(901, date, "plank", 120)
		}
		if date == "2027-01-15" {
			continue
		}
		steps := 10000
		if d.Weekday() == time.Sunday {
			steps = 14000
		}
		if date == "2027-12-24" {
			steps = 31000
		}
		var sleep any
		if d.Month() > 1 {
			sleep = 420
		}
		if date == "2027-03-28" {
			sleep = 500
		}
		e.exec(`INSERT INTO daily_metrics (person_id, date, steps_auto, distance_km_auto, sleep_min_auto) VALUES (901, ?, ?, 7.5, ?)`,
			date, steps, sleep)
	}
	e.log(901, "2027-06-15", "plank", 0, 90)
	e.exec(`INSERT INTO step_goals (person_id, year, target) VALUES (901, 2027, 3650000), (901, 2028, 1)`)
}

func TestFullYear(t *testing.T) {
	e := newEnv(t, "2028-01-02T09:00:00Z")
	fullYear(e)
	// Neither the days around the year nor the other person may be counted.
	e.steps(901, "2026-12-31", 90000)
	e.steps(901, "2028-01-01", 90000)
	e.log(901, "2028-01-01", "squats", 500)
	e.steps(902, "2027-05-05", 70000)

	answer := e.get("/api/people/901/wrapped", 200)
	equal(t, "years", answer.Years, []int{2028, 2027})
	s := answer.Summary
	if s == nil || s.Year != 2027 || !s.Complete || s.Days != 365 || s.From != "2027-01-01" || s.To != "2027-12-31" {
		t.Fatalf("got %+v", s)
	}
	equal(t, "missing", s.Missing, []string{"2027-01-15"})

	// 364 × 10,000 + 52 × 4,000 + 21,000
	equal(t, "steps", s.Steps.Total, 3869000)
	equal(t, "days with steps", s.Steps.Days, 364)
	equal(t, "average", s.Steps.Average, 10629)
	equal(t, "best day", s.Steps.Best, best("2027-12-24", 31000))
	equal(t, "daily counts", len(s.Steps.Daily), 365)
	equal(t, "no count on 15 January", s.Steps.Daily[14], nil)
	equal(t, "goal", s.Steps.Goal, 3650000)
	// After day 346: 345 × 10,000 + 50 Sundays × 4,000 = exactly the goal
	equal(t, "goal met", s.Steps.GoalMet, "2027-12-12")
	equal(t, "January", s.Steps.Months[0], 320000)  // 30 days, 5 Sundays
	equal(t, "February", s.Steps.Months[1], 296000) // 28 days, 4 Sundays
	// The 53 Fridays lose 15 January and gain the 21,000 extra steps.
	equal(t, "weekdays", s.Steps.Weekdays, []int{10000, 10000, 10000, 10000, 10404, 10000, 14000})

	equal(t, "distance", s.Distance.TotalKm, 2730)
	equal(t, "nights", s.Sleep.Nights, 334)
	equal(t, "average night", s.Sleep.AverageMin, 420)
	equal(t, "longest night", s.Sleep.Longest, best("2027-03-28", 500))
	equal(t, "sleep per month", s.Sleep.Months[:3], []any{nil, 420, 423})

	x := s.Exercises
	equal(t, "reps", x.Reps, 34*52)
	equal(t, "seconds", x.Seconds, 12*120+90)
	equal(t, "exercise days", x.Days, 52+13-3) // 1 February, March and November are Mondays
	equal(t, "exercise days in June", x.Months[5], 4+2)
	want := []Item{
		{"push-ups", "Push-ups", "reps", 1768, 52, best("2027-01-04", 34), new(best("2027-01-04", 12))},
		{"plank", "Plank", "seconds", 1530, 13, best("2027-01-01", 120), new(best("2027-06-15", 90))},
	}
	equal(t, "items", x.Items, want)

	equal(t, "active days", s.Active.Days, 364)
	equal(t, "calendar", s.Active.Calendar[:16], "3113111111311101")
	equal(t, "longest streak", s.Active.Longest, Streak{"2027-01-16", "2027-12-31", 350})
}

func TestPreviewDuringTheYear(t *testing.T) {
	e := newEnv(t, "2027-01-20T12:00:00Z")
	fullYear(e)
	e.exec(`DELETE FROM daily_metrics WHERE date = '2027-01-20'`)
	s := e.summary(901)
	if s.Complete || s.To != "2027-01-20" || s.Days != 20 {
		t.Fatalf("got %+v", s)
	}
	equal(t, "today is not missing yet", s.Missing, []string{"2027-01-15"})
	equal(t, "steps", s.Steps.Total, 18*10000+3*4000)
	equal(t, "too early for weekdays", s.Steps.Weekdays, nil)
	equal(t, "goal not met", s.Steps.GoalMet, nil)
	equal(t, "future months", s.Steps.Months[1], nil)
	equal(t, "longest streak", s.Active.Longest, Streak{"2027-01-01", "2027-01-14", 14})
	if s.Sleep != nil {
		t.Errorf("sleep without a night: %+v", s.Sleep)
	}
}

func TestOnlyWhatWasRecordedIsShown(t *testing.T) {
	e := newEnv(t, "2027-03-02T12:00:00Z")
	s := e.summary(902)
	if s.Steps != nil || s.Distance != nil || s.Sleep != nil || s.Exercises != nil || s.Active != nil || len(s.Missing) != 0 {
		t.Fatalf("got %+v", s)
	}
	// Someone without a step goal is active through exercise alone.
	e.steps(902, "2027-03-01", 25000)
	e.log(902, "2027-02-28", "wall-sit", 0, 40, 50)
	s = e.summary(902)
	equal(t, "active", s.Active.Days, 1)
	equal(t, "streak", s.Active.Longest, Streak{"2027-02-28", "2027-02-28", 1})
	equal(t, "goal", s.Steps.Goal, nil)
	equal(t, "best set", s.Exercises.Items[0].BestSet, best("2027-02-28", 50))
}

func TestCorrectionCounts(t *testing.T) {
	e := newEnv(t, "2027-03-02T12:00:00Z")
	e.steps(901, "2027-03-01", 5000)
	e.exec(`UPDATE daily_metrics SET steps_manual = 8000`)
	equal(t, "steps", e.summary(901).Steps.Total, 8000)
}

func TestWhichYear(t *testing.T) {
	for now, want := range map[string]struct {
		years []int
		year  int
	}{
		"2026-12-31T22:59:59Z": {[]int{}, 0}, // still 2026 in Warsaw
		"2026-12-31T23:00:00Z": {[]int{2027}, 2027},
		"2027-12-31T22:59:59Z": {[]int{2027}, 2027},
		"2028-01-31T12:00:00Z": {[]int{2028, 2027}, 2027},
		"2028-02-01T12:00:00Z": {[]int{2028, 2027}, 2028},
	} {
		got := newEnv(t, now).get("/api/people/901/wrapped", 200)
		year := 0
		if got.Summary != nil {
			year = got.Summary.Year
		}
		if !reflect.DeepEqual(got.Years, want.years) || year != want.year {
			t.Errorf("%s: got %v and %d, want %v and %d", now, got.Years, year, want.years, want.year)
		}
	}
}

func TestLeapYear(t *testing.T) {
	e := newEnv(t, "2029-01-01T12:00:00Z")
	e.exec(`INSERT INTO step_goals (person_id, year, target) VALUES (901, 2028, 3660000)`)
	e.steps(901, "2028-02-29", 10000)
	s := e.summary(901)
	equal(t, "days", s.Days, 366)
	equal(t, "calendar", strings.Trim(s.Active.Calendar, "0"), "1")
}

func TestBadRequests(t *testing.T) {
	e := newEnv(t, "2027-03-02T12:00:00Z")
	e.get("/api/people/999/wrapped", 404)
	e.get("/api/people/x/wrapped", 404)
	for _, year := range []string{"2026", "2028", "soon"} {
		e.get("/api/people/901/wrapped?year="+year, 400)
	}
}
