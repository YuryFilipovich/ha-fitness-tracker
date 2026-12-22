// Package exercises stores and serves what each person logged per exercise and day.
//
// A day of one exercise is either a list of sets or one total, never both. It is
// always written as a whole, so saving, editing, deleting and undoing are the same
// operation with different content.
package exercises

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	maxSets    = 50
	maxReps    = 10_000
	maxSeconds = 6 * 60 * 60
	maxMetres  = 1_000_000
	maxGrams   = 1_000_000
)

var (
	ErrPersonNotFound   = errors.New("Person not found.")
	ErrExerciseNotFound = errors.New("Exercise not found.")
	// ErrChanged means the day no longer holds what the caller last saw.
	ErrChanged = errors.New("This day was changed somewhere else.")
)

// InvalidError describes input the user can correct.
type InvalidError struct{ Message string }

func (e InvalidError) Error() string { return e.Message }

func invalid(format string, args ...any) error {
	return InvalidError{fmt.Sprintf(format, args...)}
}

// Log is what was done of one exercise on one day. Nothing logged is no sets and no total.
type Log struct {
	Sets  []int `json:"sets"`
	Total *int  `json:"total"`
	// Weights holds the grams of each set, only for exercises with weights.
	Weights []int `json:"weights,omitempty"`
}

func (l Log) equal(o Log) bool {
	if (l.Total == nil) != (o.Total == nil) || (l.Total != nil && *l.Total != *o.Total) {
		return false
	}
	return slices.Equal(l.Sets, o.Sets) && slices.Equal(l.Weights, o.Weights)
}

func (l Log) validate(unit string) error {
	if len(l.Sets) > 0 && l.Total != nil {
		return invalid("Enter sets or a total, not both.")
	}
	if len(l.Sets) > maxSets {
		return invalid("A day can hold at most %d sets.", maxSets)
	}
	limit, word := maxReps, "repetitions"
	switch unit {
	case "reps":
		word = "" // people may count something else
	case "seconds":
		limit, word = maxSeconds, "seconds"
	case "metres", "kilometres":
		limit, word = maxMetres, "metres"
	case "weight":
		if l.Total != nil {
			return invalid("Enter sets, each with its weight.")
		}
		if len(l.Weights) != len(l.Sets) {
			return invalid("Enter a weight for each set.")
		}
	}
	if unit != "weight" && len(l.Weights) > 0 {
		return invalid("This exercise has no weights.")
	}
	for _, g := range l.Weights {
		if g < 1 || g > maxGrams {
			return invalid("Each weight must be above 0 and at most %d kg.", maxGrams/1000)
		}
	}
	amounts := l.Sets
	if l.Total != nil {
		amounts = []int{*l.Total}
	}
	for _, a := range amounts {
		if a < 1 || a > limit {
			return invalid("Each amount must be between 1 and %s.", strings.TrimSpace(fmt.Sprint(limit, " ", word)))
		}
	}
	return nil
}

type Exercise struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
	// Unit is reps, seconds, metres, kilometres (stored as metres) or weight
	// (repetitions with a weight).
	Unit string `json:"unit"`
	// CountName is what reps stands for if not repetitions, such as laps.
	CountName string `json:"count_name"`
	Hint      string `json:"hint"`
}

// PreviousLog is the most recent earlier day with this exercise, for "Same as last time".
type PreviousLog struct {
	Date string `json:"date"`
	Log  Log    `json:"log"`
}

