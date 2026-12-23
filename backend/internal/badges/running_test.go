package badges

import (
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

func TestRunningBadgesAreOptional(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff');
		INSERT INTO runs (person_id, date, distance_m, seconds, client_key, created_at) VALUES (1, '2027-01-01', 5000, 1800, 'a', '')`); err != nil {
		t.Fatal(err)
	}
	get := func() map[string]float64 {
		list, err := load(httptest.NewRequest("GET", "/", nil), db, 1, "2027-01-01", families)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]float64{}
		for _, b := range list {
			out[b.ID] = b.Value
		}
		return out
	}
	if got := get(); len(got) != len(families) || got["run_total"] != 5000 {
		t.Errorf("with running: %v", got)
	}
	if _, err := db.Exec(`UPDATE people SET running = 0`); err != nil {
		t.Fatal(err)
	}
	// The saved run still makes an active day.
	if got := get(); len(got) != len(families)-2 || got["exercise_days"] != 1 || got["streak"] != 1 {
		t.Errorf("without running: %v", got)
	}
}
