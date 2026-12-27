package export

import (
	"archive/zip"
	"bytes"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

func TestExport(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
		INSERT INTO exercises (id, slug, name, unit, count_name, position) VALUES
			(20, 'own-20', 'Bench press', 'weight', '', 20), (21, 'own-21', 'Cycling', 'kilometres', '', 21), (22, 'own-22', 'Pool', 'reps', 'laps', 22);
		INSERT INTO people (id, name, colour) VALUES (1, 'Zoë "Z"', '#ffffff'), (2, 'B', '#ffffff');
		INSERT INTO step_goals VALUES (1, 2027, 3650000);
		INSERT INTO weekly_goals VALUES (1, 1, 200), (1, 20, 2000000);
		INSERT INTO daily_metrics (person_id, date, steps_auto, steps_manual, distance_km_auto) VALUES
			(1, '2027-01-02', 9000, 9500, 6.4), (1, '2027-01-01', 8000, NULL, NULL), (2, '2027-01-01', 1, NULL, NULL);
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES
			(1, 1, '2027-01-01', 2, 10, ''), (1, 1, '2027-01-01', 1, 12, ''), (1, 3, '2027-01-01', NULL, 90, '');
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, weight_g, created_at) VALUES
			(1, 20, '2027-01-02', 1, 8, 62500, ''), (1, 21, '2027-01-02', NULL, 12400, NULL, ''), (1, 22, '2027-01-02', NULL, 30, NULL, '');
		INSERT INTO exercise_tags VALUES (20, '', 'strength'), (21, '', 'cardio'), (22, '', 'strength'), (22, '2027-01-04', 'cardio');
		INSERT INTO island_treasures VALUES (1, '2027-01-04', '2027-01-06', 'whale'), (2, '2027-01-04', '2027-01-06', 'deer');
		INSERT INTO days_off VALUES (1, '2027-01-02', 'sick', '');
		INSERT INTO runs (person_id, date, distance_m, seconds, note, client_key, created_at) VALUES
			(1, '2027-01-01', 5250, 1800, 'cold, "icy"', 'a', '');
		INSERT INTO journeys (id, route, kind, first_day, created_by, client_key, race) VALUES (1, 'warsaw-krakow', 'household', '2027-01-01', 2, 'a', 0);
		INSERT INTO journey_walks VALUES (1, 1, '2027-01-02', NULL), (1, 2, '2027-01-01', NULL)`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, db, func() time.Time { return time.Date(2027, 1, 3, 8, 0, 0, 0, time.UTC) })
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/people/1/export", nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code, rec.Body)
	}
	if _, p, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition")); err != nil || p["filename"] != `Fitness Zoë "Z" 2027-01-03.zip` {
		t.Errorf("file name %q, %v", p["filename"], err)
	}
	archive, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"days.csv": "date,steps,distance_km,corrected_by_hand\n2027-01-01,8000,,no\n2027-01-02,9500,6.4,yes\n",
		"exercises.csv": "date,exercise,unit,set,amount,weight_kg,type\n2027-01-01,Push-ups,reps,1,12,,strength\n2027-01-01,Push-ups,reps,2,10,,strength\n2027-01-01,Plank,seconds,,90,,core\n" +
			"2027-01-02,Bench press,reps,1,8,62.5,strength\n2027-01-02,Cycling,metres,,12400,,cardio\n2027-01-02,Pool,laps,,30,,cardio\n",
		"runs.csv":         "date,distance_km,seconds,average_pulse,note\n2027-01-01,5.25,1800,,\"cold, \"\"icy\"\"\"\n",
		"races.csv":        "date,name,distance_km\n",
		"step_goals.csv":   "year,target\n2027,3650000\n",
		"days_off.csv":     "date,reason\n2027-01-02,sick\n",
		"journeys.csv":     "route,kind,by,first_day,last_day\nwarsaw-krakow,together,foot,2027-01-02,\n",
		"treasures.csv":    "week,date,find\n2027-01-04,2027-01-06,whale\n",
		"weekly_goals.csv": "exercise,unit,target\nPush-ups,reps,200\nBench press,kg lifted,2000\n",
	}
	if len(archive.File) != len(want) {
		t.Errorf("%d files", len(archive.File))
	}
	for _, f := range archive.File {
		in, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(in)
		if err != nil || string(got) != "\uFEFF"+want[f.Name] {
			t.Errorf("%s: %v\n%s", f.Name, err, got)
		}
	}
}
