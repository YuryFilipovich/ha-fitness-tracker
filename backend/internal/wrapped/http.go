package wrapped

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/running"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

// firstYear is the first year the app has records for.
const firstYear = 2027

// opens is the day of each year on which its Wrapped becomes available. From then
// on it stays available.
const opens = "12-15"

type handler struct {
	db  *sql.DB
	now func() time.Time
}

type response struct {
	// Years can be chosen, newest first.
	Years []int `json:"years"`
	// Summary is null until the first year has opened.
	Summary *Summary `json:"summary"`
}

// Register adds the year summary.
//
//	GET /api/people/{person_id}/wrapped?year=2027
//
// A year can be asked for from 15 December on. Without a year it answers for the
// latest one that is available.
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time) {
	h := handler{db, now}
	mux.HandleFunc("GET /api/people/{person_id}/wrapped", h.get)
}

func (h handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("person_id"), 10, 64)
	if err == nil {
		err = h.db.QueryRowContext(r.Context(), `SELECT id FROM people WHERE id = ?`, id).Scan(&id)
	}
	var notNumber *strconv.NumError
	if errors.Is(err, sql.ErrNoRows) || errors.As(err, &notNumber) {
		web.Error(w, http.StatusNotFound, "This person does not exist.")
		return
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}

	now := h.now().In(day.Location)
	answer := response{Years: []int{}}
	latest := now.Year()
	if day.Of(now) < fmt.Sprintf("%d-%s", latest, opens) {
		latest--
	}
	for y := latest; y >= firstYear; y-- {
		answer.Years = append(answer.Years, y)
	}
	if len(answer.Years) == 0 {
		web.JSON(w, http.StatusOK, answer)
		return
	}
	year := latest
	if q := r.URL.Query().Get("year"); q != "" {
		if year, err = strconv.Atoi(q); err != nil || !slices.Contains(answer.Years, year) {
			web.Error(w, http.StatusBadRequest, "There is no Wrapped for this year.")
			return
		}
	}
	summary, err := h.load(r.Context(), id, year, day.Of(now))
	if err != nil {
		web.ServerError(w, err)
		return
	}
	answer.Summary = summary
	web.JSON(w, http.StatusOK, answer)
}

func (h handler) load(ctx context.Context, person int64, year int, today string) (*Summary, error) {
	from, to, ok := period(year, today)
	if !ok {
		return nil, nil
	}
	goals, err := progress.Goals(ctx, h.db, person)
	if err != nil {
		return nil, err
	}
	var goal *int64
	if target, ok := goals[year]; ok {
		goal = &target
	}
	days, err := progress.Load(ctx, h.db, person, from, to)
	if err != nil {
		return nil, err
	}

	// progress adds up the sets of a day. The best single set needs them one by one.
	rows, err := h.db.QueryContext(ctx, `
		SELECT x.slug, x.name, x.unit, x.count_name, e.date, e.set_number IS NOT NULL, e.amount, ifnull(e.weight_g, 0)
		  FROM exercise_entries e JOIN exercises x ON x.id = e.exercise_id
		 WHERE e.person_id = ? AND e.date BETWEEN ? AND ?
		 ORDER BY e.date, x.position, e.set_number`, person, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.slug, &e.name, &e.unit, &e.counted, &e.date, &e.set, &e.amount, &e.grams); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Without running there are no cards for it. The days still count as trained.
	var runs []running.Run
	var races []running.Race
	shown, err := people.Runs(ctx, h.db, person)
	if err == nil && shown {
		if runs, err = running.Runs(ctx, h.db, person); err == nil {
			races, err = running.Races(ctx, h.db, person)
		}
	}
	if err != nil {
		return nil, err
	}
	summary := summarize(year, today, goal, days, entries, runs, races)
	return &summary, nil
}
