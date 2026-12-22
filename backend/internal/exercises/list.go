package exercises

import (
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

const maxExercises = 60

// ListItem is an exercise as shown in Settings. The list is shared by everyone.
type ListItem struct {
	Exercise
	Hidden bool `json:"hidden"`
	// Used exercises keep their unit, because it gives the saved amounts their meaning.
	Used bool `json:"used"`
}

func (h handler) list(w http.ResponseWriter, r *http.Request) {
	rows, err := h.store.db.QueryContext(r.Context(), `
		SELECT x.id, x.slug, x.name, x.unit, x.hint, x.hidden,
		       EXISTS (SELECT 1 FROM exercise_entries e WHERE e.exercise_id = x.id)
		  FROM exercises x ORDER BY x.position, x.id`)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer rows.Close()
	items := []ListItem{}
	for rows.Next() {
		var x ListItem
		if err := rows.Scan(&x.ID, &x.Slug, &x.Name, &x.Unit, &x.Hint, &x.Hidden, &x.Used); err != nil {
			web.ServerError(w, err)
			return
		}
		items = append(items, x)
	}
	if err := rows.Err(); err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, items)
}

// put adds an exercise, or changes the one named in the route. Exercises are
// hidden, never deleted, so that old records keep their meaning.
func (h handler) put(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name   string `json:"name"`
		Unit   string `json:"unit"`
		Hint   string `json:"hint"`
		Hidden bool   `json:"hidden"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	in.Name, in.Hint = strings.TrimSpace(in.Name), strings.TrimSpace(in.Hint)
	switch {
	case in.Name == "" || len([]rune(in.Name)) > 40:
		web.Error(w, http.StatusBadRequest, "Enter a name of up to 40 characters.")
		return
	case in.Unit != "reps" && in.Unit != "seconds":
		web.Error(w, http.StatusBadRequest, "Choose repetitions or time.")
		return
	case len([]rune(in.Hint)) > 100:
		web.Error(w, http.StatusBadRequest, "The hint can have up to 100 characters.")
		return
	}
	tx, err := h.store.db.BeginTx(r.Context(), nil)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer tx.Rollback()

	var id int64
	if text := r.PathValue("id"); text != "" {
		var unit string
		var used bool
		id, _ = strconv.ParseInt(text, 10, 64)
		err = tx.QueryRow(`SELECT unit, EXISTS (SELECT 1 FROM exercise_entries WHERE exercise_id = exercises.id)
			FROM exercises WHERE id = ?`, id).Scan(&unit, &used)
		if errors.Is(err, sql.ErrNoRows) {
			web.Error(w, http.StatusNotFound, ErrExerciseNotFound.Error())
			return
		}
		if err == nil && used && unit != in.Unit {
			web.Error(w, http.StatusConflict, "This exercise already has records, so it stays "+map[string]string{
				"reps": "in repetitions.", "seconds": "in time."}[unit])
			return
		}
	}
	var taken bool
	var count int
	if err == nil {
		err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM exercises WHERE name = ? COLLATE NOCASE AND id <> ?),
			(SELECT COUNT(*) FROM exercises)`, in.Name, id).Scan(&taken, &count)
	}
	switch {
	case err != nil:
	case taken:
		web.Error(w, http.StatusConflict, "There is already an exercise with this name. It may be hidden.")
		return
	case id != 0:
		_, err = tx.Exec(`UPDATE exercises SET name = ?, unit = ?, hint = ?, hidden = ? WHERE id = ?`,
			in.Name, in.Unit, in.Hint, in.Hidden, id)
	case count >= maxExercises:
		web.Error(w, http.StatusConflict, "The list is full.")
		return
	default:
		_, err = tx.Exec(`INSERT INTO exercises (slug, name, unit, hint, hidden, position)
			SELECT 'own-' || (MAX(id) + 1), ?, ?, ?, ?, MAX(position) + 1 FROM exercises`,
			in.Name, in.Unit, in.Hint, in.Hidden)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	h.list(w, r)
}

// order takes the ids of all exercises in their new order.
func (h handler) order(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	tx, err := h.store.db.BeginTx(r.Context(), nil)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM exercises`).Scan(&count); err != nil {
		web.ServerError(w, err)
		return
	}
	changed := 0
	for i, id := range in.IDs {
		res, err := tx.Exec(`UPDATE exercises SET position = ? WHERE id = ?`, i+1, id)
		if err != nil {
			web.ServerError(w, err)
			return
		}
		n, _ := res.RowsAffected()
		changed += int(n)
	}
	unique := slices.Clone(in.IDs)
	slices.Sort(unique)
	if changed != count || len(slices.Compact(unique)) != count {
		web.Error(w, http.StatusConflict, "The list was changed somewhere else. Open Settings again.")
		return
	}
	if err := tx.Commit(); err != nil {
		web.ServerError(w, err)
		return
	}
	h.list(w, r)
}
