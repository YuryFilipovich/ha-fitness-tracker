package week

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

func open(t *testing.T, rows string) *sql.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'Ann', '#ffffff'), (2, 'Bob', '#ffffff');` + rows); err != nil {
		t.Fatal(err)
	}
	return db
}

func build(t *testing.T, db *sql.DB, monday, today string) *Summary {
	t.Helper()
	s, err := Build(context.Background(), db, 1, monday, today)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestWeekOverNewYear has a week that belongs to two years, in which only the second one
// has a goal of its own, and rows of the days around it and of someone else.
func TestWeekOverNewYear(t *testing.T) {
	db := open(t, `
		INSERT INTO step_goals VALUES (1, 2027, 3650000), (1, 2028, 7320000);
		INSERT INTO daily_metrics (person_id, date, steps_auto, distance_km_auto, sleep_min_auto) VALUES
			(1, '2027-12-26', 99999, 90, 900), (1, '2027-12-27', 10000, 8.04, 420), (1, '2027-12-28', 9999, 7.03, 431),
			(1, '2027-12-31', 12000, NULL, 0), (1, '2028-01-01', 19999, NULL, NULL), (1, '2028-01-02', 20000, NULL, NULL),
			(1, '2028-01-03', 99999, 90, 900), (2, '2027-12-29', 50000, 40, 400);
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES
			(1, 7, '2027-12-29', 1, 10, ''), (1, 7, '2027-12-29', 2, 12, ''), (1, 7, '2028-01-01', NULL, 30, ''), (1, 3, '2027-12-29', 1, 60, ''),
			(1, 7, '2028-01-03', 1, 500, ''), (2, 7, '2027-12-29', 1, 500, '');
		INSERT INTO runs (person_id, date, distance_m, seconds, client_key, created_at) VALUES
			(1, '2028-01-02', 5000, 1500, 'a', ''), (1, '2028-01-02', 2500, 900, 'b', ''), (1, '2027-12-26', 9000, 3000, 'c', '')`)
	s := build(t, db, "2027-12-27", "2028-02-01")
	if s.To != "2028-01-02" || len(s.Days) != 7 {
		t.Fatalf("to %s, %d days", s.To, len(s.Days))
	}
	if *s.Steps != 71998 || *s.DistanceKm != 15.1 || *s.SleepMin != 426 {
		t.Errorf("%d steps, %v km, %d min", *s.Steps, *s.DistanceKm, *s.SleepMin)
	}
	// 10,000 a day in 2027 and 20,000 in 2028: the 27th, the 31st and 2 January.
	if *s.TargetDays != 3 || s.ActiveDays != 5 || s.ExerciseDays != 3 {
		t.Errorf("target on %d days, active on %d, exercised on %d", *s.TargetDays, s.ActiveDays, s.ExerciseDays)
	}
	if s.BestDay.Date != "2028-01-02" || s.Runs != 2 || s.RunM != 7500 || s.Streak != 3 {
		t.Errorf("best %+v, %d runs, %d m, a streak of %d", s.BestDay, s.Runs, s.RunM, s.Streak)
	}
	if got := fmt.Sprint(s.Exercises); got != "[{Squats reps  52 2} {Plank seconds  60 1}]" {
		t.Error(got)
	}
	if s.StepsChange != nil {
		t.Errorf("compared with a week that has gaps: %d%%", *s.StepsChange)
	}
}

func TestStepsAgainstTheWeekBefore(t *testing.T) {
	db := open(t, "")
	for i, n := range []int{8000, 8000, 8000, 0, 8000, 8000, 8000, 10000, 10000, 10000, 1} {
		if _, err := db.Exec(`INSERT INTO daily_metrics (person_id, date, steps_auto) VALUES (1, ?, ?)`, day.Add("2027-03-01", i), n); err != nil {
			t.Fatal(err)
		}
	}
	// Thursday has just begun. It may not make the week look bad.
	if s := build(t, db, "2027-03-08", "2027-03-11"); s.StepsChange == nil || *s.StepsChange != 25 {
		t.Errorf("on Thursday: %v", s.StepsChange)
	}
	if s := build(t, db, "2027-03-08", "2027-03-08"); s.StepsChange != nil {
		t.Errorf("on Monday there is nothing to compare: %d", *s.StepsChange)
	}
	if s := build(t, db, "2027-03-15", "2027-03-11"); s.Steps != nil || len(s.Days) != 0 || !s.Empty() {
		t.Errorf("a week to come: %+v", s)
	}
	if s := build(t, db, "2026-06-01", "2027-03-11"); !s.Empty() || s.Streak != 0 {
		t.Errorf("a week without records: %+v", s)
	}
}

func TestReady(t *testing.T) {
	for _, x := range []struct{ now, want string }{
		{"2027-03-14 19:59", "2027-03-01"}, {"2027-03-14 20:00", "2027-03-08"}, {"2027-03-15 00:00", "2027-03-08"},
		// The clocks change on these Sundays.
		{"2027-03-28 20:00", "2027-03-22"}, {"2027-10-31 19:59", "2027-10-18"}, {"2027-10-31 20:00", "2027-10-25"},
		{"2027-01-01 12:00", "2026-12-21"}, {"2027-01-03 20:00", "2026-12-28"},
	} {
		now, err := time.ParseInLocation("2006-01-02 15:04", x.now, day.Location())
		if err != nil {
			t.Fatal(err)
		}
		if got := Ready(now.UTC(), "20:00"); got != x.want {
			t.Errorf("at %s the week of %s is ready, want %s", x.now, got, x.want)
		}
	}
}
