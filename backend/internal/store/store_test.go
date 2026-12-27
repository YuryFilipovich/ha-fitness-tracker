package store

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestReopenKeepsDataAndForeignKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a b.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO people (name, colour) VALUES ('Test', '#ff7a1a')`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if db, err = Open(path); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM people`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("people after reopening = %d, %v", n, err)
	}
	if _, err := db.Exec(`INSERT INTO step_goals (person_id, year, target) VALUES (99, 2027, 1)`); err == nil {
		t.Fatal("a goal for a missing person was accepted")
	}
}

func TestFailedMigrationLeavesNothingBehind(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	bad := fstest.MapFS{"9000_bad.sql": {Data: []byte(`CREATE TABLE half (id INTEGER); SELECT * FROM missing;`)}}
	if err := migrate(db, bad); err == nil {
		t.Fatal("expected an error")
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE name = 'half'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("half-applied table left behind: %d, %v", n, err)
	}
}

func TestDuplicateNumbersAreRefused(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	dup := fstest.MapFS{"9000_a.sql": {Data: []byte(`SELECT 1;`)}, "9000_b.sql": {Data: []byte(`SELECT 1;`)}}
	if err := migrate(db, dup); err == nil {
		t.Fatal("expected an error")
	}
}

// The database of version 0.4 has two measures and one list for everyone.
func TestExerciseMeasuresKeepOldRecords(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "old.db")+"?_pragma=foreign_keys(ON)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	all, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	names, _ := fs.Glob(all, "*.sql")
	for _, name := range names {
		if name < "0007" {
			body, err := fs.ReadFile(all, name)
			if err != nil {
				t.Fatal(err)
			}
			old[name] = &fstest.MapFile{Data: body}
		}
	}
	if err := migrate(db, old); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'Test', '#ff7a1a');
		UPDATE exercises SET hidden = 1, position = 20 WHERE id = 2;
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES
			(1, 1, '2027-01-01', 1, 12, 'x'), (1, 2, '2027-01-01', NULL, 40, 'x'), (1, 3, '2027-01-01', 1, 90, 'x')`); err != nil {
		t.Fatal(err)
	}
	read := func() (got string) {
		t.Helper()
		if err := db.QueryRow(`SELECT
			(SELECT group_concat(concat_ws(',', id, slug, name, unit, hint, position, hidden), ';') FROM (SELECT * FROM exercises ORDER BY id)) || '|' ||
			(SELECT group_concat(concat_ws(',', id, person_id, exercise_id, date, ifnull(set_number, 'total'), amount, created_at), ';') FROM (SELECT * FROM exercise_entries ORDER BY id))`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	before := read()
	if err := migrate(db, all); err != nil {
		t.Fatal(err)
	}
	if after := read(); after != before {
		t.Errorf("before %s\nafter  %s", before, after)
	}
	if _, err := db.Exec(`UPDATE exercises SET unit = 'weight' WHERE id = 5`); err != nil {
		t.Error(err)
	}
	if _, err := db.Exec(`UPDATE exercises SET unit = 'miles' WHERE id = 5`); err == nil {
		t.Error("an unknown measure was accepted")
	}
	var broken int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_foreign_key_check`).Scan(&broken); err != nil || broken != 0 {
		t.Errorf("%d broken references, %v", broken, err)
	}
}

