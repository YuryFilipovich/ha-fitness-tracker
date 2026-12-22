// Package home brings a person's day into Home Assistant itself: as sensors for
// dashboards and automations, and as reminders on the person's own phone. It also
// keeps the settings of the weekly summary, which can be one of those reminders.
//
// Everything is off until a person turns it on, and only that person can.
// Body measurements are private and must never be used here.
package home

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
)

// HomeAssistant is what this package needs of ha.Client.
type HomeAssistant interface {
	SetState(ctx context.Context, entityID, state string, attributes map[string]any) error
	RemoveState(ctx context.Context, entityID string) error
	Phones(ctx context.Context) ([]string, error)
	Notify(ctx context.Context, phone string, n ha.Notification) error
	Clear(ctx context.Context, phone, tag string) error
}

type Service struct {
	db  *sql.DB
	ha  HomeAssistant
	now func() time.Time

	// One at a time, so that a changed setting and the timer cannot cross.
	mu sync.Mutex
	// Sensors known not to be in Home Assistant, so that they are removed only once.
	gone map[string]bool
}

func New(db *sql.DB, client HomeAssistant, now func() time.Time) *Service {
	return &Service{db: db, ha: client, now: now, gone: map[string]bool{}}
}

// Run keeps sensors and reminders up to date until ctx is cancelled. Sensors are sent
// every minute even if nothing changed, because Home Assistant forgets them when it
// restarts. The log gets one line when that starts to fail and one when it works again.
func (s *Service) Run(ctx context.Context) {
	failing := false
	for {
		// Just after the full minute, so that reminders come at the chosen time.
		select {
		case <-ctx.Done():
			s.stop()
			return
		case <-time.After(time.Until(time.Now().Truncate(time.Minute).Add(time.Minute + 2*time.Second))):
		}
		tick, cancel := context.WithTimeout(ctx, 45*time.Second)
		err := s.Tick(tick)
		cancel()
		switch {
		case ctx.Err() != nil:
		case err != nil && !failing:
			log.Printf("sensors or reminders not sent, trying again every minute: %v", err)
		case err == nil && failing:
			log.Print("sensors and reminders are sent again")
		}
		failing = err != nil
	}
}

// Tick sends the sensors and whatever reminder is due.
func (s *Service) Tick(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sensors := s.sendSensors(ctx, false)
	if err := s.remind(ctx); err != nil {
		return err
	}
	return sensors
}

// stop marks the sensors as unavailable, because nobody updates them any more. Home
// Assistant allows 10 seconds for stopping.
func (s *Service) stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.sendSensors(ctx, true); err != nil {
		log.Printf("sensors not marked as unavailable: %v", err)
	}
}
