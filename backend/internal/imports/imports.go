// Package imports saves past steps, distance and sleep that the page read from a file.
//
// The file itself never comes here: exports can be larger than a gigabyte, Home
// Assistant passes on at most 16 MB, and the rest of such a file is nobody's business.
// The page adds up the days and sends only those.
//
// An imported value is saved as the automatic value of its day, so it can be corrected
// by hand like any other. What it replaced is kept for undoing.
package imports

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	measured "github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/metrics"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

// More days than there are since day.First.
const maxDays = 20_000

type metric struct {
	name, auto, manual string
	max                float64
	whole              bool
	of                 func(Day) *float64
}

var metrics = []metric{
	{"steps", "steps_auto", "steps_manual", measured.MaxSteps, true, func(d Day) *float64 { return d.Steps }},
	{"distance", "distance_km_auto", "distance_km_manual", measured.MaxKm, false, func(d Day) *float64 { return d.DistanceKm }},
	{"sleep", "sleep_min_auto", "sleep_min_manual", measured.MaxSleepMin, true, func(d Day) *float64 { return d.SleepMin }},
}

// Day is one date from the file. Nil means that the file has no value.
type Day struct {
	Date       string   `json:"date"`
	Steps      *float64 `json:"steps"`
	DistanceKm *float64 `json:"distance_km"`
	SleepMin   *float64 `json:"sleep_min"`
}

// Count tells what an import would do to one kind of value.
type Count struct {
	Empty     int `json:"empty"`     // days without a value, which are filled
	Same      int `json:"same"`      // nothing to do
	Different int `json:"different"` // another value from a sensor or an earlier import
	Corrected int `json:"corrected"` // another value that was typed by hand
}

type state struct{ auto, manual *float64 }

type key struct{ date, metric string }

type change struct {
	key
	value  float64
	before state
}

type api struct {
	db  *sql.DB
	now func() time.Time
}

// Register adds the import routes:
//
//	POST   /api/people/{person}/imports/check   {"days": [...]} counts what would change
//	POST   /api/people/{person}/imports         {"key", "source", "replace", "replace_corrected", "days"}
//	GET    /api/people/{person}/imports         lists them, newest first
//	DELETE /api/people/{person}/imports/{id}    puts back what was there before
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time) {
	a := api{db, now}
	mux.HandleFunc("POST /api/people/{person}/imports/check", a.check)
	mux.HandleFunc("POST /api/people/{person}/imports", a.create)
	mux.HandleFunc("GET /api/people/{person}/imports", a.list)
	mux.HandleFunc("DELETE /api/people/{person}/imports/{id}", a.undo)
}