type DayExercise struct {
	Exercise
	Log  Log          `json:"log"`
	Last *PreviousLog `json:"last"`
}

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Day returns the exercises this person chose, with that day's log. A hidden exercise
// still appears on days that have entries, so old records stay reachable.
func (s *Store) Day(ctx context.Context, personID int64, date string) ([]DayExercise, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := personExists(ctx, tx, personID); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT x.id, x.slug, x.name, x.unit, x.count_name, x.hint,
		       (SELECT max(e.date) FROM exercise_entries e
		         WHERE e.person_id = ?1 AND e.exercise_id = x.id AND e.date < ?2)
		  FROM exercises x
		  LEFT JOIN exercise_choices c ON c.exercise_id = x.id AND c.person_id = ?1
		 WHERE ifnull(c.shown, NOT x.hidden)
		    OR EXISTS (SELECT 1 FROM exercise_entries e
		                WHERE e.person_id = ?1 AND e.exercise_id = x.id AND e.date = ?2)
		 ORDER BY ifnull(c.position, x.position), x.id`, personID, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	day := []DayExercise{}
	for rows.Next() {
		var d DayExercise
		var last sql.NullString
		if err := rows.Scan(&d.ID, &d.Slug, &d.Name, &d.Unit, &d.CountName, &d.Hint, &last); err != nil {
			return nil, err
		}
		if last.Valid {
			d.Last = &PreviousLog{Date: last.String}
		}
		day = append(day, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	for i := range day {
		if day[i].Log, err = readLog(ctx, tx, personID, day[i].ID, date); err != nil {
			return nil, err
		}
		if last := day[i].Last; last != nil {
			if last.Log, err = readLog(ctx, tx, personID, day[i].ID, last.Date); err != nil {
				return nil, err
			}
		}
	}
	return day, nil
}

// Replace writes the whole day of one exercise. It fails with ErrChanged and returns
// the stored log when the day differs from expected, unless it already holds the
// requested log: then a retry after a lost response succeeds.
func (s *Store) Replace(ctx context.Context, personID int64, slug, date string, log, expected Log, now time.Time) (Log, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Log{}, err
	}
	defer tx.Rollback()

	if err := personExists(ctx, tx, personID); err != nil {
		return Log{}, err
	}
	var exerciseID int64
	var unit string
	err = tx.QueryRowContext(ctx, `SELECT id, unit FROM exercises WHERE slug = ?`, slug).Scan(&exerciseID, &unit)
	if errors.Is(err, sql.ErrNoRows) {
		return Log{}, ErrExerciseNotFound
	}
	if err != nil {
		return Log{}, err
	}
	if err := log.validate(unit); err != nil {
		return Log{}, err
	}

	stored, err := readLog(ctx, tx, personID, exerciseID, date)
	if err != nil {
		return Log{}, err
	}
	if stored.equal(log) {
		return stored, nil
	}
	if !stored.equal(expected) {
		return stored, ErrChanged
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM exercise_entries WHERE person_id = ? AND exercise_id = ? AND date = ?`,
		personID, exerciseID, date); err != nil {
		return Log{}, err
	}
	insert := func(setNumber any, amount int, weight any) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, weight_g, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			personID, exerciseID, date, setNumber, amount, weight, now.UTC().Format(time.RFC3339))
		return err
	}
	for i, amount := range log.Sets {
		var weight any
		if len(log.Weights) > 0 {
			weight = log.Weights[i]
		}
		if err := insert(i+1, amount, weight); err != nil {
			return Log{}, err
		}
	}
	if log.Total != nil {
		if err := insert(nil, *log.Total, nil); err != nil {
			return Log{}, err
		}
	}
	return log, tx.Commit()
}

func personExists(ctx context.Context, q queryer, id int64) error {
	var one int
	err := q.QueryRowContext(ctx, `SELECT 1 FROM people WHERE id = ?`, id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrPersonNotFound
	}
	return err
}

func readLog(ctx context.Context, q queryer, personID, exerciseID int64, date string) (Log, error) {
	log := Log{Sets: []int{}}
	rows, err := q.QueryContext(ctx, `
		SELECT set_number, amount, weight_g FROM exercise_entries
		 WHERE person_id = ? AND exercise_id = ? AND date = ?
		 ORDER BY set_number`, personID, exerciseID, date)
	if err != nil {
		return log, err
	}
	defer rows.Close()
	for rows.Next() {
		var set, weight sql.NullInt64
		var amount int
		if err := rows.Scan(&set, &amount, &weight); err != nil {
			return log, err
		}
		if set.Valid {
			log.Sets = append(log.Sets, amount)
		} else {
			log.Total = &amount
		}
		if weight.Valid {
			log.Weights = append(log.Weights, int(weight.Int64))
		}
	}
	return log, rows.Err()
}
