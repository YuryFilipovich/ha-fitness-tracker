package store

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// released are the migrations that people's databases have already been through. A
// changed one would never run again there, so old and new installations would differ.
// Add a line for a new file, and never change one.
var released = map[string]string{
	"0001_people.sql":            "f796dd3c37ec50cc",
	"0002_metrics.sql":           "5231c0f57cdee015",
	"0003_exercises.sql":         "3fb943c7cce22eab",
	"0004_runs.sql":              "49f0097d9959e95e",
	"0005_household.sql":         "b29439d39264b2dd",
	"0006_entry_indexes.sql":     "de02349cf0063959",
	"0007_exercise_measures.sql": "98db69df99a345d4",
	"0008_own_css.sql":           "d5e4322ad3845877",
	"0009_running_optional.sql":  "697f66036662d2a9",
	"0010_home_assistant.sql":    "4682a0682ffa85d3",
	"0020_weekly_goals.sql":      "5ff60f8f67dd7719",
	"0021_body.sql":              "de778d224f873b33",
	"0022_imports.sql":           "9882009549aac94a",
	"0030_days_off.sql":          "5fb89380093131cd",
	"0040_journeys.sql":          "4382577dd85257a3",
	"0041_own_routes.sql":        "750f5b14a616ccbf",
	"0050_units.sql":             "938e0f233883091f",
	"0060_island.sql":            "a48605281322023c",
	"0070_treasures.sql":         "150635bc4784e3ca",
	"0090_exercise_tags.sql":     "863cecb0755e7498",
	"0100_cycling.sql":           "0e5f0674c0f86460",
	"0110_body_sensors.sql":      "bb02073881c9ef60",
}

func TestReleasedMigrationsStayAsTheyWere(t *testing.T) {
	names, err := fs.Glob(embedded, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	last := ""
	for _, name := range names {
		body, err := fs.ReadFile(embedded, name)
		if err != nil {
			t.Fatal(err)
		}
		name = strings.TrimPrefix(name, "migrations/")
		// Without the ends of lines, which Git may change on Windows.
		sum := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.ReplaceAll(string(body), "\r\n", "\n"))))[:16]
		switch want, ok := released[name]; {
		case !ok:
			t.Errorf("%s is new. Add to the list: %q: %q,", name, name, sum)
		case sum != want:
			t.Errorf("%s was changed after its release", name)
		}
		last = name
	}
	if len(names) != len(released) {
		t.Errorf("%d migrations up to %s, but %d were released", len(names), last, len(released))
	}
}

// examples are rows for every table, in an order in which they can be added.
var examples = []struct{ table, rows string }{
	{"people", `(id, name, colour, step_sensor, ha_user_id) VALUES (1, 'Ann', '#ff7a1a', 'sensor.example_steps', 'ann'), (2, 'Łucja', '#338ced', '', NULL)`},
	{"step_goals", `VALUES (1, 2027, 4000000)`},
	{"daily_metrics", `VALUES (1, '2027-01-01', 9000, NULL, 6.25, 7.5, 430, 0, '2027-01-01T20:00:00Z'), (2, '2027-01-02', NULL, 0, NULL, NULL, NULL, NULL, NULL)`},
	{"sensor_readings", `VALUES (1, 'steps', 'sensor.example_steps', 9000, '2027-01-01', '2027-01-01T20:00:00Z')`},
	{"exercises", `(id, slug, name, unit, hint, position, hidden) VALUES (100, 'own-100', 'Morning yoga', 'seconds', 'Slowly', 9, 1)`},
	{"exercise_entries", `(person_id, exercise_id, date, set_number, amount, created_at) VALUES (1, 1, '2027-01-01', 1, 12, 'x'), (1, 1, '2027-01-01', 2, 10, 'x'), (2, 100, '2027-01-02', NULL, 600, 'x')`},
	{"runs", `VALUES (7, 1, '2027-01-02', 5000, 1500, 150, 'Rain', 'k', 'x')`},
	{"races", `VALUES (3, 1, 'City run', '2027-05-01', 10000, 'k')`},
	{"household_members", `VALUES (1, 'x'), (2, 'x')`},
	{"challenges", `(id, name, mode, measure, target, first_day, last_day, created_by, client_key) VALUES (4, 'March', 'together', 'run_km', 100, '2027-03-01', '2027-03-31', 1, 'k')`},
	{"challenge_people", `VALUES (4, 1, 'accepted'), (4, 2, 'invited')`},
	{"exercise_choices", `VALUES (1, 100, 1, 3), (2, 1, 0, NULL)`},
	{"own_css", `VALUES (1, 'body { color: red }')`},
	{"published_sensors", `VALUES (1, 'ann', 1, 1)`},
	{"reminders", `VALUES (1, 'mobile_app_example_phone', 1, '19:00', 1, '21:00', 0, '2027-01-01', '', '', 'steps', '2027-01-01')`},
	{"weekly_summaries", `VALUES (1, 1, '20:00', '2027-01-04')`},
	{"weekly_goal_people", `VALUES (1)`},
	{"weekly_goals", `VALUES (1, 1, 200)`},
	{"body_people", `VALUES (1, 'ann')`},
	{"body_measurements", `(person_id, ha_user_id, date, weight_g) VALUES (1, 'ann', '2027-01-01', 80500)`},
	{"body_sensors", `VALUES (1, 'ann', 'weight', 'sensor.example_weight', 80500, '2027-01-01T07:00:00Z')`},
	{"imports", `VALUES (5, 1, 'Apple Health', 'x', 'k')`},
	{"import_changes", `VALUES (5, '2027-01-01', 'steps', 9000, NULL, 8000)`},
	{"days_off", `VALUES (1, '2027-01-03', 'sick', 'ann')`},
	{"journey_settings", `VALUES (1, 1, 720), (2, 1, NULL)`},
	{"journeys", `(id, route, kind, first_day, created_by, client_key) VALUES (6, 'warsaw-krakow', 'household', '2027-01-01', 1, 'k')`},
	{"journey_people", `VALUES (6, 1, 'walking'), (6, 2, 'left')`},
	{"journey_walks", `VALUES (6, 1, '2027-01-01', NULL), (6, 2, '2027-01-01', '2027-01-05')`},
	{"journey_routes", `VALUES (8, 'Hills', 5000, '[]', '[]', 1, 'k', x'0102')`},
	{"island_buildings", `VALUES (1, 1, 'windmill')`},
	{"island_treasures", `VALUES (1, '2027-01-04', '2027-01-09', 'deer')`},
	{"exercise_tags", `VALUES (1, '2027-02-01', 'cardio')`},
}

