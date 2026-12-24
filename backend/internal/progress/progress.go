// Package progress turns the saved days into streaks, records and goal status.
//
// The rules, which every screen shares:
//   - The step target of a day is the year's goal divided by the days in that year.
//   - A day is active when the step target was met or any exercise was logged.
//     A run counts as an exercise.
//   - A streak is a run of days without a gap. A past day without data is a gap.
//   - A day off (rest, sick or holiday) pauses every streak: it is no gap, and it
//     does not add to the run. If the day counts anyway, it adds as usual, so that
//     marking a day can never make a streak shorter.
//     Today only adds to a streak: until it is over, it cannot break one.
package progress

import (
	"context"
	"database/sql"
	"math"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
)

// firstGoalYear is the first year with step goals. Days before it are measured
// against its goal, so that streaks can start while the app is being tried out.
const firstGoalYear = 2027

// Day is one date with everything that counts. Nil means nothing was recorded.
type Day struct {
	Date       string
	Steps      *int64
	DistanceKm *float64
	SleepMin   *int64
	StepTarget int64           // 0 without a goal
	Amounts    map[int64]int64 // exercise id to reps, seconds, metres, or grams lifted; nil if none
	RunM       int64           // metres of the logged runs
	Logged     bool            // any exercise was logged; only LoadPlain sets it, in place of Amounts
	Off        bool            // marked as a rest, sick or holiday day
}

func (d Day) StepTargetMet() bool {
	return d.StepTarget > 0 && d.Steps != nil && *d.Steps >= d.StepTarget
}
func (d Day) Exercised() bool { return d.Logged || len(d.Amounts) > 0 || d.RunM > 0 }
func (d Day) Active() bool    { return d.StepTargetMet() || d.Exercised() }

// Load returns every date from one to the other, both included, oldest first.
// Dates without records are included too.
func Load(ctx context.Context, db *sql.DB, personID int64, from, to string) ([]Day, error) {
	days, index, err := load(ctx, db, personID, from, to)
	if err != nil {
		return nil, err
	}
	logged, err := db.QueryContext(ctx, `SELECT date, exercise_id, SUM(amount * ifnull(weight_g, 1)) FROM exercise_entries
		WHERE person_id = ? AND date BETWEEN ? AND ? GROUP BY date, exercise_id`, personID, from, to)
	if err != nil {
		return nil, err
	}
	defer logged.Close()
	for logged.Next() {
		var date string
		var exercise, amount int64
		if err := logged.Scan(&date, &exercise, &amount); err != nil {
			return nil, err
		}
		d := &days[index[date]]
		if d.Amounts == nil {
			d.Amounts = map[int64]int64{}
		}
		d.Amounts[exercise] = amount
	}
	return days, logged.Err()
}

// LoadPlain is Load without the Amounts, for those who only ask whether anything was
// logged. Over years of records it takes less than half the time.
func LoadPlain(ctx context.Context, db *sql.DB, personID int64, from, to string) ([]Day, error) {
	days, index, err := load(ctx, db, personID, from, to)
	if err != nil {
		return nil, err
	}
	logged, err := db.QueryContext(ctx, `SELECT DISTINCT date FROM exercise_entries
		WHERE person_id = ? AND date BETWEEN ? AND ?`, personID, from, to)
	if err != nil {
		return nil, err
	}
	defer logged.Close()
	for logged.Next() {
		var date string
		if err := logged.Scan(&date); err != nil {
			return nil, err
		}
		days[index[date]].Logged = true
	}
	return days, logged.Err()
}

