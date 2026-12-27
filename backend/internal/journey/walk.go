// Package journey moves people along real routes by the distance they walk or cycle.
package journey

import (
	"context"
	"database/sql"
	"math"
	"slices"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
)

const (
	// assumedStep is used until a person has days with both steps and distance.
	assumedStep = 700 // millimetres
	// measureDays is how many such days it takes to measure someone's step.
	measureDays = 7
	// stepDays is how far back it looks for them.
	stepDays = 90
	// usualDays is how far back the usual pace looks.
	usualDays = 28
)

// Step is the length of a person's step, needed for days without a distance.
type Step struct {
	MM     float64 `json:"mm"`
	Source string  `json:"source"` // typed, measured or assumed
	// Used says whether any recent day depends on it.
	Used bool `json:"used"`
}

// steps are the lengths of a person's step over time, the oldest first. Each one
// holds from a day until the next. A new length therefore never changes old days,
// which would move markers and could even undo an arrival.
type steps struct {
	source string
	list   []stepFrom
}

type stepFrom struct {
	date string
	mm   float64
}

// on is the length on a day. Days before the first one use that as well.
func (s steps) on(date string) float64 {
	i, _ := slices.BinarySearchFunc(s.list, date, func(e stepFrom, date string) int {
		if e.date <= date {
			return -1
		}
		return 1
	})
	return s.list[max(i-1, 0)].mm
}

// stepsOf works out the length after every finished day that has both steps and
// distance, from such days in the 90 days up to it.
func stepsOf(ctx context.Context, db *sql.DB, person int64, today string) (steps, error) {
	var typed sql.NullInt64
	err := db.QueryRowContext(ctx, `SELECT (SELECT step_mm FROM journey_settings WHERE person_id = ?)`, person).Scan(&typed)
	if err != nil {
		return steps{}, err
	}
	if typed.Valid {
		return steps{"typed", []stepFrom{{"", float64(typed.Int64)}}}, nil
	}
	// Odd days, such as a drive that counted as distance, stay out of the average.
	rows, err := db.QueryContext(ctx, `SELECT date, steps, distance_km FROM daily_totals
		WHERE person_id = ? AND date < ? AND steps >= 1000 AND distance_km * 1000 / steps BETWEEN 0.4 AND 1.2
		ORDER BY date`, person, today)
	if err != nil {
		return steps{}, err
	}
	defer rows.Close()
	type both struct {
		date      string
		steps, km float64
	}
	var recent []both
	s := steps{source: "measured"}
	for rows.Next() {
		var d both
		if err := rows.Scan(&d.date, &d.steps, &d.km); err != nil {
			return steps{}, err
		}
		oldest := day.Add(d.date, -stepDays)
		recent = slices.DeleteFunc(append(recent, d), func(old both) bool { return old.date <= oldest })
		if len(recent) < measureDays {
			continue
		}
		var count, km float64
		for _, r := range recent {
			count, km = count+r.steps, km+r.km
		}
		s.list = append(s.list, stepFrom{day.Add(d.date, 1), math.Round(km * 1e6 / count)})
	}
	if s.list == nil {
		s = steps{"assumed", []stepFrom{{"", assumedStep}}}
	}
	return s, rows.Err()
}

// stepUsed reports whether any recent day of a person has steps but no distance.
func stepUsed(ctx context.Context, db *sql.DB, person int64, today string) (used bool, err error) {
	err = db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM daily_totals
		WHERE person_id = ? AND date > ? AND date <= ? AND distance_km IS NULL AND steps > 0)`,
		person, day.Add(today, -stepDays), today).Scan(&used)
	return used, err
}

// walked returns the metres of each day from one date to another. Days without
// any are left out.
//
// The distance sensor already includes runs, and so do steps. A typed run
// therefore never adds to a day. It only replaces a day that is shorter than the
// run, which happens when the phone stayed at home.
func walked(ctx context.Context, db *sql.DB, person int64, step steps, from, to string) (map[string]float64, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT date, MAX(distance_km), ifnull(MAX(steps), 0), SUM(run) FROM (
			SELECT date, distance_km, steps, 0 AS run
			  FROM daily_totals WHERE person_id = ?1 AND date BETWEEN ?2 AND ?3
			UNION ALL
			SELECT date, NULL, NULL, distance_m FROM runs WHERE person_id = ?1 AND date BETWEEN ?2 AND ?3
		) GROUP BY date`, person, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	days := map[string]float64{}
	for rows.Next() {
		var date string
		var km sql.NullFloat64
		var count, run float64
		if err := rows.Scan(&date, &km, &count, &run); err != nil {
			return nil, err
		}
		metres := km.Float64 * 1000
		if !km.Valid {
			metres = count * step.on(date) / 1000
		}
		if metres = max(metres, run); metres > 0 {
			days[date] = metres
		}
	}
	return days, rows.Err()
}

