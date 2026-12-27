package exercises

import (
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

const maxExercises = 60

// stored tells what the amounts of a unit are. Used exercises can only change to a
// unit that stores the same, because it gives the saved amounts their meaning.
var stored = map[string]string{
	"reps": "count", "seconds": "seconds", "metres": "metres", "kilometres": "metres", "weight": "count and grams",
}

// entriesOfX finds anyone's records of the exercise x. It goes person by person,
// because the indexes start with the person; CROSS JOIN keeps SQLite to that order.
const entriesOfX = `SELECT 1 FROM people p CROSS JOIN exercise_entries e
	WHERE e.person_id = p.id AND e.exercise_id = x.id`

// ListItem is an exercise as one person sees it in Settings.
type ListItem struct {
	Exercise
	// Tag is the type of exercise, one of TagNames.
	Tag string `json:"tag"`
	// Ride means that its distances count for journeys by bike.
	Ride  bool `json:"ride"`
	Shown bool `json:"shown"`
	// Used means that someone has records of it.
	Used bool `json:"used"`
}

func (h handler) list(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.store.db)
	if !ok {
		return
	}
	rows, err := h.store.db.QueryContext(r.Context(), `
		SELECT x.id, x.slug, x.name, x.unit, x.count_name, x.hint, ifnull(c.shown, NOT x.hidden),
		       EXISTS (`+entriesOfX+`),
		       ifnull((SELECT tag FROM exercise_tags t WHERE t.exercise_id = x.id ORDER BY since DESC LIMIT 1), 'strength'), x.ride
		  FROM exercises x
		  LEFT JOIN exercise_choices c ON c.exercise_id = x.id AND c.person_id = ?
		 ORDER BY ifnull(c.position, x.position), x.id`, person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer rows.Close()
	items := []ListItem{}
	for rows.Next() {
		var x ListItem
		if err := rows.Scan(&x.ID, &x.Slug, &x.Name, &x.Unit, &x.CountName, &x.Hint, &x.Shown, &x.Used, &x.Tag, &x.Ride); err != nil {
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
//
// Someone who adds an exercise sees it at once. The others find it in their list
// and can turn it on, so that nobody's screen fills up with what others do.
func (h handler) put(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.store.db)
	if !ok {
		return
	}
	var in struct {
		Name      string `json:"name"`
		Unit      string `json:"unit"`
		CountName string `json:"count_name"`
		Hint      string `json:"hint"`
		Tag       string `json:"tag"`  // without one a changed exercise keeps its own
		Ride      *bool  `json:"ride"` // the same
		Shown     bool   `json:"shown"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	in.Name, in.Hint, in.CountName = strings.TrimSpace(in.Name), strings.TrimSpace(in.Hint), strings.TrimSpace(in.CountName)
	if in.Unit != "reps" {
		in.CountName = ""
	}
	switch {
	case in.Name == "" || len([]rune(in.Name)) > 40:
		web.Error(w, http.StatusBadRequest, "Enter a name of up to 40 characters.")
		return
	case stored[in.Unit] == "":
		web.Error(w, http.StatusBadRequest, "Choose how the exercise is measured.")
		return
	case in.Tag != "" && !knownTag(in.Tag):
		web.Error(w, http.StatusBadRequest, "Choose the type of exercise.")
		return
	case len([]rune(in.CountName)) > 12:
		web.Error(w, http.StatusBadRequest, "The word for what you count can have up to 12 characters.")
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
	var used bool
	if text := r.PathValue("id"); text != "" {
		var unit string
		id, _ = strconv.ParseInt(text, 10, 64)
		err = tx.QueryRow(`SELECT unit, EXISTS (`+entriesOfX+`)
			FROM exercises x WHERE id = ?`, id).Scan(&unit, &used)
		if errors.Is(err, sql.ErrNoRows) {
			web.Error(w, http.StatusNotFound, ErrExerciseNotFound.Error())
			return
		}
		if err == nil && used && stored[unit] != stored[in.Unit] {
			web.Error(w, http.StatusConflict, "This exercise already has records, so it keeps its measure.")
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
		web.Error(w, http.StatusConflict, "There is already an exercise with this name. Look for it in the list, it may be hidden.")
		return
	case id != 0:
		_, err = tx.Exec(`UPDATE exercises SET name = ?, unit = ?, count_name = ?, hint = ? WHERE id = ?`,
			in.Name, in.Unit, in.CountName, in.Hint, id)
	case count >= maxExercises:
		web.Error(w, http.StatusConflict, "The list is full.")
		return
	default:
		in.Shown = true
		if in.Tag == "" {
			in.Tag = usualTag(in.Unit)
		}
		err = tx.QueryRow(`INSERT INTO exercises (slug, name, unit, count_name, hint, hidden, position)
			SELECT 'own-' || (MAX(id) + 1), ?, ?, ?, ?, 1, MAX(position) + 1 FROM exercises RETURNING id`,
			in.Name, in.Unit, in.CountName, in.Hint).Scan(&id)
	}
	if err == nil && in.Tag != "" {
		err = setTag(tx, id, in.Tag, used, h.today())
	}
	if err == nil && in.Ride != nil {
		_, err = tx.Exec(`UPDATE exercises SET ride = ? WHERE id = ?`, *in.Ride && stored[in.Unit] == "metres", id)
	}
	if err == nil {
		_, err = tx.Exec(`INSERT INTO exercise_choices (person_id, exercise_id, shown) VALUES (?, ?, ?)
			ON CONFLICT DO UPDATE SET shown = excluded.shown`, person, id, in.Shown)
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

// show shows or hides an exercise for this person. It leaves the name and the rest
// alone, because someone else may have changed them since this list was read.
func (h handler) show(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.store.db)
	if !ok {
		return
	}
	var in struct {
		Shown *bool `json:"shown"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if in.Shown == nil {
		web.Error(w, http.StatusBadRequest, "The request must hold shown.")
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	res, err := h.store.db.ExecContext(r.Context(), `INSERT INTO exercise_choices (person_id, exercise_id, shown)
		SELECT ?, id, ? FROM exercises WHERE id = ?
		ON CONFLICT DO UPDATE SET shown = excluded.shown`, person, *in.Shown, id)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		web.Error(w, http.StatusNotFound, ErrExerciseNotFound.Error())
		return
	}
	h.list(w, r)
}

// order takes the ids of all exercises in this person's new order.
func (h handler) order(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.store.db)
	if !ok {
		return
	}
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
		res, err := tx.Exec(`INSERT INTO exercise_choices (person_id, exercise_id, position)
			SELECT ?, id, ? FROM exercises WHERE id = ?
			ON CONFLICT DO UPDATE SET position = excluded.position`, person, i+1, id)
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
