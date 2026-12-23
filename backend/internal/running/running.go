// Package running stores runs and the races people train for.
package running

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

const (
	maxMetres  = 300_000
	maxSeconds = 48 * 60 * 60
	// Anything outside these paces, in seconds per km, is a typing mistake.
	fastest = 2 * 60
	slowest = 30 * 60
)

// Run is one run. Pulse is the average, or nil if it is not known.
type Run struct {
	ID        int64  `json:"id"`
	Date      string `json:"date"`
	DistanceM int64  `json:"distance_m"`
	Seconds   int64  `json:"seconds"`
	Pulse     *int64 `json:"pulse"`
	Note      string `json:"note"`
}

// Race is a run to train for.
type Race struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Date      string `json:"date"`
	DistanceM int64  `json:"distance_m"`
}

type handler struct {
	db  *sql.DB
	now func() time.Time
}

// Register adds the running routes.
//
//	GET    /api/people/{person}/running      all runs, newest first, and all races
//	POST   /api/people/{person}/runs         likewise for races
//	PUT    /api/people/{person}/runs/{id}
//	DELETE /api/people/{person}/runs/{id}
//
// A new run or race carries a key made by the form. Sending the same key again,
// after an answer was lost, does not add a second one.
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time) {
	h := handler{db, now}
	mux.HandleFunc("GET /api/people/{person}/running", h.get)
	mux.HandleFunc("POST /api/people/{person}/runs", h.saveRun)
	mux.HandleFunc("PUT /api/people/{person}/runs/{id}", h.saveRun)
	mux.HandleFunc("DELETE /api/people/{person}/runs/{id}", h.remove(`DELETE FROM runs WHERE id = ? AND person_id = ?`))
	mux.HandleFunc("POST /api/people/{person}/races", h.saveRace)
	mux.HandleFunc("PUT /api/people/{person}/races/{id}", h.saveRace)
	mux.HandleFunc("DELETE /api/people/{person}/races/{id}", h.remove(`DELETE FROM races WHERE id = ? AND person_id = ?`))
}

func (h handler) get(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.db)
	if !ok {
		return
	}
	runs, err := Runs(r.Context(), h.db, person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	races, err := Races(r.Context(), h.db, person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]any{"today": day.Of(h.now()), "runs": runs, "races": races})
}

// Runs returns every run of a person, newest first.
func Runs(ctx context.Context, db *sql.DB, person int64) ([]Run, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, date, distance_m, seconds, pulse, note
		FROM runs WHERE person_id = ? ORDER BY date DESC, id DESC`, person)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	runs := []Run{}
	for rows.Next() {
		var x Run
		if err := rows.Scan(&x.ID, &x.Date, &x.DistanceM, &x.Seconds, &x.Pulse, &x.Note); err != nil {
			return nil, err
		}
		runs = append(runs, x)
	}
	return runs, rows.Err()
}

// Races returns every race of a person in order of date.
func Races(ctx context.Context, db *sql.DB, person int64) ([]Race, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, name, date, distance_m
		FROM races WHERE person_id = ? ORDER BY date, id`, person)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	races := []Race{}
	for rows.Next() {
		var x Race
		if err := rows.Scan(&x.ID, &x.Name, &x.Date, &x.DistanceM); err != nil {
			return nil, err
		}
		races = append(races, x)
	}
	return races, rows.Err()
}