// validate returns a message if a day cannot be saved.
func (a api) validate(days []Day) string {
	if len(days) == 0 || len(days) > maxDays {
		return "The file holds no days that can be imported."
	}
	today := day.Of(a.now())
	seen := map[string]bool{}
	for _, d := range days {
		if !day.Valid(d.Date) || seen[d.Date] {
			return "A date is wrong or appears twice: " + strconv.Quote(d.Date) + "."
		}
		if d.Date >= today {
			return "Only days before today can be imported."
		}
		seen[d.Date] = true
		for _, m := range metrics {
			if v := m.of(d); v != nil && (*v < 0 || *v > m.max || m.whole && *v != math.Trunc(*v)) {
				return "A value on " + d.Date + " is not possible."
			}
		}
	}
	return ""
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func current(ctx context.Context, q queryer, person int64) (map[key]state, error) {
	rows, err := q.QueryContext(ctx, `SELECT date, steps_auto, steps_manual, distance_km_auto, distance_km_manual,
		sleep_min_auto, sleep_min_manual FROM daily_metrics WHERE person_id = ?`, person)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	saved := map[key]state{}
	for rows.Next() {
		var date string
		var s [3]state
		if err := rows.Scan(&date, &s[0].auto, &s[0].manual, &s[1].auto, &s[1].manual, &s[2].auto, &s[2].manual); err != nil {
			return nil, err
		}
		for i, m := range metrics {
			saved[key{date, m.name}] = s[i]
		}
	}
	return saved, rows.Err()
}

// plan compares the days with what is saved. A value typed by hand counts before the
// automatic one, as everywhere.
func plan(days []Day, saved map[key]state, replace, replaceCorrected bool) (map[string]*Count, []change) {
	counts := map[string]*Count{}
	var changes []change
	for _, m := range metrics {
		n := &Count{}
		counts[m.name] = n
		for _, d := range days {
			v := m.of(d)
			if v == nil {
				continue
			}
			k := key{d.Date, m.name}
			before := saved[k]
			wanted := false
			switch {
			case before.manual != nil && same(*before.manual, *v), before.manual == nil && before.auto != nil && same(*before.auto, *v):
				n.Same++
			case before.manual != nil:
				n.Corrected++
				wanted = replaceCorrected
			case before.auto != nil:
				n.Different++
				wanted = replace
			default:
				n.Empty++
				wanted = true
			}
			if wanted {
				changes = append(changes, change{k, *v, before})
			}
		}
	}
	return counts, changes
}

// same ignores differences that the app does not show.
func same(a, b float64) bool { return math.Abs(a-b) < 0.005 }

func (a api) check(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, a.db)
	if !ok {
		return
	}
	var in struct {
		Days []Day `json:"days"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if msg := a.validate(in.Days); msg != "" {
		web.Error(w, http.StatusBadRequest, msg)
		return
	}
	saved, err := current(r.Context(), a.db, person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	counts, _ := plan(in.Days, saved, false, false)
	web.JSON(w, http.StatusOK, counts)
}

func (a api) create(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, a.db)
	if !ok {
		return
	}
	var in struct {
		Key              string `json:"key"`
		Source           string `json:"source"`
		Replace          bool   `json:"replace"`
		ReplaceCorrected bool   `json:"replace_corrected"`
		Days             []Day  `json:"days"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	in.Source = strings.TrimSpace(in.Source)
	if in.Key == "" || len(in.Key) > 64 || in.Source == "" || len([]rune(in.Source)) > 60 {
		web.Error(w, http.StatusBadRequest, "The request must hold key and source.")
		return
	}
	if msg := a.validate(in.Days); msg != "" {
		web.Error(w, http.StatusBadRequest, msg)
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	var done bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM imports WHERE client_key = ?)`, in.Key).Scan(&done); err != nil {
		web.ServerError(w, err)
		return
	}
	if done { // the answer to the first try was lost
		tx.Rollback()
		a.answer(w, r, person)
		return
	}
	saved, err := current(r.Context(), tx, person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	_, changes := plan(in.Days, saved, in.Replace, in.ReplaceCorrected)
	if len(changes) == 0 {
		web.Error(w, http.StatusConflict, "There is nothing to import: every day already has a value.")
		return
	}
	if err := apply(tx, person, in.Source, in.Key, a.now(), changes); err != nil {
		web.ServerError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		web.ServerError(w, err)
		return
	}
	a.answer(w, r, person)
}

func apply(tx *sql.Tx, person int64, source, clientKey string, now time.Time, changes []change) error {
	res, err := tx.Exec(`INSERT INTO imports (person_id, source, created_at, client_key) VALUES (?, ?, ?, ?)`,
		person, source, now.UTC().Format(time.RFC3339), clientKey)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	note, err := tx.Prepare(`INSERT INTO import_changes VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer note.Close()
	for _, m := range metrics {
		save, err := tx.Prepare(`INSERT INTO daily_metrics (person_id, date, ` + m.auto + `) VALUES (?, ?, ?)
			ON CONFLICT (person_id, date) DO UPDATE SET ` + m.auto + ` = excluded.` + m.auto + `, ` + m.manual + ` = NULL`)
		if err != nil {
			return err
		}
		defer save.Close()
		for _, c := range changes {
			if c.metric != m.name {
				continue
			}
			if _, err := save.Exec(person, c.date, number(c.value, m)); err != nil {
				return err
			}
			if _, err := note.Exec(id, c.date, c.metric, c.value, c.before.auto, c.before.manual); err != nil {
				return err
			}
		}
	}
	return nil
}

// number keeps whole values whole, because their columns are read as integers.
func number(v float64, m metric) any {
	if m.whole {
		return int64(v)
	}
	return v
}

func pointer(v *float64, m metric) any {
	if v == nil {
		return nil
	}
	return number(*v, m)
}

// Import is one entry of the list in Settings.
type Import struct {
	ID        int64  `json:"id"`
	Source    string `json:"source"`
	CreatedAt string `json:"created_at"`
	Days      int    `json:"days"`
	From      string `json:"from"`
	To        string `json:"to"`
}

func (a api) list(w http.ResponseWriter, r *http.Request) {
	if person, ok := people.FromPath(w, r, a.db); ok {
		a.answer(w, r, person)
	}
}

func (a api) answer(w http.ResponseWriter, r *http.Request, person int64) {
	rows, err := a.db.QueryContext(r.Context(), `
		SELECT i.id, i.source, i.created_at, COUNT(DISTINCT c.date), MIN(c.date), MAX(c.date)
		  FROM imports i JOIN import_changes c ON c.import_id = i.id
		 WHERE i.person_id = ? GROUP BY i.id ORDER BY i.id DESC`, person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer rows.Close()
	list := []Import{}
	for rows.Next() {
		var i Import
		if err := rows.Scan(&i.ID, &i.Source, &i.CreatedAt, &i.Days, &i.From, &i.To); err != nil {
			web.ServerError(w, err)
			return
		}
		list = append(list, i)
	}
	if err := rows.Err(); err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, list)
}

func (a api) undo(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, a.db)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	switch err := revert(r.Context(), tx, person, id); {
	case errors.Is(err, sql.ErrNoRows):
		web.Error(w, http.StatusNotFound, "This import was already undone.")
		return
	case err != nil:
		web.ServerError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		web.ServerError(w, err)
		return
	}
	a.answer(w, r, person)
}

