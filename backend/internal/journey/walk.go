// Package journey moves people along real routes by the distance they walk.
package journey

import (
	"context"
	"database/sql"
	"math"
	"slices"
	"time"
)

const (
	// assumedStep is used until a person has days with both steps and distance.
	assumedStep = 700 // millimetres
	// measureDays is how many such days it takes to measure someone's step.
	measureDays = 7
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

func stepOf(ctx context.Context, db *sql.DB, person int64, today string) (Step, error) {
	var typed sql.NullInt64
	err := db.QueryRowContext(ctx, `SELECT (SELECT step_mm FROM journey_settings WHERE person_id = ?)`, person).Scan(&typed)
	if err != nil {
		return Step{}, err
	}
	var both, only int
	var steps, km float64
	// Odd days, such as a drive that counted as distance, stay out of the average.
	err = db.QueryRowContext(ctx, `SELECT COUNT(*) FILTER (WHERE ok), ifnull(SUM(steps) FILTER (WHERE ok), 0),
		ifnull(SUM(distance_km) FILTER (WHERE ok), 0), COUNT(*) FILTER (WHERE distance_km IS NULL AND steps > 0)
		FROM (SELECT steps, distance_km, steps >= 1000 AND distance_km * 1000 / steps BETWEEN 0.4 AND 1.2 AS ok
		        FROM daily_totals WHERE person_id = ? AND date > ? AND date <= ?)`,
		person, addDays(today, -90), today).Scan(&both, &steps, &km, &only)
	switch {
	case err != nil:
		return Step{}, err
	case typed.Valid:
		return Step{float64(typed.Int64), "typed", only > 0}, nil
	case both >= measureDays:
		return Step{math.Round(km * 1e6 / steps), "measured", only > 0}, nil
	}
	return Step{assumedStep, "assumed", only > 0}, nil
}

// walked returns the metres of each day from one date to another. Days without
// any are left out.
//
// The distance sensor already includes runs, and so do steps. A typed run
// therefore never adds to a day. It only replaces a day that is shorter than the
// run, which happens when the phone stayed at home.
func walked(ctx context.Context, db *sql.DB, person int64, step Step, from, to string) (map[string]float64, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT date, MAX(SUM(walked), SUM(run)) FROM (
			SELECT date, ifnull(distance_km * 1000, ifnull(steps, 0) * ?1) AS walked, 0 AS run
			  FROM daily_totals WHERE person_id = ?2 AND date BETWEEN ?3 AND ?4
			UNION ALL
			SELECT date, 0, distance_m FROM runs WHERE person_id = ?2 AND date BETWEEN ?3 AND ?4
		) GROUP BY date`, step.MM/1000, person, from, to)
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
		if metres > 0 {
			days[date] = metres
		}
	}
	return days, rows.Err()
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
}

// follow adds up everyone's days in order, until the end of the route.
func follow(route Route, today string, spans []span, days map[int64]map[string]float64) course {
	c := course{ByPerson: map[int64]float64{}, OfToday: map[int64]float64{}}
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
		for person, metres := range byDate[date] {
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
	from, sum := max(first, addDays(today, -usualDays)), 0.0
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

func addDays(date string, n int) string {
	t, _ := time.Parse(time.DateOnly, date)
	return t.AddDate(0, 0, n).Format(time.DateOnly)
}

func daysBetween(from, to string) int {
	a, _ := time.Parse(time.DateOnly, from)
	b, _ := time.Parse(time.DateOnly, to)
	return int(math.Round(b.Sub(a).Hours() / 24))
}