// ridden returns the metres that someone logged for rides on each day from one date to
// another. Neither steps nor the distance sensor say anything about them.
func ridden(ctx context.Context, db *sql.DB, person int64, from, to string) (map[string]float64, error) {
	rows, err := db.QueryContext(ctx, `SELECT date, SUM(amount) FROM exercise_entries
		WHERE person_id = ? AND date BETWEEN ? AND ? AND exercise_id IN (`+rides+`) GROUP BY date`, person, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	days := map[string]float64{}
	for rows.Next() {
		var date string
		var metres float64
		if err := rows.Scan(&date, &metres); err != nil {
			return nil, err
		}
		days[date] = metres
	}
	return days, rows.Err()
}

// rides are the exercises that count for journeys by bike.
const rides = `SELECT id FROM exercises WHERE ride AND unit IN ('metres', 'kilometres')`

// firstRide is the first day on which someone logged a ride, or empty.
func firstRide(ctx context.Context, db *sql.DB, person int64) (string, error) {
	var first string
	err := db.QueryRowContext(ctx, `SELECT ifnull((SELECT date FROM exercise_entries
		WHERE person_id = ? AND exercise_id IN (`+rides+`) ORDER BY date LIMIT 1), '')`, person).Scan(&first)
	return first, err
}

// span is a time in which someone takes part. An empty To has no end.
type span struct {
	Person   int64
	From, To string
}

type course struct {
	Total    float64
	Today    float64
	ByPerson map[int64]float64
	OfToday  map[int64]float64
	Finished string   // the day the end was reached, or empty
	Reached  []string // the day of each stop that has been passed
	Halfway  string   // the day half of the way was done, or empty
	Walk     walk     // everyone together
	WalkOf   map[int64]walk
}

// walk is what a journey was like, day by day.
type walk struct {
	Days    int     // days with any distance
	Best    float64 // metres of the longest day
	BestDay string
	Most    int // days on which a person walked more than anyone else
}

func (w *walk) add(date string, metres float64) {
	w.Days++
	if metres > w.Best {
		w.Best, w.BestDay = metres, date
	}
}

// follow adds up everyone's days in order, until the end of the route.
func follow(route Route, today string, spans []span, days map[int64]map[string]float64) course {
	c := course{ByPerson: map[int64]float64{}, OfToday: map[int64]float64{}, WalkOf: map[int64]walk{}}
	byDate := map[string]map[int64]float64{}
	for _, s := range spans {
		for date, metres := range days[s.Person] {
			if date < s.From || date > today || s.To != "" && date > s.To {
				continue
			}
			if byDate[date] == nil {
				byDate[date] = map[int64]float64{}
			}
			byDate[date][s.Person] = metres
		}
	}
	dates := make([]string, 0, len(byDate))
	for date := range byDate {
		dates = append(dates, date)
	}
	slices.Sort(dates)
	for _, date := range dates {
		sum := 0.0
		for _, metres := range byDate[date] {
			sum += metres
		}
		// Nobody walks past the end: the last day is shared out up to it.
		share := math.Min(1, (route.Length-c.Total)/sum)
		most := 0.0
		for _, metres := range byDate[date] {
			most = max(most, metres)
		}
		first := 0
		for _, metres := range byDate[date] {
			if metres == most {
				first++
			}
		}
		c.Walk.add(date, sum*share)
		for person, metres := range byDate[date] {
			w := c.WalkOf[person]
			w.add(date, metres*share)
			if metres == most && first == 1 {
				w.Most++
			}
			c.WalkOf[person] = w
			c.ByPerson[person] += metres * share
			if date == today {
				c.OfToday[person] = metres * share
			}
		}
		c.Total += sum * share
		if date == today {
			c.Today = sum * share
		}
		if share < 1 || c.Total >= route.Length-0.5 {
			c.Total, c.Finished = route.Length, date
		}
		if c.Halfway == "" && c.Total >= route.Length/2 {
			c.Halfway = date
		}
		// The start is not something to reach.
		for len(c.Reached)+1 < len(route.Stops) && route.Stops[len(c.Reached)+1].At <= c.Total {
			c.Reached = append(c.Reached, date)
		}
		if c.Finished != "" {
			break
		}
	}
	return c
}

// firstWalk is the first day on which someone walked, or empty.
func firstWalk(ctx context.Context, db *sql.DB, person int64) (string, error) {
	var first string
	err := db.QueryRowContext(ctx, `SELECT ifnull(MIN(date), '') FROM (
		SELECT * FROM (SELECT date FROM daily_totals WHERE person_id = ?1 AND ifnull(distance_km, steps) > 0 ORDER BY date LIMIT 1)
		UNION ALL
		SELECT * FROM (SELECT date FROM runs WHERE person_id = ?1 ORDER BY date LIMIT 1))`, person).Scan(&first)
	return first, err
}

// usual is a person's average distance per day in the last 28 finished days, or
// since the first day they walked if that is later.
func usual(days map[string]float64, first, today string) float64 {
	from, sum := max(first, day.Add(today, -usualDays)), 0.0
	for date, metres := range days {
		if date >= from && date < today {
			sum += metres
		}
	}
	if sum == 0 {
		return 0
	}
	return sum / float64(daysBetween(from, today))
}

func daysBetween(from, to string) int {
	a, _ := time.Parse(time.DateOnly, from)
	b, _ := time.Parse(time.DateOnly, to)
	return int(math.Round(b.Sub(a).Hours() / 24))
}