// revert takes an import back. What changed since then stays: a newer sensor value, a
// correction by hand, or a later import, which from now on remembers the older value.
func revert(ctx context.Context, tx *sql.Tx, person, id int64) error {
	if err := tx.QueryRow(`SELECT id FROM imports WHERE id = ? AND person_id = ?`, id, person).Scan(&id); err != nil {
		return err
	}
	saved, err := current(ctx, tx, person)
	if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT c.date, c.metric, c.value, c.before_auto, c.before_manual,
		       (SELECT MIN(l.import_id) FROM imports i JOIN import_changes l ON l.import_id = i.id
		         WHERE i.person_id = ?1 AND i.id > ?2 AND l.date = c.date AND l.metric = c.metric)
		  FROM import_changes c WHERE c.import_id = ?2`, person, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	type step struct {
		change
		later *int64
	}
	var steps []step
	for rows.Next() {
		var s step
		if err := rows.Scan(&s.date, &s.metric, &s.value, &s.before.auto, &s.before.manual, &s.later); err != nil {
			return err
		}
		steps = append(steps, s)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, s := range steps {
		if s.later != nil {
			if _, err := tx.Exec(`UPDATE import_changes SET
				before_auto = CASE WHEN before_auto = ?1 THEN ?2 ELSE before_auto END,
				before_manual = ifnull(before_manual, ?3)
				WHERE import_id = ?4 AND date = ?5 AND metric = ?6`,
				s.value, s.before.auto, s.before.manual, *s.later, s.date, s.metric); err != nil {
				return err
			}
			continue
		}
		m := metrics[slices.IndexFunc(metrics, func(m metric) bool { return m.name == s.metric })]
		now := saved[s.key]
		if now.auto != nil && *now.auto == s.value {
			now.auto = s.before.auto
		}
		if now.manual == nil {
			now.manual = s.before.manual
		}
		if _, err := tx.Exec(`UPDATE daily_metrics SET `+m.auto+` = ?, `+m.manual+` = ? WHERE person_id = ? AND date = ?`,
			pointer(now.auto, m), pointer(now.manual, m), person, s.date); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM imports WHERE id = ?`, id); err != nil {
		return err
	}
	// Days that only the import had.
	_, err = tx.Exec(`DELETE FROM daily_metrics WHERE person_id = ? AND last_sync IS NULL
		AND steps_auto IS NULL AND steps_manual IS NULL AND distance_km_auto IS NULL AND distance_km_manual IS NULL
		AND sleep_min_auto IS NULL AND sleep_min_manual IS NULL`, person)
	return err
}
