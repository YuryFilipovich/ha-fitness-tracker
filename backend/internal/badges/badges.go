// Package badges turns the records of a person into milestones. Nothing is
// stored: a corrected day changes the badges at once.
package badges

import (
	"database/sql"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/running"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

// Badge is one family of milestones, such as 10, 50 and 100 km of running.
type Badge struct {
	ID    string  `json:"id"`
	Value float64 `json:"value"` // how far the person is now
	Steps []Step  `json:"steps"` // lowest first
}

// Step is one milestone. Date is the day it was reached, or nil.
type Step struct {
	At   float64 `json:"at"`
	Date *string `json:"date"`
}

type family struct {
	id string
	at []float64
}

// familiesIn returns the milestones for someone who reads distances in km or in miles, so
// that both see round numbers. Nothing is stored, so switching loses no badge.
func familiesIn(miles bool) []family {
	if !miles {
		return families
	}
	list := slices.Clone(families)
	for i, f := range list {
		if at := inMiles[f.id]; at != nil {
			list[i].at = make([]float64, len(at))
			for j, m := range at {
				list[i].at[j] = m * 1609.344
			}
		}
	}
	return list
}

var inMiles = map[string][]float64{
	"run_total": {3, 15, 30, 60, 150, 300, 600},
	// Half and full marathon, as people in miles type them.
	"run_longest": {3, 6, 10, 13.1, 20, 26.2},
}

const halfMarathon, marathon = 21_097, 42_195

// The order is the one shown. Distances are in metres, times in seconds.
var families = []family{
	{"steps_total", []float64{100_000, 500_000, 1_000_000, 2_500_000, 5_000_000, 10_000_000, 20_000_000}},
	{"steps_day", []float64{10_000, 15_000, 20_000, 30_000, 40_000, 50_000}},
	{"streak", []float64{3, 7, 14, 30, 60, 100, 200, 365}},
	{"exercise_days", []float64{1, 10, 25, 50, 100, 200, 300}},
	{"reps_total", []float64{500, 1_000, 5_000, 10_000, 25_000, 50_000, 100_000}},
	{"hold_total", []float64{600, 3_600, 3 * 3_600, 10 * 3_600, 24 * 3_600}},
	{"run_total", []float64{5_000, 25_000, 50_000, 100_000, 250_000, 500_000, 1_000_000}},
	{"run_longest", []float64{5_000, 10_000, 15_000, halfMarathon, 30_000, marathon}},
}

// find goes through the days once, oldest first. counts names the badge that an
// exercise adds to; distances and own counts, such as laps, add to none. lifted is
// the number of repetitions with weights per date. longest is the longest single run of each date, in metres.
func find(days []progress.Day, today string, counts map[int64]string, lifted, longest map[string]int64, families []family) []Badge {
	value := map[string]float64{}
	reached := map[string][]*string{}
	for _, f := range families {
		reached[f.id] = make([]*string, len(f.at))
	}
	streak := 0.0
	for _, d := range days {
		steps := progress.StepsOf(d)
		value["steps_total"] += steps
		value["steps_day"] = max(value["steps_day"], steps)
		if d.Active() {
			streak++
		} else if progress.Gap(d, today) {
			streak = 0
		}
		value["streak"] = max(value["streak"], streak)
		if d.Exercised() {
			value["exercise_days"]++
		}
		for exercise, amount := range d.Amounts {
			if id := counts[exercise]; id != "" {
				value[id] += float64(amount)
			}
		}
		value["reps_total"] += float64(lifted[d.Date])
		value["run_total"] += float64(d.RunM)
		value["run_longest"] = max(value["run_longest"], float64(longest[d.Date]))
		for _, f := range families {
			for i, at := range f.at {
				if reached[f.id][i] == nil && value[f.id] >= math.Floor(at) { // records are whole metres, miles are not
					reached[f.id][i] = &d.Date
				}
			}
		}
	}
	out := make([]Badge, len(families))
	for i, f := range families {
		out[i] = Badge{ID: f.id, Value: value[f.id], Steps: make([]Step, len(f.at))}
		for j, at := range f.at {
			out[i].Steps[j] = Step{at, reached[f.id][j]}
		}
	}
	return out
}

// Register adds GET /api/people/{person}/badges, with ?distance=mi for milestones in miles.
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time) {
	mux.HandleFunc("GET /api/people/{person}/badges", func(w http.ResponseWriter, r *http.Request) {
		person, ok := people.FromPath(w, r, db)
		if !ok {
			return
		}
		list, err := load(r, db, person, day.Of(now()), familiesIn(r.URL.Query().Get("distance") == "mi"))
		if err != nil {
			web.ServerError(w, err)
			return
		}
		web.JSON(w, http.StatusOK, list)
	})
}

func load(r *http.Request, db *sql.DB, person int64, today string, families []family) ([]Badge, error) {
	ctx := r.Context()
	from, err := progress.FirstDate(ctx, db, person)
	if err != nil {
		return nil, err
	}
	if from == "" {
		from = today
	}
	days, err := progress.Load(ctx, db, person, from, today)
	if err != nil {
		return nil, err
	}
	runs, err := running.Runs(ctx, db, person)
	if err != nil {
		return nil, err
	}
	longest := map[string]int64{}
	for _, x := range runs {
		longest[x.Date] = max(longest[x.Date], x.DistanceM)
	}
	rows, err := db.QueryContext(ctx, `SELECT id, CASE unit WHEN 'seconds' THEN 'hold_total' ELSE 'reps_total' END
		FROM exercises WHERE unit = 'seconds' OR unit = 'reps' AND count_name = ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[int64]string{}
	for rows.Next() {
		var id int64
		var badge string
		if err := rows.Scan(&id, &badge); err != nil {
			return nil, err
		}
		counts[id] = badge
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sets, err := db.QueryContext(ctx, `SELECT date, SUM(amount) FROM exercise_entries
		WHERE person_id = ? AND weight_g IS NOT NULL GROUP BY date`, person)
	if err != nil {
		return nil, err
	}
	defer sets.Close()
	lifted := map[string]int64{}
	for sets.Next() {
		var date string
		var reps int64
		if err := sets.Scan(&date, &reps); err != nil {
			return nil, err
		}
		lifted[date] = reps
	}
	if err := sets.Err(); err != nil {
		return nil, err
	}
	list := find(days, today, counts, lifted, longest, families)
	if runs, err := people.Runs(ctx, db, person); err != nil || runs {
		return list, err
	}
	return slices.DeleteFunc(list, func(b Badge) bool { return strings.HasPrefix(b.ID, "run_") }), nil
}
