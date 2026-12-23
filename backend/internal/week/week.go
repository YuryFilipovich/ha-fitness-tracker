// Package week sums up one week, from Monday to Sunday.
package week

import (
	"context"
	"database/sql"
	"math"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/goals"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
)

type Day struct {
	Date      string `json:"date"`
	Steps     *int64 `json:"steps"`
	TargetMet bool   `json:"target_met"`
	Active    bool   `json:"active"`
	Off       bool   `json:"off"` // a day off, which pauses the streak
}

type Exercise struct {
	Name    string `json:"name"`
	Unit    string `json:"unit"`
	Counted string `json:"count_name"`
	Total   int64  `json:"total"`
	Days    int    `json:"days"`
}

// Summary is what happened in one week. Nil means nothing was recorded.
type Summary struct {
	From         string         `json:"from"` // Monday
	To           string         `json:"to"`   // Sunday
	Days         []Day          `json:"days"` // up to today
	Steps        *int64         `json:"steps"`
	StepsChange  *int64         `json:"steps_change"` // per cent, see change
	DistanceKm   *float64       `json:"distance_km"`
	SleepMin     *int64         `json:"sleep_min"` // average of the recorded nights
	BestDay      *progress.Best `json:"best_day"`
	ActiveDays   int            `json:"active_days"`
	TargetDays   *int           `json:"target_days"` // nil without a step goal
	ExerciseDays int            `json:"exercise_days"`
	Exercises    []Exercise     `json:"exercises"` // the most practised first
	Goals        []goals.Goal   `json:"goals"`     // weekly goals, if the person uses them
	Runs         int            `json:"runs"`
	RunM         int64          `json:"run_m"`
	Streak       int            `json:"streak"` // active days in a row on the last day
}

// Empty reports whether nothing at all was recorded.
func (s *Summary) Empty() bool {
	return s.Steps == nil && s.DistanceKm == nil && s.SleepMin == nil && s.ExerciseDays == 0
}

func addDays(date string, n int) string {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, n).Format(time.DateOnly)
}

// Build sums up the week that starts on monday, as far as it has passed today.
func Build(ctx context.Context, db *sql.DB, person int64, monday, today string) (*Summary, error) {
	s := &Summary{From: monday, To: addDays(monday, 6), Days: []Day{}, Exercises: []Exercise{}, Goals: []goals.Goal{}}
	last := min(s.To, today)
	if last < monday {
		return s, nil
	}
	both, err := progress.Load(ctx, db, person, addDays(monday, -7), last)
	if err != nil {
		return nil, err
	}
	before, days := both[:7], both[7:]
	var nights, asleep int64
	for _, d := range days {
		s.Days = append(s.Days, Day{d.Date, d.Steps, d.StepTargetMet(), d.Active(), d.Off})
		if d.Steps != nil {
			add(&s.Steps, *d.Steps)
		}
		if d.DistanceKm != nil {
			add(&s.DistanceKm, *d.DistanceKm)
		}
		if d.SleepMin != nil {
			nights++
			asleep += *d.SleepMin
		}
		if d.Active() {
			s.ActiveDays++
		}
		if d.Exercised() {
			s.ExerciseDays++
		}
		if d.StepTarget > 0 {
			if s.TargetDays == nil {
				s.TargetDays = new(int)
			}
			if d.StepTargetMet() {
				*s.TargetDays++
			}
		}
	}
	if s.DistanceKm != nil {
		*s.DistanceKm = math.Round(*s.DistanceKm*10) / 10
	}
	if nights > 0 {
		average := (asleep + nights/2) / nights
		s.SleepMin = &average
	}
	s.BestDay = progress.FindBest(days, progress.StepsOf)
	s.StepsChange = change(before, days, today)
	if s.Streak, err = progress.StreakOn(ctx, db, person, last, today); err != nil {
		return nil, err
	}

	if s.Goals, err = goals.Week(ctx, db, person, last); err != nil {
		return nil, err
	}

	rows, err := db.QueryContext(ctx, `
		SELECT x.name, x.unit, x.count_name, SUM(e.amount * ifnull(e.weight_g, 1)), COUNT(DISTINCT e.date) AS days
		  FROM exercise_entries e JOIN exercises x ON x.id = e.exercise_id
		 WHERE e.person_id = ? AND e.date BETWEEN ? AND ?
		 GROUP BY x.id ORDER BY days DESC, x.position, x.id`, person, monday, last)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var x Exercise
		if err := rows.Scan(&x.Name, &x.Unit, &x.Counted, &x.Total, &x.Days); err != nil {
			return nil, err
		}
		s.Exercises = append(s.Exercises, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	err = db.QueryRowContext(ctx, `SELECT COUNT(*), ifnull(SUM(distance_m), 0) FROM runs
		WHERE person_id = ? AND date BETWEEN ? AND ?`, person, monday, last).Scan(&s.Runs, &s.RunM)
	return s, err
}

// change compares the steps with the same days of the week before, in per cent. The
// unfinished today is left out on both sides. It is nil unless every compared day has
// steps, because a missing day would look like a bad or a good week.
func change(before, days []progress.Day, today string) *int64 {
	var was, is int64
	n := 0
	for i, d := range days {
		if d.Date == today {
			break
		}
		if d.Steps == nil || before[i].Steps == nil {
			return nil
		}
		is += *d.Steps
		was += *before[i].Steps
		n++
	}
	if n == 0 || was == 0 {
		return nil
	}
	percent := int64(math.Round(float64(is-was) / float64(was) * 100))
	return &percent
}

func add[T int64 | float64](sum **T, n T) {
	if *sum == nil {
		*sum = new(T)
	}
	**sum += n
}

// Ready returns the Monday of the newest summary that is ready: this week's from
// Sunday at the chosen time (HH:MM), the last one before that.
func Ready(now time.Time, at string) string {
	now = now.In(day.Location)
	monday := goals.Monday(now.Format(time.DateOnly))
	if now.Weekday() == time.Sunday && now.Format("15:04") >= at {
		return monday
	}
	return addDays(monday, -7)
}
