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
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/exercises"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/metrics"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/wrapped"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/ui"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8090", "address to listen on")
	date := flag.String("date", "2027-09-02", "the day the demo takes place")
	flag.Parse()
	if err := run(*addr, *date); err != nil {
		log.Fatal(err)
	}
}

type noSensors struct{}

func (noSensors) Sensors(context.Context) ([]ha.State, error)      { return nil, nil }
func (noSensors) Template(context.Context, string) (string, error) { return "", nil }

func run(addr, date string) error {
	start, err := time.ParseInLocation(time.DateOnly, date, day.Location)
	if err != nil {
		return err
	}
	evening := start.Add(19*time.Hour + 30*time.Minute)
	now := func() time.Time { return evening }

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
	metrics.New(db, noSensors{}, now).Register(mux)
	mux.Handle("/", http.FileServerFS(ui.Files()))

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

// fill invents a year for Anna, two weeks for Ben, who has no goal, and nothing for Cleo.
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
	first := time.Date(2026, 12, 20, 12, 0, 0, 0, day.Location)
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
	return tx.Commit()
}
