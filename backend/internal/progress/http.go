package progress

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

// historyDays is how far back graphs reach, even early in January.
const historyDays = 90

type dayJSON struct {
	Date       string   `json:"date"`
	Steps      *int64   `json:"steps"`
	DistanceKm *float64 `json:"distance_km"`
	SleepMin   *int64   `json:"sleep_min"`
	StepTarget int64    `json:"step_target"` // 0 without a goal in that year
	TargetMet  bool     `json:"target_met"`
	Exercised  bool     `json:"exercised"`
	Off        bool     `json:"off"` // a day off; why is only told by package daysoff
}

func toJSON(d Day) dayJSON {
	return dayJSON{d.Date, d.Steps, d.DistanceKm, d.SleepMin, d.StepTarget, d.StepTargetMet(), d.Exercised(), d.Off}
}

type exerciseJSON struct {
	ID      int64            `json:"id"`
	Slug    string           `json:"slug"`
	Name    string           `json:"name"`
	Unit    string           `json:"unit"`
	Counted string           `json:"count_name"`
	Days    map[string]int64 `json:"days"` // within the same dates as "days"
	BestDay *Best            `json:"best_day"`
	BestSet *Best            `json:"best_set"` // the heaviest one, in grams, if there are weights
}

type answer struct {
	Today     string         `json:"today"`
	First     string         `json:"first"` // earliest record, or ""
	Days      []dayJSON      `json:"days"`  // oldest first, up to today
	Exercises []exerciseJSON `json:"exercises"`
	Streaks   struct {
		Active   Streak  `json:"active"`
		Exercise Streak  `json:"exercise"`
		Steps    *Streak `json:"steps"` // nil without a goal
	} `json:"streaks"`
	Records struct {
		Steps    *Best `json:"steps"`
		Distance *Best `json:"distance"`
	} `json:"records"`
	Goal     *GoalStatus `json:"goal"`
	// LastSync is when the phone last sent its steps. It can send its sleep without them.
	LastSync *string `json:"last_sync"`
}

// Register adds the progress routes:
//
//	GET /api/people/{person}/progress
//	GET /api/people/{person}/progress/{date}   one day, also from before the graphs begin
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time) {
	mux.HandleFunc("GET /api/people/{person}/progress/{date}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := people.FromPath(w, r, db)
		if !ok {
			return
		}
		date := r.PathValue("date")
		if !day.Valid(date) || date > day.Of(now()) {
			web.Error(w, http.StatusBadRequest, "The date must look like 2027-03-02 and not be in the future.")
			return
		}
		days, err := Load(r.Context(), db, id, date, date)
		if err != nil {
			web.ServerError(w, err)
			return
		}
		web.JSON(w, http.StatusOK, toJSON(days[0]))
	})
	mux.HandleFunc("GET /api/people/{person}/progress", func(w http.ResponseWriter, r *http.Request) {
		id, ok := people.FromPath(w, r, db)
		if !ok {
			return
		}
		a, err := build(r.Context(), db, id, day.Of(now()))
		if err != nil {
			web.ServerError(w, err)
			return
		}
		web.JSONIfChanged(w, r, a)
	})
}

func build(ctx context.Context, db *sql.DB, person int64, today string) (*answer, error) {
	a := &answer{Today: today, Exercises: []exerciseJSON{}}
	var err error
	if a.First, err = FirstDate(ctx, db, person); err != nil {
		return nil, err
	}
	shownFrom := min(today[:4]+"-01-01", day.Add(today, 1-historyDays))
	from := shownFrom
	if a.First != "" {
		from = min(from, a.First)
	}
	all, err := Load(ctx, db, person, from, today)
	if err != nil {
		return nil, err
	}

	a.Streaks.Active = FindStreak(all, today, Day.Active)
	a.Streaks.Exercise = FindStreak(all, today, Day.Exercised)
	a.Records.Steps = FindBest(all, StepsOf)
	a.Records.Distance = FindBest(all, DistanceOf)

	goals, err := Goals(ctx, db, person)
	if err != nil {
		return nil, err
	}
	year, err := strconv.Atoi(today[:4])
	if err != nil {
		return nil, err
	}
	year = max(year, firstGoalYear)
	if target := goals[year]; target > 0 {
		var done int64
		var reached *string
		for _, d := range all {
			if d.Date >= strconv.Itoa(year)+"-01-01" && d.Date < today && d.Steps != nil {
				done += *d.Steps
				if done >= target && reached == nil {
					reached = &d.Date
				}
			}
		}
		goal := Goal(year, target, done, today)
		goal.Reached = reached
		a.Goal = &goal
		steps := FindStreak(all, today, Day.StepTargetMet)
		a.Streaks.Steps = &steps
	}

	shown := all
	for len(shown) > 0 && shown[0].Date < shownFrom {
		shown = shown[1:]
	}
	a.Days = make([]dayJSON, len(shown))
	for i, d := range shown {
		a.Days[i] = toJSON(d)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT MAX(synced_at) FROM sensor_readings WHERE person_id = ? AND metric = 'steps'`, person).Scan(&a.LastSync); err != nil {
		return nil, err
	}
	a.Exercises, err = exercises(ctx, db, person, all, shown)
	return a, err
}

func exercises(ctx context.Context, db *sql.DB, person int64, all, shown []Day) ([]exerciseJSON, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT x.id, x.slug, x.name, x.unit, x.count_name, b.date, ifnull(b.weight_g, b.amount)
		  FROM exercises x
		  LEFT JOIN exercise_choices c ON c.exercise_id = x.id AND c.person_id = ?1
		  LEFT JOIN exercise_entries b ON b.id = CASE x.unit WHEN 'weight' THEN (
		       SELECT e.id FROM exercise_entries e
		        WHERE e.person_id = ?1 AND e.exercise_id = x.id
		        ORDER BY e.weight_g DESC, e.date LIMIT 1)
		       ELSE (
		       SELECT e.id FROM exercise_entries e
		        WHERE e.person_id = ?1 AND e.exercise_id = x.id AND e.set_number IS NOT NULL
		        ORDER BY e.amount DESC, e.date LIMIT 1) END
		 WHERE ifnull(c.shown, NOT x.hidden) OR EXISTS (SELECT 1 FROM exercise_entries e WHERE e.person_id = ?1 AND e.exercise_id = x.id)
		 ORDER BY ifnull(c.position, x.position), x.id`, person)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []exerciseJSON{}
	for rows.Next() {
		x := exerciseJSON{Days: map[string]int64{}}
		var date sql.NullString
		var amount sql.NullFloat64
		if err := rows.Scan(&x.ID, &x.Slug, &x.Name, &x.Unit, &x.Counted, &date, &amount); err != nil {
			return nil, err
		}
		if date.Valid {
			x.BestSet = &Best{date.String, amount.Float64}
		}
		x.BestDay = FindBest(all, AmountOf(x.ID))
		for _, d := range shown {
			if n := d.Amounts[x.ID]; n > 0 {
				x.Days[d.Date] = n
			}
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