// TestUpdatesKeepEveryRow updates from the database after each migration to the newest,
// with something in every table there was. Each value has to be there afterwards.
func TestUpdatesKeepEveryRow(t *testing.T) {
	all, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	names, err := fs.Glob(all, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for i, newest := range names {
		t.Run(newest, func(t *testing.T) {
			db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "old.db")+"?_pragma=foreign_keys(ON)")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			old := fstest.MapFS{}
			for _, name := range names[:i+1] {
				body, err := fs.ReadFile(all, name)
				if err != nil {
					t.Fatal(err)
				}
				old[name] = &fstest.MapFile{Data: body}
			}
			if err := migrate(db, old); err != nil {
				t.Fatal(err)
			}
			columns := tables(t, db)
			delete(columns, "schema_migrations")
			for _, x := range examples {
				if _, ok := columns[x.table]; !ok {
					continue
				}
				if _, err := db.Exec(`INSERT INTO ` + x.table + ` ` + x.rows); err != nil {
					t.Fatalf("%s: %v", x.table, err)
				}
			}
			before := map[string][]string{}
			for table, list := range columns {
				if before[table] = rowsOf(t, db, table, list); len(before[table]) == 0 {
					t.Errorf("there is no example for the table %s", table)
				}
			}
			if err := migrate(db, all); err != nil {
				t.Fatal(err)
			}
			for table, list := range columns {
				after := strings.Join(rowsOf(t, db, table, list), "\n") + "\n"
				for _, row := range before[table] {
					if !strings.Contains(after, row+"\n") {
						t.Errorf("%s had %s, and now has\n%s", table, row, after)
					}
				}
			}
			var broken int
			var check string
			if err := db.QueryRow(`SELECT (SELECT count(*) FROM pragma_foreign_key_check), (SELECT * FROM pragma_integrity_check)`).Scan(&broken, &check); err != nil || broken != 0 || check != "ok" {
				t.Errorf("%d broken references, %s, %v", broken, check, err)
			}
		})
	}
}

// tables returns the columns of every table.
func tables(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	rows, err := db.Query(`SELECT m.name, group_concat(c.name, ', ') FROM sqlite_schema m, pragma_table_info(m.name) c
		WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%' GROUP BY m.name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	all := map[string]string{}
	for rows.Next() {
		var name, columns string
		if err := rows.Scan(&name, &columns); err != nil {
			t.Fatal(err)
		}
		all[name] = columns
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return all
}

func rowsOf(t *testing.T, db *sql.DB, table, columns string) []string {
	t.Helper()
	var quoted []string
	for _, c := range strings.Split(columns, ", ") {
		quoted = append(quoted, `'`+c+`=' || quote(`+c+`)`)
	}
	rows, err := db.Query(`SELECT ` + strings.Join(quoted, ` || ' ' || `) + ` FROM ` + table)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var all []string
	for rows.Next() {
		var row string
		if err := rows.Scan(&row); err != nil {
			t.Fatal(err)
		}
		all = append(all, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return all
}