// load reads everything but the exercises, and returns the place of each date.
func load(ctx context.Context, db *sql.DB, personID int64, from, to string) ([]Day, map[string]int, error) {
	start, err := time.Parse(time.DateOnly, from)
	if err != nil {
		return nil, nil, err
	}
	end, err := time.Parse(time.DateOnly, to)
	if err != nil {
		return nil, nil, err
	}
	goals, err := Goals(ctx, db, personID)
	if err != nil {
		return nil, nil, err
	}
	days := []Day{}
	index := map[string]int{}
	for t := start; !t.After(end); t = t.AddDate(0, 0, 1) {
		date := t.Format(time.DateOnly)
		index[date] = len(days)
		days = append(days, Day{Date: date, StepTarget: dailyTarget(goals, t.Year())})
	}

	rows, err := db.QueryContext(ctx, `SELECT date, steps, distance_km, sleep_min FROM daily_totals
		WHERE person_id = ? AND date BETWEEN ? AND ?`, personID, from, to)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var date string
		var steps, sleep *int64
		var km *float64
		if err := rows.Scan(&date, &steps, &km, &sleep); err != nil {
			return nil, nil, err
		}
		d := &days[index[date]]
		d.Steps, d.DistanceKm, d.SleepMin = steps, km, sleep
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	runs, err := db.QueryContext(ctx, `SELECT date, SUM(distance_m) FROM runs
		WHERE person_id = ? AND date BETWEEN ? AND ? GROUP BY date`, personID, from, to)
	if err != nil {
		return nil, nil, err
	}
	defer runs.Close()
	for runs.Next() {
		var date string
		var metres int64
		if err := runs.Scan(&date, &metres); err != nil {
			return nil, nil, err
		}
		days[index[date]].RunM = metres
	}
	if err := runs.Err(); err != nil {
		return nil, nil, err
	}

	off, err := db.QueryContext(ctx, `SELECT date FROM days_off
		WHERE person_id = ? AND date BETWEEN ? AND ?`, personID, from, to)
	if err != nil {
		return nil, nil, err
	}
	defer off.Close()
	for off.Next() {
		var date string
		if err := off.Scan(&date); err != nil {
			return nil, nil, err
		}
		days[index[date]].Off = true
	}
	return days, index, off.Err()
}

// FirstDate is the earliest date with any record, or "" if there is none. Records
// from before day.First, which older versions accepted, do not count.
func FirstDate(ctx context.Context, db *sql.DB, personID int64) (string, error) {
	var first sql.NullString
	// Two separate lookups, so that each can stop at its first row.
	err := db.QueryRowContext(ctx, `SELECT MIN(date) FROM (
			SELECT * FROM (SELECT date FROM daily_totals WHERE person_id = ?1
				AND (steps IS NOT NULL OR distance_km IS NOT NULL OR sleep_min IS NOT NULL)
				ORDER BY date LIMIT 1)
			UNION ALL SELECT MIN(date) FROM exercise_entries WHERE person_id = ?1
			UNION ALL SELECT MIN(date) FROM runs WHERE person_id = ?1)`, personID).Scan(&first)
	if first.Valid {
		return max(first.String, day.First), err
	}
	return "", err
}

// Goals returns the yearly step goals by year.
func Goals(ctx context.Context, db *sql.DB, personID int64) (map[int]int64, error) {
	rows, err := db.QueryContext(ctx, `SELECT year, target FROM step_goals WHERE person_id = ?`, personID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	goals := map[int]int64{}
	for rows.Next() {
		var year int
		var target int64
		if err := rows.Scan(&year, &target); err != nil {
			return nil, err
		}
		goals[year] = target
	}
	return goals, rows.Err()
}

func dailyTarget(goals map[int]int64, year int) int64 {
	year = max(year, firstGoalYear)
	return int64(math.Ceil(float64(goals[year]) / float64(daysIn(year))))
}

func daysIn(year int) int { return time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC).YearDay() }

// Streak describes runs of days. Dates are empty while there is no run. With days
// off in between, there are more dates from BestFrom to BestTo than Best says.
type Streak struct {
	Current  int    `json:"current"`
	Today    bool   `json:"today"` // today already counts
	Best     int    `json:"best"`
	BestFrom string `json:"best_from"`
	BestTo   string `json:"best_to"`
}