// Everyone from before the island gets one, with a coast of their own.
func TestIslandForOldPeople(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "old.db")+"?_pragma=foreign_keys(ON)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	all, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	names, _ := fs.Glob(all, "*.sql")
	for _, name := range names {
		if name < "0060" {
			body, err := fs.ReadFile(all, name)
			if err != nil {
				t.Fatal(err)
			}
			old[name] = &fstest.MapFile{Data: body}
		}
	}
	if err := migrate(db, old); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'Ann', '#ff7a1a'), (2, 'Bob', '#ff7a1a');
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES (1, 1, '2026-12-22', 1, 12, 'x')`); err != nil {
		t.Fatal(err)
	}
	if err := migrate(db, all); err != nil {
		t.Fatal(err)
	}
	var on, seeds, entries int
	if err := db.QueryRow(`SELECT sum(island), count(DISTINCT nullif(island_seed, 0)), (SELECT sum(amount) FROM exercise_entries) FROM people`).Scan(&on, &seeds, &entries); err != nil {
		t.Fatal(err)
	}
	if on != 2 || seeds != 2 || entries != 12 {
		t.Errorf("%d islands, %d different seeds, %d repetitions", on, seeds, entries)
	}
	if _, err := db.Exec(`INSERT INTO island_buildings VALUES (1, 1, 'windmill'); DELETE FROM exercise_entries; DELETE FROM people WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := db.QueryRow(`SELECT count(*) FROM island_buildings`).Scan(&left); err != nil || left != 0 {
		t.Errorf("%d buildings of nobody, %v", left, err)
	}
}

// The exercises that people added before there were types get one from their name and measure.
func TestExercisesGetAType(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "old.db")+"?_pragma=foreign_keys(ON)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	all, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	names, _ := fs.Glob(all, "*.sql")
	for _, name := range names {
		if name < "0090" {
			body, err := fs.ReadFile(all, name)
			if err != nil {
				t.Fatal(err)
			}
			old[name] = &fstest.MapFile{Data: body}
		}
	}
	if err := migrate(db, old); err != nil {
		t.Fatal(err)
	}
	// The same examples are in log.test.ts.
	own := []struct{ name, unit, counted, want string }{
		{"Bench press", "weight", "", "strength"}, {"Barbell row", "weight", "", "strength"}, {"Weighted plank", "weight", "", "strength"},
		{"Pull-ups", "reps", "", "strength"}, {"Dead hang", "seconds", "", "strength"}, {"Sit-ups", "reps", "", "core"},
		{"Reverse crunch", "reps", "", "core"}, {"Mountain climbers", "reps", "", "core"}, {"Cycling", "kilometres", "", "cardio"},
		{"Pool", "reps", "laps", "cardio"}, {"Sledge", "metres", "", "cardio"}, {"Jump rope", "seconds", "", "cardio"},
		{"Morning YOGA", "seconds", "", "stretch"}, {"Balance board", "reps", "", "stretch"}, {"Przysiady", "reps", "", "strength"},
	}
	for i, x := range own {
		if _, err := db.Exec(`INSERT INTO exercises (id, slug, name, unit, count_name, position) VALUES (?1, 'own-' || ?1, ?2, ?3, ?4, ?1)`, 9+i, x.name, x.unit, x.counted); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO exercises (id, slug, name, unit, position) VALUES (90, 'a', 'E-bike', 'metres', 90),
		(91, 'b', 'Indoor cycling', 'kilometres', 91), (92, 'c', 'Cycling class', 'seconds', 92), (93, 'd', 'Motorbike', 'kilometres', 93)`); err != nil {
		t.Fatal(err)
	}
	if err := migrate(db, all); err != nil {
		t.Fatal(err)
	}
	// Of these, only those that are cycled for a distance count for journeys by bike.
	var ridden string
	if err := db.QueryRow(`SELECT group_concat(name) FROM exercises WHERE ride`).Scan(&ridden); err != nil || ridden != "Cycling,E-bike,Indoor cycling" {
		t.Errorf("rides are %q, %v", ridden, err)
	}
	for i, x := range own {
		var tag string
		if err := db.QueryRow(`SELECT tag FROM exercise_tags WHERE exercise_id = ? AND since = ''`, 9+i).Scan(&tag); err != nil || tag != x.want {
			t.Errorf("%s is %s, want %s, %v", x.name, tag, x.want, err)
		}
	}
	var without int
	if err := db.QueryRow(`SELECT count(*) FROM exercises WHERE id NOT IN (SELECT exercise_id FROM exercise_tags)`).Scan(&without); err != nil || without != 0 {
		t.Errorf("%d without a type, %v", without, err)
	}
}
