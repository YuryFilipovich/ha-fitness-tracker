package metrics

import (
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
)

// Metric is one of the values read from a phone sensor.
type Metric string

const (
	Steps    Metric = "steps"
	Distance Metric = "distance"
	Sleep    Metric = "sleep"

	// Weight and Fat are private. They are saved by package body, never here.
	Weight Metric = "weight"
	Fat    Metric = "fat"
)

const (
	// Home Assistant sets last_changed to the restart time when it restores a
	// sensor. Timestamps this close to a start prove nothing by themselves.
	startupWindow = 10 * time.Minute

	// More than anyone covers on foot. A larger total so soon after midnight was
	// counted by the phone before midnight and only delivered after it.
	maxStepsPerMinute = 250.0
	maxKmPerMinute    = 0.4

	// The companion app's "last night" runs from 18:00 to 18:00.
	sleepDayStartHour = 18
	// From 18:00 to 03:00 a sleep value may be last night's, a nap, or the start
	// of the coming night.
	sleepUnclearUntilHour = 3
	earliestBedtimeHour   = 21
	longSleepMinutes      = 180
)

// Reading is a sensor value as Home Assistant reports it.
type Reading struct {
	Value    float64
	Changed  time.Time // last_changed: also reset by a restart
	Reported time.Time // last_reported: moves when the phone re-sends the same value
	Measured time.Time // zero unless the sensor tells
}

// SentAt is when the phone sent the value. It is not known if Home Assistant, last
// started at started, has only shown the value from before that start.
func (r Reading) SentAt(started time.Time) (at time.Time, known bool) {
	settled := started.Add(startupWindow)
	if r.Changed.After(settled) {
		return r.Changed, true
	}
	return r.Reported, r.Reported.After(settled)
}

// Previous is the last reading that was handled for the same sensor.
type Previous struct {
	Value float64
	Day   string
}

type action int

const (
	// skip: nothing new; remember nothing.
	skip action = iota
	// wait: possibly new, but its date is not known yet; look again next time.
	wait
	// remember: note the value so that it is not mistaken for a new one later.
	remember
	// save: store the value for Day.
	save
)

type decision struct {
	action action
	day    string
	// highest keeps the larger of the stored and the new value.
	highest bool
	// at is when the phone sent the value.
	at time.Time
	// waiting tells why the value is not saved yet.
	waiting Condition
}

// decide works out which date a reading belongs to. started is when Home
// Assistant last started; prev is nil when the sensor was never read before.
func decide(m Metric, r Reading, prev *Previous, started, now time.Time) decision {
	// Restarts, integration reloads and quiet hours all show the old value again.
	if prev != nil && r.Value == prev.Value {
		return decision{action: skip}
	}

	at, known := r.SentAt(started)
	if !known {
		if m == Sleep || prev == nil || prev.Day != day.Of(r.Changed) {
			// After a power cut Home Assistant can restore a value older than the
			// last one seen, so a different value is no proof of a phone sync.
			return decision{action: wait, waiting: WaitingRestart}
		}
		// Same day on both sides of the restart: highest-wins makes an old total harmless.
		at = r.Changed
	}

	if m == Sleep {
		return decideSleep(r.Value, at, now)
	}

	today := day.Of(at)
	if r.Value > maxSinceMidnight(m, at) {
		if prev == nil {
			return decision{action: remember, day: today, at: at}
		}
		return decision{action: save, day: day.Add(today, -1), highest: true, at: at}
	}
	return decision{action: save, day: today, highest: true, at: at}
}

func maxSinceMidnight(m Metric, at time.Time) float64 {
	minutes := at.Sub(atHour(at, 0, 0)).Minutes()
	if m == Distance {
		return minutes * maxKmPerMinute
	}
	return minutes * maxStepsPerMinute
}

// decideSleep dates a night by the morning it ends.
func decideSleep(minutes float64, at, now time.Time) decision {
	hour := at.In(day.Location()).Hour()
	var lastNight string // date of the night that has already ended
	var bedtime, clearAt time.Time
	switch {
	case hour >= sleepDayStartHour:
		lastNight = day.Of(at)
		bedtime = atHour(at, 0, earliestBedtimeHour)
		clearAt = atHour(at, 1, sleepUnclearUntilHour)
	case hour < sleepUnclearUntilHour:
		lastNight = day.Add(day.Of(at), -1)
		bedtime = atHour(at, -1, earliestBedtimeHour)
		clearAt = atHour(at, 0, sleepUnclearUntilHour)
	default:
		// Later readings are more complete, and may also correct downwards.
		return decision{action: save, day: day.Of(at), at: at}
	}

	// Too long to have been slept since bedtime: last night's data, synced late.
	if minutes >= longSleepMinutes && minutes > at.Sub(bedtime).Minutes() {
		return decision{action: save, day: lastNight, highest: true, at: at}
	}
	// A nap or half a night. The full night normally replaces it by morning.
	if now.Before(clearAt) {
		return decision{action: wait, waiting: WaitingNight}
	}
	return decision{action: save, day: day.Add(lastNight, 1), at: at}
}

// atHour is the given local hour, offset by whole calendar days from t's date.
func atHour(t time.Time, days, hour int) time.Time {
	y, m, d := t.In(day.Location()).Date()
	return time.Date(y, m, d+days, hour, 0, 0, 0, day.Location())
}