// FindStreak looks for runs of days for which hit is true. Days must follow each
// other, oldest first, as Load returns them. If the last one is today, it is not
// held against the current run. For a finished period pass "" as today: Current
// is then the run that reaches the last day.
func FindStreak(days []Day, today string, hit func(Day) bool) Streak {
	var s Streak
	run, from := 0, ""
	for _, d := range days {
		switch {
		case hit(d):
			if run == 0 {
				from = d.Date
			}
			run++
			s.Today = d.Date == today
			if run > s.Best {
				s.Best, s.BestFrom, s.BestTo = run, from, d.Date
			}
		case Gap(d, today):
			run = 0
		}
	}
	s.Current = run
	return s
}

// Gap reports whether a day that does not count for a streak ends it.
func Gap(d Day, today string) bool { return !d.Off && d.Date != today }

// GoalStatus compares the steps up to yesterday with an even pace.
type GoalStatus struct {
	Year         int     `json:"year"`
	Target       int64   `json:"target"`
	DailyTarget  int64   `json:"daily_target"`
	Started      bool    `json:"started"` // false before 1 January
	Done         int64   `json:"done"`    // up to yesterday
	Expected     int64   `json:"expected"`
	DaysAhead    float64 `json:"days_ahead"` // negative when behind
	Status       string  `json:"status"`     // on_track, ahead or behind
	Left         int64   `json:"left"`
	NeededPerDay int64   `json:"needed_per_day"`
	Finish       *string `json:"finish"`  // projected date; nil without steps and once the target is reached
	Reached      *string `json:"reached"` // the day the target was reached; nil until then
}

// Goal works out the status of a yearly target on the morning of today.
// done is the total from 1 January up to yesterday.
func Goal(year int, target, done int64, today string) GoalStatus {
	n := daysIn(year)
	g := GoalStatus{Year: year, Target: target, DailyTarget: dailyTarget(map[int]int64{year: target}, year),
		Done: done, Left: max(0, target-done), Status: "on_track", NeededPerDay: 0}
	t, err := time.Parse(time.DateOnly, today)
	g.Started = err == nil && t.Year() >= year
	if !g.Started {
		g.NeededPerDay = g.DailyTarget
		return g
	}
	completed := min(t.YearDay()-1, n)
	if t.Year() > year {
		completed = n
	}
	pace := float64(target) / float64(n)
	expected := pace * float64(completed)
	g.Expected = int64(math.Round(expected))
	g.DaysAhead = math.Round((float64(done)-expected)/pace*10) / 10
	switch {
	case g.DaysAhead > 1:
		g.Status = "ahead"
	case g.DaysAhead < -1:
		g.Status = "behind"
	}
	if daysLeft := n - completed; daysLeft > 0 {
		g.NeededPerDay = int64(math.Ceil(float64(g.Left) / float64(daysLeft)))
	}
	if done > 0 && done < target && completed > 0 {
		// Whole numbers, because a rounding error would move the date by a day.
		need := (target*int64(completed) + done - 1) / done
		// Further away than this is no useful forecast.
		if need <= 3660 {
			finish := time.Date(year, 1, int(need), 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
			g.Finish = &finish
		}
	}
	return g
}

// Best is a record and the first day it was set.
type Best struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

// FindBest returns the day with the highest value, or nil if none is above zero.
func FindBest(days []Day, value func(Day) float64) *Best {
	var best *Best
	for _, d := range days {
		if v := value(d); v > 0 && (best == nil || v > best.Value) {
			best = &Best{d.Date, v}
		}
	}
	return best
}

func StepsOf(d Day) float64 {
	if d.Steps == nil {
		return 0
	}
	return float64(*d.Steps)
}

func DistanceOf(d Day) float64 {
	if d.DistanceKm == nil {
		return 0
	}
	return *d.DistanceKm
}

// AmountOf returns what was done of one exercise.
func AmountOf(exercise int64) func(Day) float64 {
	return func(d Day) float64 { return float64(d.Amounts[exercise]) }
}
