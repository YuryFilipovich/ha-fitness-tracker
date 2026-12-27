// Package metrics saves daily steps, distance and sleep from Home Assistant
// sensors under the right date, and lets past days be corrected by hand.
package metrics

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"
)

// Once a minute rather than every five: steps synced just before midnight are
// lost if the phone clears the sensor before they are read.
const pollInterval = time.Minute

type Service struct {
	db  *sql.DB
	src Source
	now func() time.Time

	mu     sync.Mutex
	status map[statusKey]statusEntry // the latest reading of each sensor
}

func New(db *sql.DB, src Source, now func() time.Time) *Service {
	return &Service{db: db, src: src, now: now, status: map[statusKey]statusEntry{}}
}

// Run polls until ctx is cancelled. A failed poll is tried again. The log gets one
// line when reading starts to fail and one when it works again, not one each time.
func (s *Service) Run(ctx context.Context) {
	Repeat(ctx, pollInterval, "sensors", s.Poll)
}

// Repeat calls poll now and then again and again. what names it in the log.
func Repeat(ctx context.Context, every time.Duration, what string, poll func(context.Context) error) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	failing := false
	for {
		pollCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := poll(pollCtx)
		switch {
		case ctx.Err() != nil:
		case err != nil && !failing:
			log.Printf("%s not read, trying again every %v minutes: %v", what, every.Minutes(), err)
		case err == nil && failing:
			log.Printf("%s are read again", what)
		}
		failing = err != nil
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

type sensor struct {
	personID int64
	metric   Metric
	entityID string
}

// Poll reads every configured sensor once.
func (s *Service) Poll(ctx context.Context) error {
	sensors, err := s.sensors(ctx)
	if err != nil || len(sensors) == 0 {
		return err
	}
	ids := make([]string, len(sensors))
	for i, sn := range sensors {
		ids[i] = sn.entityID
	}
	started, states, err := Fetch(ctx, s.src, ids)
	if err != nil {
		for _, sn := range sensors {
			s.setStatus(sn, Status{Condition: Unreachable})
		}
		return err
	}
	var errs []error
	for _, sn := range sensors {
		r, ok := states[sn.entityID].Reading(sn.metric)
		if !ok {
			s.setStatus(sn, Status{Condition: NoValue})
			continue
		}
		// Saved, it would stay a record forever, because the highest value of a day counts.
		if r.Value > most[sn.metric] {
			s.setStatus(sn, Status{Condition: TooHigh})
			continue
		}
		if err := s.handle(ctx, sn, r, started); err != nil {
			errs = append(errs, fmt.Errorf("%s of person %d: %w", sn.metric, sn.personID, err))
		}
	}
	return errors.Join(errs...)
}

func (s *Service) sensors(ctx context.Context) ([]sensor, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, step_sensor, distance_sensor, sleep_sensor FROM people ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []sensor
	for rows.Next() {
		var id int64
		var steps, distance, sleep string
		if err := rows.Scan(&id, &steps, &distance, &sleep); err != nil {
			return nil, err
		}
		for _, sn := range []sensor{{id, Steps, steps}, {id, Distance, distance}, {id, Sleep, sleep}} {
			if sn.entityID == "" {
				continue
			}
			if !entityID.MatchString(sn.entityID) {
				log.Printf("the %s sensor name of person %d is not valid, skipped", sn.metric, id)
				continue
			}
			out = append(out, sn)
		}
	}
	return out, rows.Err()
}

var most = map[Metric]float64{Steps: MaxSteps, Distance: MaxKm, Sleep: MaxSleepMin}

var autoColumn = map[Metric]string{
	Steps:    "steps_auto",
	Distance: "distance_km_auto",
	Sleep:    "sleep_min_auto",
}

func (s *Service) handle(ctx context.Context, sn sensor, r Reading, started time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var prev *Previous
	var p Previous
	err = tx.QueryRowContext(ctx,
		`SELECT value, day FROM sensor_readings WHERE person_id = ? AND metric = ? AND entity_id = ?`,
		sn.personID, sn.metric, sn.entityID).Scan(&p.Value, &p.Day)
	switch {
	case err == nil:
		prev = &p
	case !errors.Is(err, sql.ErrNoRows):
		return err
	}

	d := decide(sn.metric, r, prev, started, s.now())
	switch d.action {
	case wait:
		s.setStatus(sn, Status{Condition: d.waiting, Value: &r.Value})
		return nil
	case skip:
		s.setStatus(sn, Status{Condition: Saved, Value: &r.Value, Day: prev.Day})
		// Reported only moves past Changed when the phone itself sent the value.
		if r.Reported.Sub(r.Changed) < time.Second {
			return nil
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE sensor_readings SET synced_at = ? WHERE person_id = ? AND metric = ? AND synced_at < ?`,
			stamp(r.Reported), sn.personID, sn.metric, stamp(r.Reported))
		if err != nil {
			return err
		}
		return tx.Commit()
	case save:
		col := autoColumn[sn.metric]
		value := "excluded." + col
		if d.highest {
			value = fmt.Sprintf("MAX(COALESCE(%s, 0), excluded.%s)", col, col)
		}
		_, err = tx.ExecContext(ctx, fmt.Sprintf(
			`INSERT INTO daily_metrics (person_id, date, %s, last_sync) VALUES (?, ?, ?, ?)
			 ON CONFLICT (person_id, date) DO UPDATE SET %s = %s, last_sync = excluded.last_sync`,
			col, col, value), sn.personID, d.day, r.Value, stamp(d.at))
		if err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO sensor_readings (person_id, metric, entity_id, value, day, synced_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT (person_id, metric) DO UPDATE SET entity_id = excluded.entity_id,
		     value = excluded.value, day = excluded.day, synced_at = excluded.synced_at`,
		sn.personID, sn.metric, sn.entityID, r.Value, d.day, stamp(d.at))
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.setStatus(sn, Status{Condition: Saved, Value: &r.Value, Day: d.day})
	return nil
}

// stamp has a fixed width, so stored times also sort as text.
func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05Z") }
