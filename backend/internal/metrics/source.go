package metrics

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Source renders a Home Assistant template (POST /api/template).
//
// Templates are used instead of GET /api/states because that endpoint returns an
// outdated last_reported when a phone re-sends an unchanged value (seen on
// Home Assistant 2026.12.3).
type Source interface {
	Template(ctx context.Context, template string) (string, error)
}

// Entity ids become part of a template, so nothing else may get through.
var entityID = regexp.MustCompile(`^sensor\.[a-z0-9_]+$`)

// IsSensor reports whether id can be the name of a sensor.
func IsSensor(id string) bool { return entityID.MatchString(id) }

// SensorState is one sensor as Home Assistant shows it.
type SensorState struct {
	State    string `json:"state"`
	Unit     string `json:"unit"`
	Changed  string `json:"changed"`
	Reported string `json:"reported"`
	// Date is when it was measured. Android tells it for weight and body fat, an iPhone does not.
	Date string `json:"date,omitempty"`
}

type snapshot struct {
	// Started is the oldest last_changed of any entity. All of them are reset at
	// start-up, so it marks the last start of Home Assistant.
	Started string                 `json:"started"`
	Sensors map[string]SensorState `json:"sensors"`
}

const templateText = `{%% set ns = namespace(sensors={}) %%}` +
	`{%% for id in [%s] %%}{%% set s = states[id] %%}{%% if s %%}` +
	`{%% set ns.sensors = dict(ns.sensors, **{id: {'state': s.state, ` +
	`'unit': s.attributes.get('unit_of_measurement') or '', ` +
	`'changed': s.last_changed.isoformat(), 'reported': s.last_reported.isoformat(), ` +
	`'date': (s.attributes.get('date') or '') | string}}) %%}` +
	`{%% endif %%}{%% endfor %%}` +
	`{{ {'started': (states | map(attribute='last_changed') | min).isoformat(), ` +
	`'sensors': ns.sensors} | to_json }}`

// Fetch reads all sensors in one request, so they share one moment in time.
func Fetch(ctx context.Context, src Source, ids []string) (time.Time, map[string]SensorState, error) {
	quoted := make([]string, len(ids))
	for i, id := range ids {
		quoted[i] = "'" + id + "'"
	}
	text, err := src.Template(ctx, fmt.Sprintf(templateText, strings.Join(quoted, ", ")))
	if err != nil {
		return time.Time{}, nil, err
	}
	var s snapshot
	if err := json.Unmarshal([]byte(text), &s); err != nil {
		return time.Time{}, nil, fmt.Errorf("read Home Assistant answer: %w", err)
	}
	started, err := time.Parse(time.RFC3339, s.Started)
	if err != nil {
		return time.Time{}, nil, fmt.Errorf("read Home Assistant start time: %w", err)
	}
	return started, s.Sensors, nil
}

// factors convert the units of Home Assistant to km, minutes, grams and tenths of a per cent.
var factors = map[Metric]map[string]float64{
	Distance: {"km": 1, "m": 0.001, "mi": 1.609344, "ft": 0.0003048, "yd": 0.0009144},
	Sleep:    {"min": 1, "h": 60, "s": 1.0 / 60},
	Weight:   {"g": 1, "kg": 1000, "lb": 453.59237, "st": 6350.29318},
	Fat:      {"%": 10},
}

func factorOf(m Metric, unit string) (float64, bool) {
	if m == Steps { // a plain count, whatever the phone calls it
		return 1, true
	}
	f, ok := factors[m][unit]
	return f, ok
}

// Reads reports whether a sensor with this unit can be used for m.
func Reads(m Metric, unit string) bool {
	_, ok := factorOf(m, unit)
	return ok
}

// Reading converts a state to the unit that is stored, see factors.
// ok is false for "unavailable", "unknown" and anything else that is no number.
func (s SensorState) Reading(m Metric) (r Reading, ok bool) {
	v, err := strconv.ParseFloat(s.State, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return r, false
	}
	factor, ok := factorOf(m, s.Unit)
	if !ok {
		return r, false
	}
	v *= factor
	if m == Distance {
		v = math.Round(v*1000) / 1000
	} else {
		v = math.Round(v)
	}
	changed, err1 := time.Parse(time.RFC3339, s.Changed)
	reported, err2 := time.Parse(time.RFC3339, s.Reported)
	if err1 != nil || err2 != nil {
		return r, false
	}
	measured, _ := time.Parse(time.RFC3339, s.Date) // zero without a full time
	return Reading{Value: v, Changed: changed, Reported: reported, Measured: measured}, true
}
