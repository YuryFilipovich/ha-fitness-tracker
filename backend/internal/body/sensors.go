package body

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/metrics"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

// People step on a scale once a day, so there is no hurry.
const pollInterval = 5 * time.Minute

// columns are where the value of a sensor goes, and the limits of what is believed. A
// scale that could not measure body fat gives 0.
var columns = map[metrics.Metric]struct {
	value, auto string
	low, high   int64
}{
	metrics.Weight: {"weight_g", "weight_auto", minGrams, maxGrams},
	metrics.Fat:    {"fat_permille", "fat_auto", minFat, maxFat},
}

// Why a reading is not saved.
const (
	noValue = "no_value" // missing, unavailable, no number, or no possible weight or body fat
	undated = "undated"  // the first value of a sensor that does not tell when it was measured
	restart = "restart"  // Home Assistant restarted and the phone has sent nothing since
)

// Unsaved is a reading that is not among the measurements.
type Unsaved struct {
	Field  string `json:"field"` // like the fields of Entry
	Reason string `json:"reason"`
	Value  *int64 `json:"value"` // nil with noValue
}

// unsaved leaves out what was typed in the meantime, also if it was rounded to 0.1 kg.
func (a *Service) unsaved(person int64, login string, chosen Sensors, entries []Entry) []Unsaved {
	out := []Unsaved{}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, s := range []sensor{{person, login, metrics.Weight, chosen.Weight}, {person, login, metrics.Fat, chosen.Fat}} {
		u, ok := a.latest[s]
		if !ok || u.Value != nil && slices.ContainsFunc(entries, func(e Entry) bool {
			if s.metric == metrics.Weight {
				return e.WeightG != nil && max(*e.WeightG-*u.Value, *u.Value-*e.WeightG) <= 50
			}
			return e.Fat != nil && *e.Fat == *u.Value
		}) {
			continue
		}
		out = append(out, u)
	}
	return out
}

// note keeps why a reading was not saved. An empty reason means that nothing is open.
func (a *Service) note(s sensor, reason string, value *int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if reason == "" {
		delete(a.latest, s)
		return
	}
	a.latest[s] = Unsaved{columns[s.metric].value, reason, value}
}

// Run reads the chosen sensors until ctx is cancelled.
func (a *Service) Run(ctx context.Context) {
	metrics.Repeat(ctx, pollInterval, "weight and body fat sensors", a.Poll)
}

// readNow makes a sensor that was just chosen show up at once. If Home Assistant does not
// answer now, Run tries again and writes it to the log.
func (a *Service) readNow(r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	_ = a.Poll(ctx)
}