func (h handler) saveRun(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.db)
	if !ok {
		return
	}
	var in struct {
		Key       string `json:"key"`
		Date      string `json:"date"`
		DistanceM int64  `json:"distance_m"`
		Seconds   int64  `json:"seconds"`
		Pulse     *int64 `json:"pulse"`
		Note      string `json:"note"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	pace := float64(in.Seconds) / (float64(in.DistanceM) / 1000)
	problem := ""
	switch {
	case !day.Valid(in.Date):
		problem = "Choose the day of the run."
	case in.Date > day.Of(h.now()):
		problem = "The date is in the future."
	case in.DistanceM < 100 || in.DistanceM > maxMetres:
		problem = "Enter a distance between 0.1 and 300 km (0.07 and 186 mi)."
	case in.Seconds < 1 || in.Seconds > maxSeconds:
		problem = "Enter a time of up to 48 hours."
	case pace < fastest || pace > slowest:
		problem = "This distance and time do not fit together. Check the hours, minutes and seconds."
	case in.Pulse != nil && (*in.Pulse < 30 || *in.Pulse > 250):
		problem = "Enter an average pulse between 30 and 250, or leave it empty."
	case len([]rune(in.Note)) > 500:
		problem = "The note can have up to 500 characters."
	}
	if problem != "" {
		web.Error(w, http.StatusBadRequest, problem)
		return
	}
	h.save(w, r, in.Key,
		`INSERT INTO runs (person_id, date, distance_m, seconds, pulse, note, client_key, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (client_key) DO NOTHING`,
		[]any{person, in.Date, in.DistanceM, in.Seconds, in.Pulse, in.Note, in.Key, h.now().UTC().Format(time.RFC3339)},
		`UPDATE runs SET date = ?, distance_m = ?, seconds = ?, pulse = ?, note = ? WHERE id = ? AND person_id = ?`,
		[]any{in.Date, in.DistanceM, in.Seconds, in.Pulse, in.Note, r.PathValue("id"), person})
}

func (h handler) saveRace(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.db)
	if !ok {
		return
	}
	var in struct {
		Key       string `json:"key"`
		Name      string `json:"name"`
		Date      string `json:"date"`
		DistanceM int64  `json:"distance_m"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	problem := ""
	switch {
	case in.Name == "" || len([]rune(in.Name)) > 80:
		problem = "Enter a name of up to 80 characters."
	case !day.Valid(in.Date):
		problem = "Choose the day of the race."
	case in.DistanceM < 100 || in.DistanceM > maxMetres:
		problem = "Enter a distance between 0.1 and 300 km (0.07 and 186 mi)."
	}
	if problem != "" {
		web.Error(w, http.StatusBadRequest, problem)
		return
	}
	h.save(w, r, in.Key,
		`INSERT INTO races (person_id, name, date, distance_m, client_key)
		 VALUES (?, ?, ?, ?, ?) ON CONFLICT (client_key) DO NOTHING`,
		[]any{person, in.Name, in.Date, in.DistanceM, in.Key},
		`UPDATE races SET name = ?, date = ?, distance_m = ? WHERE id = ? AND person_id = ?`,
		[]any{in.Name, in.Date, in.DistanceM, r.PathValue("id"), person})
}

// save adds a row, or changes one if the route names it.
func (h handler) save(w http.ResponseWriter, r *http.Request, key, insert string, insertArgs []any, update string, updateArgs []any) {
	if r.PathValue("id") != "" {
		h.change(w, r, update, updateArgs)
		return
	}
	if key == "" || len(key) > 64 {
		web.Error(w, http.StatusBadRequest, "The request must hold a key.")
		return
	}
	if _, err := h.db.ExecContext(r.Context(), insert, insertArgs...); err != nil {
		web.ServerError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h handler) remove(query string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		person, ok := people.FromPath(w, r, h.db)
		if ok {
			h.change(w, r, query, []any{r.PathValue("id"), person})
		}
	}
}

func (h handler) change(w http.ResponseWriter, r *http.Request, query string, args []any) {
	if _, err := strconv.ParseInt(r.PathValue("id"), 10, 64); err != nil {
		web.Error(w, http.StatusNotFound, "This entry no longer exists.")
		return
	}
	var n int64
	res, err := h.db.ExecContext(r.Context(), query, args...)
	if err == nil {
		n, err = res.RowsAffected()
	}
	switch {
	case err != nil:
		web.ServerError(w, err)
	case n == 0:
		web.Error(w, http.StatusNotFound, "This entry no longer exists.")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
