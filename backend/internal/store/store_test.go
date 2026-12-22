package store

import (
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
