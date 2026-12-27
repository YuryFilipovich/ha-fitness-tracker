// Package export hands out everything saved about one person as CSV files.
package export

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/body"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/daysoff"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

var files = []struct{ name, query string }{
	{"days.csv", `SELECT date, steps, distance_km, %s
		CASE WHEN corrected THEN 'yes' ELSE 'no' END AS corrected_by_hand
		FROM daily_totals WHERE person_id = ? ORDER BY date`},
	{"exercises.csv", `SELECT e.date, x.name AS exercise,
		CASE WHEN x.unit = 'kilometres' THEN 'metres' WHEN x.unit = 'weight' THEN 'reps'
		     WHEN x.count_name <> '' THEN x.count_name ELSE x.unit END AS unit,
		e.set_number AS "set", e.amount, e.weight_g / 1000.0 AS weight_kg,
		(SELECT tag FROM exercise_tags t WHERE t.exercise_id = x.id ORDER BY since DESC LIMIT 1) AS type
		FROM exercise_entries e JOIN exercises x ON x.id = e.exercise_id
		WHERE e.person_id = ? ORDER BY e.date, x.position, x.id, e.set_number`},
	{"runs.csv", `SELECT date, distance_m / 1000.0 AS distance_km, seconds, pulse AS average_pulse, note
		FROM runs WHERE person_id = ? ORDER BY date, id`},
	{"races.csv", `SELECT date, name, distance_m / 1000.0 AS distance_km
		FROM races WHERE person_id = ? ORDER BY date, id`},
	{"step_goals.csv", `SELECT year, target FROM step_goals WHERE person_id = ? ORDER BY year`},
	{"weekly_goals.csv", `SELECT x.name AS exercise,
		CASE WHEN x.unit = 'kilometres' THEN 'metres' WHEN x.unit = 'weight' THEN 'kg lifted'
		     WHEN x.count_name <> '' THEN x.count_name ELSE x.unit END AS unit,
		CASE WHEN x.unit = 'weight' THEN g.target / 1000.0 ELSE g.target END AS target
		FROM weekly_goals g JOIN exercises x ON x.id = g.exercise_id WHERE g.person_id = ? ORDER BY x.position, x.id`},
	{"journeys.csv", `SELECT ifnull(r.name, j.route) AS route,
		       CASE WHEN j.race THEN 'race' WHEN j.kind = 'solo' THEN 'alone' ELSE 'together' END AS kind,
		       CASE WHEN j.ride THEN 'bike' ELSE 'foot' END AS "by", w.first_day, w.last_day
		FROM journey_walks w JOIN journeys j ON j.id = w.journey_id
		  LEFT JOIN journey_routes r ON 'own-' || r.id = j.route WHERE w.person_id = ? ORDER BY w.first_day, j.id`},
	{"treasures.csv", `SELECT week, date, find FROM island_treasures WHERE person_id = ? ORDER BY week`},
}

// measurements is only for the login they belong to, see package body.
const measurements = `SELECT date, weight_g / 1000.0 AS weight_kg, waist_mm / 10.0 AS waist_cm, fat_permille / 10.0 AS body_fat_percent
	FROM body_measurements WHERE person_id = ? AND ha_user_id = ? ORDER BY date`

// Register adds GET /api/people/{person}/export, a zip file with one CSV file per
// kind of record.
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time) {
	mux.HandleFunc("GET /api/people/{person}/export", func(w http.ResponseWriter, r *http.Request) {
		person, ok := people.FromPath(w, r, db)
		if !ok {
			return
		}
		var name string
		// Built in memory, so that a failure can still be reported.
		var file bytes.Buffer
		// Sleep is optional: it is left out for someone who never recorded any.
		var sleeps bool
		err := db.QueryRowContext(r.Context(), `SELECT name, sleep_sensor <> '' OR EXISTS (
			SELECT 1 FROM daily_totals WHERE person_id = people.id AND sleep_min IS NOT NULL)
			FROM people WHERE id = ?`, person).Scan(&name, &sleeps)
		sleep := ""
		if sleeps {
			sleep = "sleep_min AS sleep_minutes,"
		}
		archive := zip.NewWriter(&file)
		for _, f := range files {
			if err == nil {
				err = write(r, db, archive, f.name, strings.Replace(f.query, "%s", sleep, 1), now(), person)
			}
		}
		// Anyone in the household can download these files, but not the measurements.
		var owner string
		if err == nil {
			owner, err = body.Owner(r.Context(), db, person)
		}
		if err == nil && owner != "" {
			err = write(r, db, archive, "measurements.csv", measurements, now(), person, owner)
		}
		// Nor why a day was off.
		var login string
		var may bool
		if err == nil {
			login, may, err = daysoff.Viewer(r.Context(), db, person)
		}
		if err == nil {
			err = write(r, db, archive, "days_off.csv", daysoff.Query, now(), person, login, may)
		}
		if err == nil {
			err = archive.Close()
		}
		if err != nil {
			web.ServerError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment",
			map[string]string{"filename": fmt.Sprintf("Fitness %s %s.zip", name, day.Of(now()))}))
		if _, err := file.WriteTo(w); err != nil {
			log.Printf("write export: %v", err)
		}
	})
}

func write(r *http.Request, db *sql.DB, archive *zip.Writer, name, query string, now time.Time, args ...any) error {
	rows, err := db.QueryContext(r.Context(), query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	file, err := archive.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: now})
	if err != nil {
		return err
	}
	// Excel needs this mark to read names with accents correctly.
	if _, err := file.Write([]byte("\uFEFF")); err != nil {
		return err
	}
	out := csv.NewWriter(file)
	if err := out.Write(columns); err != nil {
		return err
	}
	values := make([]sql.NullString, len(columns))
	targets := make([]any, len(columns))
	for i := range values {
		targets[i] = &values[i]
	}
	line := make([]string, len(columns))
	for rows.Next() {
		if err := rows.Scan(targets...); err != nil {
			return err
		}
		for i, v := range values {
			line[i] = v.String // empty for NULL
		}
		if err := out.Write(line); err != nil {
			return err
		}
	}
	out.Flush()
	if err := out.Error(); err != nil {
		return err
	}
	return rows.Err()
}
