// Package goals keeps weekly goals per exercise and tells how far each one is.
//
// Both levels are optional: a person switches weekly goals on, and then sets a
// target for the exercises they choose. A week runs from Monday to Sunday.
package goals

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

// The most that can be asked for in a week, in the stored unit.
var maxTarget = map[string]int64{
	"reps": 1_000_000, "seconds": 7 * 24 * 3600, "metres": 10_000_000, "kilometres": 10_000_000, "weight": 10_000_000_000,
}

// Goal is one exercise's goal in one week. Target and Done are repetitions (or what
// CountName says), seconds, metres (also for kilometres), or grams lifted.
type Goal struct {
	ExerciseID int64  `json:"exercise_id"`
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Unit       string `json:"unit"`
	CountName  string `json:"count_name"`
	Target     int64  `json:"target"`
	Done       int64  `json:"done"`
}

// Monday returns the first day of the week that date is in.
func Monday(date string) string {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, -(int(t.Weekday())+6)%7).Format(time.DateOnly)
}

// Week returns a person's goals in their own order of exercises, with what was done
// from Monday up to and including date. It is empty when the person has weekly goals
// switched off. Goals of exercises that the person hides are left out.
func Week(ctx context.Context, db *sql.DB, person int64, date string) ([]Goal, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT x.id, x.slug, x.name, x.unit, x.count_name, g.target,
		       (SELECT ifnull(SUM(e.amount * ifnull(e.weight_g, 1)), 0) FROM exercise_entries e
		         WHERE e.person_id = g.person_id AND e.date BETWEEN ?2 AND ?3 AND e.exercise_id = x.id)
		  FROM weekly_goal_people w
		  JOIN weekly_goals g USING (person_id)
		  JOIN exercises x ON x.id = g.exercise_id
		  LEFT JOIN exercise_choices c ON c.exercise_id = x.id AND c.person_id = g.person_id
		 WHERE w.person_id = ?1 AND ifnull(c.shown, NOT x.hidden)
		 ORDER BY ifnull(c.position, x.position), x.id`, person, Monday(date), date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	goals := []Goal{}
	for rows.Next() {
		var g Goal
		if err := rows.Scan(&g.ExerciseID, &g.Slug, &g.Name, &g.Unit, &g.CountName, &g.Target, &g.Done); err != nil {
			return nil, err
		}
		goals = append(goals, g)
	}
	return goals, rows.Err()
}

type api struct {
	db  *sql.DB
	now func() time.Time
}

type answer struct {
	On bool `json:"on"`
	// The week up to Date, which is Sunday at the latest.
	From  string `json:"from"`
	Date  string `json:"date"`
	Goals []Goal `json:"goals"`
}

// Register adds the weekly goals:
//
//	GET /api/people/{person}/weekly-goals?date=2027-03-02   without a date: today
//	PUT /api/people/{person}/weekly-goals                   {"on": true}
//	PUT /api/people/{person}/weekly-goals/{exercise}        {"target": 200}, null removes it
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time) {
	a := api{db, now}
	mux.HandleFunc("GET /api/people/{person}/weekly-goals", a.get)
	mux.HandleFunc("PUT /api/people/{person}/weekly-goals", a.turn)
	mux.HandleFunc("PUT /api/people/{person}/weekly-goals/{exercise}", a.set)
}

func (a api) get(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, a.db)
	if !ok {
		return
	}
	today := day.Of(a.now())
	date := r.URL.Query().Get("date")
	if date == "" {
		date = today
	}
	if !day.Valid(date) || date > today {
		web.Error(w, http.StatusBadRequest, "The date must look like 2027-03-02 and not be in the future.")
		return
	}
	a.answer(w, r, person, date)
}

func (a api) answer(w http.ResponseWriter, r *http.Request, person int64, date string) {
	res := answer{From: Monday(date), Date: date}
	err := a.db.QueryRowContext(r.Context(),
		`SELECT EXISTS (SELECT 1 FROM weekly_goal_people WHERE person_id = ?)`, person).Scan(&res.On)
	if err == nil {
		res.Goals, err = Week(r.Context(), a.db, person, date)
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSONIfChanged(w, r, res)
}

func (a api) turn(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, a.db)
	if !ok {
		return
	}
	var in struct {
		On *bool `json:"on"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if in.On == nil {
		web.Error(w, http.StatusBadRequest, "The request must hold on.")
		return
	}
	query := `DELETE FROM weekly_goal_people WHERE person_id = ?`
	if *in.On {
		query = `INSERT INTO weekly_goal_people VALUES (?) ON CONFLICT DO NOTHING`
	}
	if _, err := a.db.ExecContext(r.Context(), query, person); err != nil {
		web.ServerError(w, err)
		return
	}
	a.answer(w, r, person, day.Of(a.now()))
}

func (a api) set(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, a.db)
	if !ok {
		return
	}
	var in struct {
		Target *int64 `json:"target"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	exercise, _ := strconv.ParseInt(r.PathValue("exercise"), 10, 64)
	var unit string
	switch err := a.db.QueryRowContext(r.Context(), `SELECT unit FROM exercises WHERE id = ?`, exercise).Scan(&unit); {
	case err == sql.ErrNoRows:
		web.Error(w, http.StatusNotFound, "Exercise not found.")
		return
	case err != nil:
		web.ServerError(w, err)
		return
	}
	var err error
	if in.Target == nil {
		_, err = a.db.ExecContext(r.Context(), `DELETE FROM weekly_goals WHERE person_id = ? AND exercise_id = ?`, person, exercise)
	} else {
		if *in.Target < 1 || *in.Target > maxTarget[unit] {
			web.Error(w, http.StatusBadRequest, "This weekly goal is not possible. Enter a smaller number above 0.")
			return
		}
		_, err = a.db.ExecContext(r.Context(), `INSERT INTO weekly_goals VALUES (?, ?, ?)
			ON CONFLICT DO UPDATE SET target = excluded.target`, person, exercise, *in.Target)
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	a.answer(w, r, person, day.Of(a.now()))
}
