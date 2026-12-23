package badges

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

func TestDaysOffPauseTheStreakBadge(t *testing.T) {
	steps := int64(10)
	hit := progress.Day{Steps: &steps, StepTarget: 10}
	days := []progress.Day{hit, hit, {Off: true}, {Off: true}, hit, {}, hit}
	for i := range days {
		days[i].Date = fmt.Sprintf("2027-03-0%d", i+1)
	}
	for _, b := range find(days, "2027-03-07", nil, nil, nil, families) {
		if b.ID == "streak" && (b.Value != 3 || b.Steps[0].Date == nil || *b.Steps[0].Date != "2027-03-05") {
			t.Errorf("%+v", b)
		}
	}
}

// 13.1 and 26.2 miles are a little shorter than the races in metres.
func TestRacesTypedInMiles(t *testing.T) {
	for metres, want := range map[int64]int{21_081: 3, 21_082: 4, 42_164: 6} { // records are whole metres
		date := "2027-03-01"
		for _, b := range find([]progress.Day{{Date: date}}, date, nil, nil, map[string]int64{date: metres}, familiesIn(true)) {
			reached := 0
			for _, s := range b.Steps {
				if s.Date != nil {
					reached++
				}
			}
			if b.ID == "run_longest" && reached != want {
				t.Errorf("%d m: %d badges, want %d", metres, reached, want)
			}
		}
	}
}

func TestBadges(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
		INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff'), (2, 'B', '#ffffff');
		INSERT INTO daily_metrics (person_id, date, steps_auto) VALUES
			(1, '2027-01-01', 60000), (1, '2027-01-03', 40000), (1, '2027-01-04', 9000);
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES
			(1, 1, '2027-01-02', 1, 300, ''), (1, 1, '2027-01-03', 1, 200, ''), -- push-ups
			(1, 3, '2027-01-03', 1, 599, '');                                    -- plank
		INSERT INTO exercises (id, slug, name, unit, count_name, position) VALUES
			(20, 'bench', 'Bench press', 'weight', '', 20), (21, 'bike', 'Cycling', 'kilometres', '', 21), (22, 'pool', 'Pool', 'reps', 'laps', 22);
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, weight_g, created_at) VALUES
			(1, 20, '2027-01-03', 1, 7, 60000, ''), (1, 21, '2027-01-03', NULL, 90000, NULL, ''), (1, 22, '2027-01-03', NULL, 900, NULL, '');
		INSERT INTO runs (person_id, date, distance_m, seconds, client_key, created_at) VALUES
			(1, '2027-01-01', 3000, 1200, 'a', ''), (1, '2027-01-01', 3000, 1200, 'b', '')`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, db, func() time.Time { return time.Date(2027, 1, 4, 8, 0, 0, 0, time.UTC) })
	get := func(person string, query ...string) map[string]Badge {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/people/"+person+"/badges"+strings.Join(query, ""), nil))
		var list []Badge
		if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
			t.Fatal(err, rec.Body)
		}
		out := map[string]Badge{}
		for _, b := range list {
			out[b.ID] = b
		}
		return out
	}
	got := get("1")
	for id, want := range map[string]struct {
		value float64
		first string // date of the lowest milestone
	}{
		"steps_total":   {109000, "2027-01-03"},
		"steps_day":     {60000, "2027-01-01"},
		"streak":        {3, "2027-01-03"}, // a run and two days of exercises; today is not over
		"exercise_days": {3, "2027-01-01"},
		"reps_total":    {507, "2027-01-03"}, // with the 7 at the bench, without laps and metres
		"hold_total":    {599, ""},
		"run_total":     {6000, "2027-01-01"},
		"run_longest":   {3000, ""}, // two short runs are not one long run
	} {
		b := got[id]
		first := ""
		if b.Steps[0].Date != nil {
			first = *b.Steps[0].Date
		}
		if b.Value != want.value || first != want.first {
			t.Errorf("%s: %v on %q, want %+v", id, b.Value, first, want)
		}
	}
	// Round numbers in miles too, and the 6 km are more than 3 miles.
	if b := get("1", "?distance=mi")["run_total"]; b.Steps[0].Date == nil || b.Steps[1].At != 15*1609.344 || b.Value != 6000 {
		t.Errorf("in miles: %+v", b)
	}
	for id, b := range get("2") {
		if b.Value != 0 || b.Steps[0].Date != nil {
			t.Errorf("%s without records: %+v", id, b)
		}
	}
}
