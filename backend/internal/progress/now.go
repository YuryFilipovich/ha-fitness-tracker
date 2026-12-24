package progress

import (
	"context"
	"database/sql"
	"slices"
	"strconv"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
)

// Now is where a person stands today, for sensors and reminders. It is worked out
// every minute, so it only reads as many days as it needs.
type Now struct {
	Day    Day    // today
	Streak Streak // Best is not filled in
	Goal   *GoalStatus
}

// Today returns where a person stands at a moment.
func Today(ctx context.Context, db *sql.DB, person int64, now time.Time) (*Now, error) {
	date := day.Of(now)
	year, err := strconv.Atoi(date[:4])
	if err != nil {
		return nil, err
	}
	year = max(year, firstGoalYear)
	newYear := strconv.Itoa(year) + "-01-01"
	n := &Now{}
	goals, err := Goals(ctx, db, person)
	if err != nil {
		return nil, err
	}
	if target := goals[year]; target > 0 {
		var done int64
		if err := db.QueryRowContext(ctx, `SELECT ifnull(SUM(steps), 0) FROM daily_totals
			WHERE person_id = ? AND date >= ? AND date < ?`, person, newYear, date).Scan(&done); err != nil {
			return nil, err
		}
		goal := Goal(year, target, done, date)
		n.Goal = &goal
	}
	days, streak, err := streakBefore(ctx, db, person, date, date)
	if err != nil {
		return nil, err
	}
	n.Day, n.Streak = days[len(days)-1], Streak{Current: streak.Current, Today: streak.Today}
	return n, nil
}

// StreakOn returns the length of the run of active days that reaches a date.
func StreakOn(ctx context.Context, db *sql.DB, person int64, date, today string) (int, error) {
	_, s, err := streakBefore(ctx, db, person, date, today)
	return s.Current, err
}

// streakBefore reads back from a date until the streak that reaches it is complete.
func streakBefore(ctx context.Context, db *sql.DB, person int64, date, today string) ([]Day, Streak, error) {
	for span := 60; ; span *= 4 {
		days, err := LoadPlain(ctx, db, person, day.Add(date, 1-span), date)
		if err != nil {
			return nil, Streak{}, err
		}
		// Days off do not count, so the length alone does not tell where the streak began.
		if slices.ContainsFunc(days, func(d Day) bool { return !d.Active() && Gap(d, today) }) {
			return days, FindStreak(days, today, Day.Active), nil
		}
	}
}
