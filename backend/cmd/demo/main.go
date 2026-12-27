// Demo serves the app with invented people and records, for looking at the
// screens. It never opens an existing database: each run fills a new temporary
// one, which is deleted at the end. It is not part of the released app.
//
//	go run ./cmd/demo -date 2027-09-02
//
// Then open http://127.0.0.1:8090. Build the screens first (npm run build).
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/badges"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/body"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/daysoff"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/exercises"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/export"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/goals"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/home"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/household"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/imports"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/island"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/journey"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/metrics"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/running"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/styles"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/wrapped"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/ui"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8090", "address to listen on")
	date := flag.String("date", "2027-09-02", "the day the demo takes place")
	islands := flag.Bool("islands", false, "three people with very different islands instead")
	clock := flag.Bool("clock", false, "POST /clock?at=2027-09-03T00:01 moves the time, for tests")
	zone := flag.String("zone", "Europe/Warsaw", "the time zone of the home")
	flag.Parse()
	if err := day.Use(*zone); err != nil {
		log.Fatal(err)
	}
	people := fill
	if *islands {
		people = fillIslands
	}
	if err := run(*addr, *date, *clock, people); err != nil {
		log.Fatal(err)
	}
}

type noSensors struct{}

func (noSensors) Sensors(context.Context) ([]ha.State, error)      { return nil, nil }
func (noSensors) Template(context.Context, string) (string, error) { return "", nil }

// noHome takes sensors and reminders and does nothing with them.
type noHome struct{}

func (noHome) SetState(context.Context, string, string, map[string]any) error { return nil }
func (noHome) RemoveState(context.Context, string) error                      { return nil }
func (noHome) Phones(context.Context) ([]string, error) {
	return []string{"mobile_app_annas_iphone", "mobile_app_example_tablet"}, nil
}
func (noHome) Notify(context.Context, string, ha.Notification) error { return nil }
func (noHome) Clear(context.Context, string, string) error           { return nil }