// choose saves the sensors of a person. An empty name removes one, its values stay.
func (a *Service) choose(w http.ResponseWriter, r *http.Request) {
	person, login, ok := a.owner(w, r)
	if !ok {
		return
	}
	var in Sensors
	if !web.Decode(w, r, &in) {
		return
	}
	chosen := map[metrics.Metric]string{metrics.Weight: strings.TrimSpace(in.Weight), metrics.Fat: strings.TrimSpace(in.Fat)}
	for _, id := range chosen {
		if id != "" && !metrics.IsSensor(id) {
			web.Error(w, http.StatusBadRequest, "A sensor looks like sensor.example_weight. Leave the field empty if there is none.")
			return
		}
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	for metric, id := range chosen {
		if err == nil {
			// The same sensor keeps its last reading, so that a day deleted by hand stays deleted.
			_, err = tx.ExecContext(r.Context(), `DELETE FROM body_sensors
				WHERE person_id = ? AND ha_user_id = ? AND metric = ? AND entity_id <> ?`, person, login, metric, id)
		}
		if err == nil && id != "" {
			_, err = tx.ExecContext(r.Context(), `INSERT INTO body_sensors (person_id, ha_user_id, metric, entity_id)
				VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING`, person, login, metric, id)
		}
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	a.readNow(r)
	a.answer(w, r, person, login)
}

type sensor struct {
	person   int64
	login    string
	metric   metrics.Metric
	entityID string
}

// Poll reads the sensors of everyone who has measurements switched on, once.
func (a *Service) Poll(ctx context.Context) error {
	sensors, err := a.sensors(ctx)
	if err != nil || len(sensors) == 0 {
		return err
	}
	ids := make([]string, len(sensors))
	for i, s := range sensors {
		ids[i] = s.entityID
	}
	started, states, err := metrics.Fetch(ctx, a.src, ids)
	if err != nil {
		return err
	}
	var errs []error
	for _, s := range sensors {
		r, ok := states[s.entityID].Reading(s.metric)
		if c := columns[s.metric]; !ok || r.Value < float64(c.low) || r.Value > float64(c.high) {
			a.note(s, noValue, nil)
			continue
		}
		if err := a.handle(ctx, s, r, started); err != nil {
			errs = append(errs, fmt.Errorf("%s of person %d: %w", s.metric, s.person, err))
		}
	}
	return errors.Join(errs...)
}

// sensors lists them only while the login is linked to the profile, like Owner.
func (a *Service) sensors(ctx context.Context) ([]sensor, error) {
	rows, err := a.db.QueryContext(ctx, `SELECT s.person_id, s.ha_user_id, s.metric, s.entity_id
		FROM body_sensors s JOIN body_people b USING (person_id, ha_user_id)
		JOIN people p ON p.id = s.person_id AND p.ha_user_id = s.ha_user_id ORDER BY s.person_id, s.metric`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []sensor
	for rows.Next() {
		var s sensor
		if err := rows.Scan(&s.person, &s.login, &s.metric, &s.entityID); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// handle saves a reading under the day it was measured.
//
// A sensor that tells the time (Android) is taken at its word. For any other (iPhone) a
// value is new when it differs from the last one, and belongs to the day it arrived. Its
// first value is only remembered: it can be up to a year old.
func (a *Service) handle(ctx context.Context, s sensor, r metrics.Reading, started time.Time) error {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	value := int64(r.Value)
	var last sql.NullInt64
	var lastTime sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT value, measured_at FROM body_sensors
		WHERE person_id = ? AND ha_user_id = ? AND metric = ? AND entity_id = ?`, s.person, s.login, s.metric, s.entityID).Scan(&last, &lastTime)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // another one was chosen in the meantime
	}
	if err != nil {
		return err
	}

	at, measured := r.Measured, sql.NullString{}
	if at.IsZero() {
		if last.Valid && last.Int64 == value {
			// Either saved, or the first value, and then it is not among the measurements.
			a.note(s, undated, &value)
			return nil
		}
		var known bool
		if at, known = r.SentAt(started); !known {
			a.note(s, restart, &value)
			return nil // it may be older than the last one, so wait for the phone
		}
	} else {
		measured = sql.NullString{String: at.UTC().Format(time.RFC3339Nano), Valid: true}
		if last.Valid && last.Int64 == value && lastTime == measured {
			a.note(s, "", nil)
			return nil
		}
	}
	date := day.Of(at)
	if date > day.Of(a.now()) || !day.Valid(date) {
		return nil
	}
	if measured.Valid || last.Valid {
		c := columns[s.metric]
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`INSERT INTO body_measurements (person_id, ha_user_id, date, %[1]s, %[2]s)
			VALUES (?, ?, ?, ?, 1) ON CONFLICT DO UPDATE SET %[1]s = excluded.%[1]s, %[2]s = 1
			WHERE %[1]s IS NULL OR %[2]s`, c.value, c.auto), s.person, s.login, date, value); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE body_sensors SET value = ?, measured_at = ?
		WHERE person_id = ? AND ha_user_id = ? AND metric = ?`, value, measured, s.person, s.login, s.metric); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if measured.Valid || last.Valid {
		a.note(s, "", nil)
	} else {
		a.note(s, undated, &value)
	}
	return nil
}
