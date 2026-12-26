package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/unchanged"
)

// zones are the first and the last places with a New Year, some with half hours, and
// some where it is still or already another day in UTC and in Warsaw.
var zones = []string{
	"Pacific/Kiritimati", "Pacific/Auckland", "Australia/Adelaide", "Asia/Tokyo", "Asia/Kathmandu", "Asia/Kolkata",
	"Europe/Warsaw", "UTC", "Europe/London", "America/St_Johns", "America/New_York", "America/Los_Angeles", "Pacific/Honolulu", "Pacific/Pago_Pago",
}

// TestNewYearOpensAtHome keeps a page open over New Year in many time zones. The island,
// the year's goal and the journey begin at midnight there, not a second earlier or later.
func TestNewYearOpensAtHome(t *testing.T) {
	a := newApp(t, "2026-12-30 08:00")
	defer func(before string) {
		if err := day.Use(before); err != nil {
			t.Error(err)
		}
	}(day.Location().String())
	changes, err := store.Watch(a.db)
	if err != nil {
		t.Fatal(err)
	}
	defer changes.Close()
	a.h = unchangedLikeMain(a, changes)
	a.ok("ann", "PUT", "people/1/days/2026-12-29", `{"steps":12000}`)
	a.ok("ann", "PUT", "people/1/exercise-days/2026-12-30/squats", `{"log":{"sets":[10]},"expected":{"sets":[]}}`)
	a.ok("ann", "POST", "people/1/journeys", `{"key":"solo","route":"warsaw-krakow","kind":"solo","from":"2027-01-01","people":[]}`)
	// Someone who only just began: no goal, no sensor, no record.
	a.ok("cleo", "POST", "people", `{"name":"Cleo","colour":"#338ced","step_sensor":"","step_goal":null}`)

	for _, zone := range zones {
		if err := day.Use(zone); err != nil {
			t.Fatal(err)
		}
		midnight := time.Date(2027, 1, 1, 0, 0, 0, 0, day.Location())
		tags := map[string]string{}
		read := func(path string, v any) {
			t.Helper()
			r := httptest.NewRequest("GET", "/api/people/"+path, nil)
			r.RemoteAddr = "172.30.32.2:1234"
			r.Header.Set("X-Remote-User-Id", "ann")
			r.Header.Set("If-None-Match", tags[path])
			w := httptest.NewRecorder()
			a.h.ServeHTTP(w, r)
			if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), v) != nil {
				t.Errorf("%s, %s at %s: %d %s", zone, path, a.now.In(day.Location()), w.Code, w.Body)
			}
			tags[path] = w.Header().Get("ETag")
		}
		for _, x := range []struct {
			at           time.Time
			state, today string
			days, hunts  int
		}{
			{midnight.Add(-time.Second), "waiting", "2026-12-31", 0, 0},
			{midnight, "growing", "2027-01-01", 1, 0},
			{midnight.AddDate(0, 0, 3).Add(-time.Second), "growing", "2027-01-03", 3, 0},
			{midnight.AddDate(0, 0, 3), "growing", "2027-01-04", 4, 1},
		} {
			a.now = x.at
			for _, person := range []string{"1", "2", "3"} {
				var island struct {
					State, Today string
					Year         int
					Days, Hunts  []any
				}
				read(person+"/island", &island)
				if island.State != x.state || island.Today != x.today || island.Year != 2027 || len(island.Days) != x.days || len(island.Hunts) != x.hunts {
					t.Errorf("%s at %s: the island of person %s is %+v", zone, x.at, person, island)
				}
				var progress struct {
					Today string
					Goal  *struct {
						Year    int
						Started bool
					}
				}
				read(person+"/progress", &progress)
				if progress.Today != x.today || (progress.Goal == nil) != (person == "3") ||
					progress.Goal != nil && (progress.Goal.Year != 2027 || progress.Goal.Started != (x.days > 0)) {
					t.Errorf("%s at %s: the progress of person %s is %+v", zone, x.at, person, progress)
				}
			}
			var walks struct{ Journeys []struct{ State string } }
			read("1/journeys", &walks)
			want := "walking"
			if x.days == 0 {
				want = "upcoming"
			}
			if len(walks.Journeys) != 1 || walks.Journeys[0].State != want {
				t.Errorf("%s at %s: the journeys are %+v", zone, x.at, walks)
			}
			a.everyScreen(zone + " " + x.at.String())
		}
	}
}

// TestZoneFollowsHomeAssistant changes the time zone in Home Assistant while the app runs.
func TestZoneFollowsHomeAssistant(t *testing.T) {
	before := day.Location().String()
	defer day.Use(before)
	var zone atomic.Value
	zone.Store("")
	home := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/config" || zone.Load() == "" { // it is still starting
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		fmt.Fprintf(w, `{"time_zone":%q,"version":"2027.1.0"}`, zone.Load())
	}))
	defer home.Close()
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		followZone(ctx, ha.New(home.URL+"/", ""), time.Millisecond)
		close(done)
	}()
	defer func() { stop(); <-done }()

	at := time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC)
	for _, x := range []struct{ zone, follows, date string }{
		{"", before, "2027-01-01"},
		{"America/New_York", "America/New_York", "2026-12-31"},
		{"Mars/Olympus", "America/New_York", "2026-12-31"},
		{"UTC", "UTC", "2027-01-01"},
		{"Pacific/Honolulu", "Pacific/Honolulu", "2026-12-31"},
	} {
		zone.Store(x.zone)
		for end := time.Now().Add(5 * time.Second); day.Location().String() != x.follows && time.Now().Before(end); {
			time.Sleep(time.Millisecond)
		}
		time.Sleep(20 * time.Millisecond) // long enough to be asked again
		if day.Location().String() != x.follows || day.Of(at) != x.date {
			t.Errorf("Home Assistant says %q: the app follows %s", x.zone, day.Location())
		}
	}
}

// unchangedLikeMain wraps the routes as run does, so that an answer from last year could
// be mistaken for a current one here too.
func unchangedLikeMain(a *app, changes *store.Changes) http.Handler {
	inner := a.h
	return ingress.Guard(ingress.SupervisorAddr, unchanged.Skip(changes.Version, func() string { return day.Of(a.now) }, inner))
}
