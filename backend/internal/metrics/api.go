package metrics

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

const (
	defaultDays = 14
	maxDays     = 366

	// The most that a day can hold, whether typed, read from a sensor or imported.
	MaxSteps    = 200_000
	MaxKm       = 300
	MaxSleepMin = 24 * 60
)

// Day is one date with the values that count. Nil means nothing was recorded.
type Day struct {
	Date       string    `json:"date"`
	Steps      *int64    `json:"steps"`
	DistanceKm *float64  `json:"distance_km"`
	SleepMin   *int64    `json:"sleep_min"`
	Corrected  Corrected `json:"corrected"`
}

// Corrected tells which values of a day were typed by hand.
type Corrected struct {
	Steps      bool `json:"steps"`
	DistanceKm bool `json:"distance_km"`
	SleepMin   bool `json:"sleep_min"`
}

// change separates "not sent" (leave alone) from null (back to automatic).
type change struct {
	sent  bool
	value *float64
}

func (c *change) UnmarshalJSON(b []byte) error {
	c.sent = true
	if bytes.Equal(b, []byte("null")) {
		c.value = nil
		return nil
	}
	return json.Unmarshal(b, &c.value)
}

func (c change) validWhole(max float64) bool {
	return c.value == nil || (*c.value >= 0 && *c.value <= max && *c.value == math.Trunc(*c.value))
}

type dayChange struct {
	Steps      change `json:"steps"`
	DistanceKm change `json:"distance_km"`
	SleepMin   change `json:"sleep_min"`
}

// Register adds the past-days API.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/people/{person_id}/days", s.listDays)
	mux.HandleFunc("GET /api/people/{person_id}/sensor-status", s.sensorStatus)
	mux.HandleFunc("PUT /api/people/{person_id}/days/{date}", s.putDay)
}

func (s *Service) person(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("person_id"), 10, 64)
	if err == nil {
		err = s.db.QueryRowContext(r.Context(), `SELECT id FROM people WHERE id = ?`, id).Scan(&id)
	}
	var numErr *strconv.NumError
	if errors.Is(err, sql.ErrNoRows) || errors.As(err, &numErr) {
		web.Error(w, http.StatusNotFound, "This person does not exist.")
		return 0, false
	}
	if err != nil {
		web.ServerError(w, err)
		return 0, false
	}
	return id, true
}

func (s *Service) listDays(w http.ResponseWriter, r *http.Request) {
	id, ok := s.person(w, r)
	if !ok {
		return
	}
	to := r.URL.Query().Get("to")
	if to == "" {
		to = day.Of(s.now())
	}
	if !day.Valid(to) {
		web.Error(w, http.StatusBadRequest, "Dates must look like 2027-03-02.")
		return
	}
	from := r.URL.Query().Get("from")
	if from == "" {
		from = day.Add(to, 1-defaultDays)
	}
	if !day.Valid(from) {
		web.Error(w, http.StatusBadRequest, "Dates must look like 2027-03-02.")
		return
	}
	if from > to || day.Add(from, maxDays-1) < to {
		web.Error(w, http.StatusBadRequest, "Choose between 1 and 366 days.")
		return
	}
	days, err := s.days(r.Context(), id, from, to)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	var lastSync *string
	if err := s.db.QueryRowContext(r.Context(),
		`SELECT MAX(synced_at) FROM sensor_readings WHERE person_id = ?`, id).Scan(&lastSync); err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]any{"days": days, "last_sync": lastSync, "today": day.Of(s.now())})
}

// days returns every date in the range, newest first, including empty ones.
func (s *Service) days(ctx context.Context, id int64, from, to string) ([]Day, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT t.date, t.steps, t.distance_km, t.sleep_min, m.steps_manual IS NOT NULL,
		        m.distance_km_manual IS NOT NULL, m.sleep_min_manual IS NOT NULL
		 FROM daily_totals t JOIN daily_metrics m USING (person_id, date)
		 WHERE t.person_id = ? AND t.date BETWEEN ? AND ?`, id, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	saved := map[string]Day{}
	for rows.Next() {
		var d Day
		if err := rows.Scan(&d.Date, &d.Steps, &d.DistanceKm, &d.SleepMin,
			&d.Corrected.Steps, &d.Corrected.DistanceKm, &d.Corrected.SleepMin); err != nil {
			return nil, err
		}
		saved[d.Date] = d
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []Day
	for date := to; date >= from; date = day.Add(date, -1) {
		d := saved[date]
		d.Date = date
		out = append(out, d)
	}
	return out, nil
}

func (s *Service) putDay(w http.ResponseWriter, r *http.Request) {
	id, ok := s.person(w, r)
	if !ok {
		return
	}
	date := r.PathValue("date")
	if !day.Valid(date) {
		web.Error(w, http.StatusBadRequest, "Dates must look like 2027-03-02.")
		return
	}
	today := day.Of(s.now())
	if date > today {
		web.Error(w, http.StatusBadRequest, "The date is in the future.")
		return
	}
	var c dayChange
	if !web.Decode(w, r, &c) {
		return
	}
	switch {
	// Correcting today would freeze it while steps are still being counted. The
	// night that ended this morning is over, so its sleep can be entered.
	case date == today && (c.Steps.sent || c.DistanceKm.sent):
		web.Error(w, http.StatusBadRequest, "Steps and distance can only be corrected for past days.")
		return
	case !c.Steps.validWhole(MaxSteps):
		web.Error(w, http.StatusBadRequest, "Steps must be a whole number from 0 to 200,000.")
		return
	case c.DistanceKm.value != nil && (*c.DistanceKm.value < 0 || *c.DistanceKm.value > MaxKm):
		web.Error(w, http.StatusBadRequest, "Distance must be from 0 to 300 km (186 mi).")
		return
	case !c.SleepMin.validWhole(MaxSleepMin):
		web.Error(w, http.StatusBadRequest, "Sleep must be from 0 to 24 hours.")
		return
	}
	_, err := s.db.ExecContext(r.Context(),
		`INSERT INTO daily_metrics (person_id, date, steps_manual, distance_km_manual, sleep_min_manual)
		 VALUES (?1, ?2, ?3, ?4, ?5)
		 ON CONFLICT (person_id, date) DO UPDATE SET
		     steps_manual       = CASE WHEN ?6 THEN excluded.steps_manual       ELSE steps_manual END,
		     distance_km_manual = CASE WHEN ?7 THEN excluded.distance_km_manual ELSE distance_km_manual END,
		     sleep_min_manual   = CASE WHEN ?8 THEN excluded.sleep_min_manual   ELSE sleep_min_manual END`,
		id, date, c.Steps.value, c.DistanceKm.value, c.SleepMin.value,
		c.Steps.sent, c.DistanceKm.sent, c.SleepMin.sent)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	days, err := s.days(r.Context(), id, date, date)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, days[0])
}
