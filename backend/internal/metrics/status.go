package metrics

import (
	"net/http"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

// Condition says what became of the latest reading of a sensor.
type Condition string

const (
	// Unread: not looked at yet, for example just after it was chosen.
	Unread Condition = "unread"
	// Saved: the value is stored under Day.
	Saved Condition = "saved"
	// WaitingRestart: Home Assistant restarted and the phone has sent nothing
	// since, so it is not known which day the value belongs to.
	WaitingRestart Condition = "waiting_restart"
	// WaitingNight: a short sleep in the evening or night that may still grow.
	WaitingNight Condition = "waiting_night"
	// NoValue: the sensor is missing, unavailable or not a number in a known unit.
	NoValue Condition = "no_value"
	// TooHigh: more than anyone can reach in a day, such as a sensor that counts for life.
	TooHigh Condition = "too_high"
	// Unreachable: Home Assistant did not answer.
	Unreachable Condition = "unreachable"
)

// Status is the latest reading of one sensor in the unit that is stored.
type Status struct {
	Condition Condition `json:"condition"`
	Value     *float64  `json:"value"`
	Day       string    `json:"day"` // only when saved
}

type statusKey struct {
	person int64
	metric Metric
}

type statusEntry struct {
	entityID string
	Status
}

func (s *Service) setStatus(sn sensor, st Status) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status[statusKey{sn.personID, sn.metric}] = statusEntry{sn.entityID, st}
}

// sensorStatus answers with one entry per chosen sensor.
func (s *Service) sensorStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := s.person(w, r)
	if !ok {
		return
	}
	sensors, err := s.sensors(r.Context())
	if err != nil {
		web.ServerError(w, err)
		return
	}
	out := map[Metric]Status{}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sn := range sensors {
		if sn.personID != id {
			continue
		}
		out[sn.metric] = Status{Condition: Unread}
		if e, ok := s.status[statusKey{id, sn.metric}]; ok && e.entityID == sn.entityID {
			out[sn.metric] = e.Status
		}
	}
	web.JSON(w, http.StatusOK, out)
}
