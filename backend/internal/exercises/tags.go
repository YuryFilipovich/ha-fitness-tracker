package exercises

import (
	"context"
	"database/sql"
	"slices"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
)

// TagNames are the types of exercise, one for each exercise. Runs have a log of their own
// and need none.
var TagNames = []string{"strength", "core", "cardio", "stretch"}

// Tags holds the types that each exercise has had, the oldest first.
type Tags map[int64][]tagged

type tagged struct{ since, tag string }

// LoadTags reads the types of all exercises.
func LoadTags(ctx context.Context, db *sql.DB) (Tags, error) {
	rows, err := db.QueryContext(ctx, `SELECT exercise_id, since, tag FROM exercise_tags ORDER BY exercise_id, since`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tags := Tags{}
	for rows.Next() {
		var id int64
		var t tagged
		if err := rows.Scan(&id, &t.since, &t.tag); err != nil {
			return nil, err
		}
		tags[id] = append(tags[id], t)
	}
	return tags, rows.Err()
}

// On returns the type that counts on a date, or "" for an unknown exercise.
func (t Tags) On(exercise int64, date string) string {
	tag := ""
	for _, x := range t[exercise] {
		if x.since <= date {
			tag = x.tag
		}
	}
	return tag
}

// usualTag is for a page from before there were types, which sends none.
func usualTag(unit string) string {
	if stored[unit] == "metres" {
		return "cardio"
	}
	return "strength"
}

// setTag saves a type. The hunts of this week and before keep what they asked for, so a
// changed type counts from next Monday. As long as nobody has logged the exercise, no hunt
// can have counted it, and the change counts at once.
func setTag(tx *sql.Tx, id int64, tag string, used bool, today string) error {
	var now string
	err := tx.QueryRow(`SELECT tag FROM exercise_tags WHERE exercise_id = ? ORDER BY since DESC LIMIT 1`, id).Scan(&now)
	if err == nil && now == tag {
		return nil
	}
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	since := day.Add(day.Monday(today), 7)
	if !used || now == "" {
		since = ""
		if _, err := tx.Exec(`DELETE FROM exercise_tags WHERE exercise_id = ?`, id); err != nil {
			return err
		}
	}
	_, err = tx.Exec(`INSERT INTO exercise_tags (exercise_id, since, tag) VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET tag = excluded.tag`, id, since, tag)
	return err
}

func knownTag(tag string) bool { return slices.Contains(TagNames, tag) }
