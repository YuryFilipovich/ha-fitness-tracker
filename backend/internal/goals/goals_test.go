package goals

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

func TestMonday(t *testing.T) {
	for date, want := range map[string]string{
		"2027-03-01": "2027-03-01", "2027-03-07": "2027-03-01", "2027-03-08": "2027-03-08", "2027-01-01": "2026-12-28",
	} {
		if got := day.Monday(date); got != want {
			t.Errorf("%s: %s", date, got)
		}
	}
}

func TestWeeklyGoals(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// 3 March 2027 is a Wednesday.
	if _, err := db.Exec(`
		INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff'), (2, 'B', '#ffffff');
		INSERT INTO exercises (id, slug, name, unit, count_name, hidden, position) VALUES
			(20, 'bench', 'Bench press', 'weight', '', 1, 20), (21, 'bike', 'Cycling', 'kilometres', '', 1, 21);
		INSERT INTO exercise_choices (person_id, exercise_id, shown, position) VALUES (1, 20, 1, 0), (1, 21, 1, 30);
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, weight_g, created_at) VALUES
			(1, 1, '2027-02-28', 1, 500, NULL, ''), (1, 1, '2027-03-01', 1, 20, NULL, ''), (1, 1, '2027-03-01', 2, 15, NULL, ''),
			(1, 1, '2027-03-03', NULL, 40, NULL, ''), (2, 1, '2027-03-02', 1, 99, NULL, ''),
			(1, 3, '2027-03-02', 1, 90, NULL, ''),
			(1, 20, '2027-03-02', 1, 8, 60000, ''), (1, 20, '2027-03-02', 2, 5, 65000, ''),
			(1, 21, '2027-03-02', NULL, 12400, NULL, '')`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, db, func() time.Time { return time.Date(2027, 3, 3, 12, 0, 0, 0, time.UTC) })
	call := func(method, path, body string) (int, string) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, "/api/people/"+path, strings.NewReader(body)))
		return w.Code, w.Body.String()
	}

	if _, body := call("GET", "1/weekly-goals", ""); !strings.Contains(body, `"on":false,"from":"2027-03-01","date":"2027-03-03","goals":[]`) {
		t.Error(body)
	}
	for _, c := range []struct {
		path, body string
		want       int
	}{
		{"1/weekly-goals/1", `{"target":200}`, 200}, {"1/weekly-goals/3", `{"target":600}`, 200},
		{"1/weekly-goals/20", `{"target":2000000}`, 200}, {"1/weekly-goals/21", `{"target":50000}`, 200},
		{"1/weekly-goals/1", `{"target":0}`, 400}, {"1/weekly-goals/3", `{"target":700000}`, 400},
		{"1/weekly-goals/99", `{"target":5}`, 404}, {"9/weekly-goals/1", `{"target":5}`, 404}, {"1/weekly-goals", `{}`, 400},
	} {
		if code, body := call("PUT", c.path, c.body); code != c.want {
			t.Errorf("%s %s: %d %s", c.path, c.body, code, body)
		}
	}
	if goals, err := Week(context.Background(), db, 1, "2027-03-03"); err != nil || len(goals) != 0 {
		t.Errorf("goals while switched off: %v %v", goals, err)
	}
	call("PUT", "1/weekly-goals", `{"on":true}`)
	call("PUT", "1/weekly-goals", `{"on":true}`)
	check := func(date string, want map[string]int64) {
		t.Helper()
		goals, err := Week(context.Background(), db, 1, date)
		if err != nil || len(goals) != len(want) {
			t.Fatalf("%v %v", goals, err)
		}
		for _, g := range goals {
			if g.Done != want[g.Slug] {
				t.Errorf("%s %s: %d", date, g.Slug, g.Done)
			}
		}
	}
	check("2027-03-03", map[string]int64{"push-ups": 75, "plank": 90, "bench": 805_000, "bike": 12_400})
	check("2027-03-01", map[string]int64{"push-ups": 35, "plank": 0, "bench": 0, "bike": 0})
	check("2027-02-28", map[string]int64{"push-ups": 500, "plank": 0, "bench": 0, "bike": 0})
	if goals, _ := Week(context.Background(), db, 1, "2027-03-03"); goals[0].Slug != "bench" || goals[3].Slug != "bike" {
		t.Errorf("order: %v", goals)
	}
	// A hidden exercise asks for nothing, and an empty goal is gone.
	if _, err := db.Exec(`UPDATE exercise_choices SET shown = 0 WHERE exercise_id = 21`); err != nil {
		t.Fatal(err)
	}
	call("PUT", "1/weekly-goals/3", `{"target":null}`)
	check("2027-03-03", map[string]int64{"push-ups": 75, "bench": 805_000})
	if code, _ := call("GET", "1/weekly-goals?date=2027-03-04", ""); code != 400 {
		t.Errorf("future week: %d", code)
	}
}