func run(addr, date string, clock bool, fill func(*sql.DB, time.Time) error) error {
	start, err := time.ParseInLocation(time.DateOnly, date, day.Location())
	if err != nil {
		return err
	}
	evening := start.Add(19*time.Hour + 30*time.Minute)
	var at atomic.Pointer[time.Time]
	at.Store(&evening)
	now := func() time.Time { return *at.Load() }

	dir, err := os.MkdirTemp("", "fitness-demo-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	db, err := store.Open(filepath.Join(dir, "demo.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	if err := fill(db, evening); err != nil {
		return err
	}

	mux := http.NewServeMux()
	people.Register(mux, db, noSensors{}, now)
	exercises.Register(mux, db, now)
	progress.Register(mux, db, now)
	wrapped.Register(mux, db, now)
	running.Register(mux, db, now)
	household.Register(mux, db, now)
	badges.Register(mux, db, now)
	export.Register(mux, db, now)
	goals.Register(mux, db, now)
	journey.Register(mux, db, now, journey.NewServices("", ""))
	island.Register(mux, db, now)
	body.New(db, noSensors{}, now).Register(mux)
	daysoff.Register(mux, db, now)
	imports.Register(mux, db, now)
	styles.Register(mux, db, true)
	metrics.New(db, noSensors{}, now).Register(mux)
	home.New(db, noHome{}, now).Register(mux)
	mux.Handle("/", http.FileServerFS(ui.Files()))
	if clock {
		mux.HandleFunc("POST /clock", func(w http.ResponseWriter, r *http.Request) {
			t, err := time.ParseInLocation("2006-01-02T15:04", r.FormValue("at"), day.Location())
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			at.Store(&t)
		})
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	srv := &http.Server{Addr: addr, Handler: ingress.Guard(netip.MustParseAddr("127.0.0.1"), mux)}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	log.Printf("Demo with invented data for %s: http://%s", date, addr)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}

// fill invents a year with runs for Anna, two weeks for Ben, who has no goal, and
// nothing for Cleo. Anna and Ben take part in the comparison, Cleo does not.
func fill(db *sql.DB, now time.Time) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`
		INSERT INTO people (id, name, colour, step_sensor, sleep_sensor) VALUES
			(1, 'Anna', '#ff7a1a', 'sensor.example_steps', 'sensor.example_sleep'), (2, 'Ben', '#338ced', '', ''), (3, 'Cleo', '#00a888', '', '');
		INSERT INTO step_goals VALUES (1, 2027, 5000000)`); err != nil {
		return err
	}
	rnd := rand.New(rand.NewPCG(2027, 1)) // the same data on every run
	first := time.Date(2026, 12, 20, 12, 0, 0, 0, day.Location())
	for i, t := 0, first; !t.After(now); i, t = i+1, t.AddDate(0, 0, 1) {
		date := day.Of(t)
		left := int(now.Sub(t).Hours() / 24)
		for person := 1; person <= 2; person++ {
			if person == 2 && left > 14 {
				continue
			}
			steps := 14800 + rnd.NormFloat64()*2600 + float64(i%60)*18
			if t.Weekday() == time.Sunday {
				steps -= 3800
			}
			if rnd.IntN(25) == 0 {
				steps += 9000
			}
			if left < 9 {
				steps = 13900 + rnd.Float64()*4500
			}
			if left == 0 {
				steps = 10460
			}
			steps = max(steps, 2400)
			if _, err := tx.Exec(`INSERT INTO daily_metrics (person_id, date, steps_auto, distance_km_auto, sleep_min_auto, last_sync)
				VALUES (?, ?, ?, ?, ?, ?)`, person, date, int(steps), float64(int(steps*0.0072))/10,
				int(435+rnd.NormFloat64()*38), now.UTC().Add(-6*time.Minute).Format(time.RFC3339)); err != nil {
				return err
			}
			for exercise := 1; exercise <= 8; exercise++ {
				// About every other day, in every ninth week not at all.
				if (i/7)%9 == 5 && left > 9 || (i+exercise)%2 == 0 || rnd.IntN(5) == 0 {
					continue
				}
				if left == 0 && exercise > 4 {
					continue
				}
				amount := 10 + i/25 + rnd.IntN(4)
				if exercise == 3 || exercise == 4 || exercise == 8 {
					amount = 40 + i/5 + rnd.IntN(20)
				}
				for set := 1; set <= 3; set++ {
					if _, err := tx.Exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at)
						VALUES (?, ?, ?, ?, ?, '')`, person, exercise, date, set, amount-set+1); err != nil {
						return fmt.Errorf("%s: %w", date, err)
					}
				}
			}
		}
	}
	if _, err := tx.Exec(`INSERT INTO sensor_readings VALUES (1, 'steps', 'sensor.example_steps', 10460, ?, ?)`,
		day.Of(now), now.UTC().Add(-6*time.Minute).Format(time.RFC3339)); err != nil {
		return err
	}
	if err := fillRuns(tx, first, now); err != nil {
		return err
	}
	if err := fillOwn(tx, now); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		INSERT INTO published_sensors VALUES (1, 'anna', 1, 0);
		INSERT INTO reminders (person_id, phone, steps, steps_at, streak, streak_at, summary)
			VALUES (1, 'mobile_app_annas_iphone', 1, '19:00', 1, '21:00', 1);
		INSERT INTO weekly_summaries (person_id, wanted, ready_at) VALUES (1, 1, '19:00')`); err != nil {
		return err
	}
	from := func(days int) string { return day.Of(now.AddDate(0, 0, days)) }
	// Anna was ill a month ago and goes on holiday next week.
	for ago := 32; ago >= 28; ago-- {
		if _, err := tx.Exec(`INSERT INTO days_off VALUES (1, ?, 'sick', '')`, from(-ago)); err != nil {
			return err
		}
	}
	for ahead := 8; ahead <= 14; ahead++ {
		if _, err := tx.Exec(`INSERT INTO days_off VALUES (1, ?, 'holiday', '')`, from(ahead)); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`
		INSERT INTO household_members VALUES (1, ''), (2, '');
		INSERT INTO challenges (id, name, mode, measure, target, first_day, last_day, created_by, client_key) VALUES
			(1, 'Who beats their usual week?', 'versus', 'usual', NULL, ?1, ?2, 1, 'a'),
			(2, '300,000 steps together', 'together', 'steps', 300000, ?3, ?4, 1, 'b'),
			(3, 'Most kilometres run', 'versus', 'run_km', NULL, ?5, ?6, 2, 'c'),
			(4, 'Exercise every day', 'versus', 'exercise_days', NULL, ?7, ?8, 2, 'd');
		INSERT INTO challenge_people VALUES (1, 1, 'accepted'), (1, 2, 'accepted'), (2, 1, 'accepted'), (2, 2, 'accepted'),
			(3, 1, 'accepted'), (3, 2, 'accepted'), (4, 1, 'invited'), (4, 2, 'accepted')`,
		from(-4), from(2), from(-9), from(5), from(-13), from(-3), from(1), from(7)); err != nil {
		return err
	}
	// Anna walks across Europe since New Year, and through Poland with Ben.
	if _, err := tx.Exec(`
		INSERT INTO journey_settings VALUES (1, 1, NULL), (2, 1, NULL);
		INSERT INTO journeys (id, route, kind, first_day, created_by, client_key) VALUES (1, 'warsaw-lisbon', 'solo', ?1, 1, 'a'), (2, 'warsaw-krakow', 'household', ?2, 2, 'b'),
			(3, 'krakow-zakopane', 'solo', '2026-12-20', 1, 'c');
		INSERT INTO journey_people VALUES (1, 1, 'walking'), (2, 1, 'walking'), (2, 2, 'walking'), (3, 1, 'walking');
		INSERT INTO journey_walks VALUES (1, 1, ?1, NULL), (2, 1, ?2, NULL), (2, 2, ?2, NULL), (3, 1, '2026-12-20', NULL)`,
		"2027-01-01", from(-13)); err != nil {
		return err
	}
	return tx.Commit()
}

// fillOwn gives Anna three exercises of her own, one for each other way to measure.
// Ben can turn them on.
func fillOwn(tx *sql.Tx, now time.Time) error {
	if _, err := tx.Exec(`
		INSERT INTO exercises (id, slug, name, unit, count_name, hidden, position) VALUES
			(9, 'own-9', 'Bench press', 'weight', '', 1, 9), (10, 'own-10', 'Cycling', 'kilometres', '', 1, 10),
			(11, 'own-11', 'Swimming', 'reps', 'laps', 1, 11);
		INSERT INTO exercise_tags (exercise_id, tag) VALUES (9, 'strength'), (10, 'cardio'), (11, 'cardio');
		INSERT INTO exercise_choices (person_id, exercise_id, shown) VALUES (1, 9, 1), (1, 10, 1), (1, 11, 1)`); err != nil {
		return err
	}
	add := func(ago, exercise int, set any, amount int, grams any) error {
		_, err := tx.Exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, weight_g, created_at)
			VALUES (1, ?, ?, ?, ?, ?, '')`, exercise, day.Of(now.AddDate(0, 0, -ago)), set, amount, grams)
		return err
	}
	for week := range 20 {
		heaviest := 50_000 - week/2*2_500
		if err := errors.Join(
			add(week*7+1, 9, 1, 10, heaviest-10_000), add(week*7+1, 9, 2, 8, heaviest-5_000), add(week*7+1, 9, 3, 5, heaviest),
			add(week*7+3, 10, nil, 24_600-week*700, nil),
			add(week*7+5, 11, nil, 40-week, nil)); err != nil {
			return err
		}
	}
	return nil
}

// fillRuns lets Anna run three times a week, longer and faster over the year, and
// Ben four times in all.
func fillRuns(tx *sql.Tx, first, now time.Time) error {
	rnd := rand.New(rand.NewPCG(2027, 2))
	n := 0
	add := func(person int, date time.Time, km, pace float64, note string) error {
		n++
		_, err := tx.Exec(`INSERT INTO runs (person_id, date, distance_m, seconds, pulse, note, client_key, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, '')`, person, day.Of(date), int(km*100)*10, int(km*pace), 146+rnd.IntN(16), note, fmt.Sprint(n))
		return err
	}
	for i, t := 0, first; !t.After(now); i, t = i+1, t.AddDate(0, 0, 1) {
		progress := min(1, float64(i)/250)
		km, note := 0.0, ""
		switch t.Weekday() {
		case time.Tuesday:
			km = 4 + 4*progress + rnd.Float64()
		case time.Thursday:
			km = 5 + 4*progress + rnd.Float64()*1.5
		case time.Sunday:
			km, note = 6+12*progress+rnd.Float64()*2, "Long run"
		}
		if km == 0 || (i/7)%9 == 5 || rnd.IntN(8) == 0 {
			continue
		}
		if day.Of(t) == "2027-09-26" {
			km, note = 21.1, "Race"
		}
		if err := add(1, t, km, 385-45*progress+rnd.NormFloat64()*9, note); err != nil {
			return err
		}
	}
	for _, ago := range []int{2, 5, 8, 12} {
		if err := add(2, now.AddDate(0, 0, -ago), 3+rnd.Float64()*3, 360+rnd.NormFloat64()*10, ""); err != nil {
			return err
		}
	}
	_, err := tx.Exec(`INSERT INTO races (person_id, name, date, distance_m, client_key) VALUES
		(1, 'City Half Marathon', '2027-09-26', 21098, 'a'), (1, 'Spring Marathon', '2028-04-09', 42195, 'b')`)
	return err
}
