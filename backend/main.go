// Fitness Tracker is a Home Assistant app that serves its API and screens.
package main

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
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
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/unchanged"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/wrapped"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/ui"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Home Assistant passes its own time zone to every app when it starts. followZone
	// asks for it later, so one that cannot be read is no reason to stay closed.
	if tz := os.Getenv("TZ"); tz != "" {
		if err := day.Use(tz); err != nil {
			log.Printf("the time zone at start-up is not known: %v", err)
		}
	}
	_, docker := os.LookupEnv("FITNESS_SECRET")
	if !docker { // there Home Assistant is asked first, see waitForZone
		log.Printf("Days follow the time zone %s", day.Location())
	}

	// The defaults are the real values of a Home Assistant app. The variables exist for
	// development and for Home Assistant in Docker (docker/README.md).
	guard, err := guardFromEnv()
	if err != nil {
		return err
	}
	db, err := store.Open(env("FITNESS_DB", "/data/fitness.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	changes, err := store.Watch(db)
	if err != nil {
		return err
	}
	defer changes.Close()
	client := ha.New(env("FITNESS_HA_URL", ha.DefaultURL), env("FITNESS_HA_TOKEN", os.Getenv("SUPERVISOR_TOKEN")))
	client.Page = os.Getenv("FITNESS_PAGE")
	if docker {
		if err := waitForZone(ctx, client, 5*time.Second); err != nil {
			return nil // stopped while waiting
		}
	}

	mux, readings, measurements, home := routes(db, client, time.Now, env("FITNESS_OPTIONS", "/data/options.json"))
	mux.Handle("/", static(ui.Files()))

	today := func() string { return day.Of(time.Now()) }
	srv := &http.Server{
		Addr:              env("FITNESS_LISTEN", ":8099"),
		Handler:           guard(unchanged.Skip(changes.Version, today, mux)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	// The database may only be closed once these have stopped.
	var workers sync.WaitGroup
	defer workers.Wait()
	workers.Go(func() { followZone(ctx, client, 5*time.Minute) })
	workers.Go(func() { readings.Run(ctx) })
	workers.Go(func() { measurements.Run(ctx) })
	workers.Go(func() { home.Run(ctx) })

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Printf("Fitness Tracker is listening on %s", srv.Addr)

	select {
	case err := <-failed:
		stop()
		return err
	case <-ctx.Done():
	}
	// Home Assistant allows 10 seconds, also before a backup.
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	log.Print("Fitness Tracker stopped")
	return nil
}

// guardFromEnv chooses how the app recognises Home Assistant: by the address of the
// Supervisor or, for Home Assistant in Docker, by a secret.
func guardFromEnv() (func(http.Handler) http.Handler, error) {
	if secret, set := os.LookupEnv("FITNESS_SECRET"); set {
		if len(secret) < 32 {
			return nil, errors.New("FITNESS_SECRET needs at least 32 characters")
		}
		if os.Getenv("FITNESS_HA_URL") == "" || os.Getenv("FITNESS_HA_TOKEN") == "" {
			return nil, errors.New("FITNESS_SECRET also needs FITNESS_HA_URL and FITNESS_HA_TOKEN")
		}
		return func(next http.Handler) http.Handler { return ingress.GuardSecret(secret, next) }, nil
	}
	allowed, err := netip.ParseAddr(env("FITNESS_ALLOWED_ADDR", ingress.SupervisorAddr.String()))
	if err != nil {
		return nil, err
	}
	return func(next http.Handler) http.Handler { return ingress.Guard(allowed, next) }, nil
}

// waitForZone waits until Home Assistant tells its time zone. In Docker nobody else does,
// and after a restart of the computer the app is often ready first. Going on without it
// would put steps and exercises on the wrong day.
func waitForZone(ctx context.Context, client *ha.Client, every time.Duration) error {
	last := ""
	for {
		zone, err := client.TimeZone(ctx)
		if err == nil {
			err = day.Use(zone)
		}
		if err == nil {
			log.Printf("Home Assistant answers. Days follow the time zone %s", zone)
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if text := err.Error(); text != last {
			last = text
			log.Printf("waiting for Home Assistant, check FITNESS_HA_URL and FITNESS_HA_TOKEN if this stays: %v", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(every):
		}
	}
}

// followZone keeps the days in the time zone that is set in Home Assistant. The one from
// start-up can be out of date: it stays the same until the app is started again, and
// the Supervisor does not take over a change to UTC. As long as Home Assistant does not
// answer, for example while it starts, the last one stays.
func followZone(ctx context.Context, client *ha.Client, every time.Duration) {
	unknown := ""
	for {
		zone, err := client.TimeZone(ctx)
		if err == nil && zone != day.Location().String() && zone != unknown {
			if err := day.Use(zone); err != nil {
				unknown = zone
				log.Printf("the time zone of Home Assistant is not known: %v", err)
			} else {
				log.Printf("Days now follow the time zone %s", zone)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

// routes adds the whole API. The tests use it too, so that they see what the app serves.
func routes(db *sql.DB, client *ha.Client, now func() time.Time, options string) (*http.ServeMux, *metrics.Service, *body.Service, *home.Service) {
	mux := http.NewServeMux()
	people.Register(mux, db, client, now)
	exercises.Register(mux, db, now)
	progress.Register(mux, db, now)
	wrapped.Register(mux, db, now)
	running.Register(mux, db, now)
	household.Register(mux, db, now)
	badges.Register(mux, db, now)
	export.Register(mux, db, now)
	goals.Register(mux, db, now)
	journey.Register(mux, db, now, journey.ServicesFromOptions(options))
	island.Register(mux, db, now)
	body := body.New(db, client, now)
	body.Register(mux)
	daysoff.Register(mux, db, now)
	imports.Register(mux, db, now)
	styles.Register(mux, db, styles.Allowed(options))
	readings := metrics.New(db, client, now)
	readings.Register(mux)
	home := home.New(db, client, now)
	home.Register(mux)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		web.Error(w, http.StatusNotFound, "Not found.")
	})
	return mux, readings, body, home
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

// static serves the screens. Files under assets/ have a hash in their name, so
// phones may keep them; the page itself is checked every time, so an update
// shows at once.
func static(files fs.FS) http.Handler {
	server := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		server.ServeHTTP(w, r)
	})
}
