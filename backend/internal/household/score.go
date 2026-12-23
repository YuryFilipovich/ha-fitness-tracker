// Package household compares the people who chose to take part, and runs the
// challenges between them.
//
// People have different step goals or none, so besides plain totals there is a
// fair measure, "usual": the steps of a period as a percentage of what the same
// person usually walked in the 28 days before it. It works without a goal.
package household

import (
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
)

const (
	usualDays = 28
	// Fewer recorded days than this say little about what is usual.
	minUsualDays = 7
)

// record is everything known about one person, a day after another up to today.
type record struct {
	days  []progress.Day
	today string
}

// between returns the days of a period that have begun.
func (r record) between(from, to string) []progress.Day {
	if len(r.days) == 0 || to < r.days[0].Date {
		return nil
	}
	first, last := 0, len(r.days)
	for first < last && r.days[first].Date < from {
		first++
	}
	for last > first && r.days[last-1].Date > to {
		last--
	}
	return r.days[first:last]
}

// usual is the average number of steps a day before a date, or 0 if too few days
// were recorded.
func (r record) usual(before string) float64 {
	var sum, n int64
	for _, d := range r.between(addDays(before, -usualDays), addDays(before, -1)) {
		if d.Steps != nil {
			sum += *d.Steps
			n++
		}
	}
	if n < minUsualDays {
		return 0
	}
	return float64(sum) / float64(n)
}

// course returns the score at the end of each day of a period that has begun. The
// last value is the score now. It is nil if the measure cannot be used for this
// person.
//
// "usual" only looks at finished days, so that a morning is not held against
// anyone. Its course therefore ends yesterday. A finished day without a step
// count is counted as 0; it can be typed in later.
func (r record) course(measure, from, to string) []float64 {
	usual := 0.0
	if measure == "usual" {
		if usual = r.usual(from); usual == 0 {
			return nil
		}
	}
	out := []float64{}
	total := 0.0
	for i, d := range r.between(from, to) {
		switch measure {
		case "steps":
			total += progress.StepsOf(d)
		case "active_days":
			total += one(d.Active())
		case "exercise_days":
			total += one(d.Exercised())
		case "run_km":
			// Added up in whole metres, because tenths of a kilometre leave rounding errors.
			total += float64(d.RunM)
			out = append(out, total/1000)
			continue
		case "usual":
			if d.Date == r.today {
				return out
			}
			total += progress.StepsOf(d)
			out = append(out, total/usual/float64(i+1)*100)
			continue
		}
		out = append(out, total)
	}
	return out
}

// score is the last value of course, or nil.
func (r record) score(measure, from, to string) *float64 {
	c := r.course(measure, from, to)
	if len(c) == 0 {
		return nil
	}
	return &c[len(c)-1]
}

func one(yes bool) float64 {
	if yes {
		return 1
	}
	return 0
}

func addDays(date string, n int) string {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, n).Format(time.DateOnly)
}

// period is a stretch of time people are compared over.
type period struct{ ID, From, To string }

func periods(today string) []period {
	t, _ := time.Parse(time.DateOnly, today)
	monday := addDays(today, -(int(t.Weekday())+6)%7)
	return []period{
		{"week", monday, today},
		{"last_week", addDays(monday, -7), addDays(monday, -1)},
		{"month", today[:8] + "01", today},
	}
}
