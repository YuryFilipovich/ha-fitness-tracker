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

	"github.com/yuryfilipovich/fitness-tracker/backend/internal/day"
	"github.com/yuryfilipovich/fitness-tracker/backend/internal/web"
)

// firstYear is the first year the app has records for.
const firstYear = 2027

type handler struct {
	db  *sql.DB
	now func() time.Time
}

type response struct {
	// Years can be chosen, newest first.
	Years []int `json:"years"`
	// Summary is null before 1 January of the first year.
	Summary *Summary `json:"summary"`
}

// Register adds the year summary.
//
//	GET /api/people/{person_id}/wrapped?year=2027
//
// Without a year it answers for this year, or in January for the year that has
// just ended.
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
	for y := now.Year(); y >= firstYear; y-- {
		answer.Years = append(answer.Years, y)
	}
	if len(answer.Years) == 0 {
		web.JSON(w, http.StatusOK, answer)
		return
	}
	year := now.Year()
	if now.Month() == time.January && year > firstYear {
		year--
	}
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
	answer.Summary = &summary
	web.JSON(w, http.StatusOK, answer)
}

func (h handler) load(ctx context.Context, person int64, year int, today string) (Summary, error) {
	from, to := fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year)
	// One transaction, so that the cards agree with each other.
	tx, err := h.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Summary{}, err
	}
	defer tx.Rollback()

	var goal *int64
	err = tx.QueryRowContext(ctx, `SELECT target FROM step_goals WHERE person_id = ? AND year = ?`, person, year).Scan(&goal)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Summary{}, err
	}

	records := map[string]record{}
	rows, err := tx.QueryContext(ctx, `
		SELECT date, steps, distance_km, sleep_min FROM daily_totals
		 WHERE person_id = ? AND date BETWEEN ? AND ?`, person, from, to)
	if err != nil {
		return Summary{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var date string
		var r record
		if err := rows.Scan(&date, &r.steps, &r.km, &r.sleepMin); err != nil {
			return Summary{}, err
		}
		records[date] = r
	}
	if err := rows.Err(); err != nil {
		return Summary{}, err
	}

	var entries []entry
	logged, err := tx.QueryContext(ctx, `
		SELECT x.slug, x.name, x.unit, e.date, e.set_number IS NOT NULL, e.amount
		  FROM exercise_entries e JOIN exercises x ON x.id = e.exercise_id
		 WHERE e.person_id = ? AND e.date BETWEEN ? AND ?
		 ORDER BY e.date, x.position, e.set_number`, person, from, to)
	if err != nil {
		return Summary{}, err
	}
	defer logged.Close()
	for logged.Next() {
		var e entry
		if err := logged.Scan(&e.slug, &e.name, &e.unit, &e.date, &e.set, &e.amount); err != nil {
			return Summary{}, err
		}
		entries = append(entries, e)
	}
	if err := logged.Err(); err != nil {
		return Summary{}, err
	}
	summary, _ := summarize(year, today, goal, records, entries)
	return summary, nil
}
