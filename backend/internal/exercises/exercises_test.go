package exercises

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

type env struct {
	t   *testing.T
	db  *sql.DB
	mux *http.ServeMux
	now time.Time
}

// newEnv starts with two people at 20:00 in Warsaw on 2 March 2027.
func newEnv(t *testing.T) *env {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for id, name := range map[int]string{901: "First", 902: "Second"} {
		if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (?, ?, '#ff8800')`, id, name); err != nil {
			t.Fatal(err)
		}
	}
	e := &env{t: t, db: db, mux: http.NewServeMux(), now: time.Date(2027, 3, 2, 19, 0, 0, 0, time.UTC)}
	Register(e.mux, db, func() time.Time { return e.now })
	return e
}

type dayResponse struct {
	Date, Today string
	Exercises   []DayExercise
}

func (e *env) do(method, path, body string, wantStatus int, into any) {
	e.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		e.t.Fatalf("%s %s: status %d, want %d: %s", method, path, rec.Code, wantStatus, rec.Body)
	}
	if into != nil {
		if err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(into); err != nil {
			e.t.Fatal(err)
		}
	}
}

func (e *env) day(person int, date string) dayResponse {
	e.t.Helper()
	var d dayResponse
	e.do("GET", fmt.Sprintf("/api/people/%d/exercise-days/%s", person, date), "", 200, &d)
	return d
}

func (e *env) log(person int, date, slug string) DayExercise {
	e.t.Helper()
	for _, x := range e.day(person, date).Exercises {
		if x.Slug == slug {
			return x
		}
	}
	e.t.Fatalf("no exercise %s", slug)
	return DayExercise{}
}

func (e *env) put(person int, date, slug string, log, expected Log, wantStatus int) Log {
	e.t.Helper()
	body, _ := json.Marshal(map[string]Log{"log": log, "expected": expected})
	var got struct{ Log Log }
	e.do("PUT", fmt.Sprintf("/api/people/%d/exercise-days/%s/%s", person, date, slug), string(body), wantStatus, &got)
	return got.Log
}

func sets(n ...int) Log { return Log{Sets: append([]int{}, n...)} }
func total(n int) Log   { return Log{Sets: []int{}, Total: &n} }

func (e *env) wantLog(person int, date, slug string, want Log) {
	e.t.Helper()
	if got := e.log(person, date, slug).Log; !got.equal(want) {
		e.t.Fatalf("%s on %s: got %+v, want %+v", slug, date, got, want)
	}
}

func TestAllEightExercises(t *testing.T) {
	want := map[string]string{
		"push-ups": "reps", "crunches": "reps", "plank": "seconds", "side-plank": "seconds",
		"dead-bugs": "reps", "bulgarian-split-squats": "reps", "squats": "reps", "wall-sit": "seconds",
	}
	e := newEnv(t)
	got := map[string]string{}
	for _, x := range e.day(901, "today").Exercises {
		got[x.Slug] = x.Unit
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for slug := range want {
		for _, person := range []int{901, 902} {
			first, edited := sets(12, 12, 10+person%10), total(40)
			e.put(person, "2027-03-02", slug, first, sets(), 200)
			e.wantLog(person, "2027-03-02", slug, first)
			e.put(person, "2027-03-02", slug, edited, first, 200) // edit
			e.wantLog(person, "2027-03-02", slug, edited)
			e.put(person, "2027-03-02", slug, first, edited, 200) // undo the edit
			e.put(person, "2027-03-02", slug, sets(), first, 200) // undo the first save
			e.wantLog(person, "2027-03-02", slug, sets())
		}
	}
	var rows int
	e.db.QueryRow(`SELECT count(*) FROM exercise_entries`).Scan(&rows)
	if rows != 0 {
		t.Fatalf("%d rows left after undoing everything", rows)
	}
}

func TestPeopleAndDaysAreSeparate(t *testing.T) {
	e := newEnv(t)
	e.put(901, "2027-03-02", "squats", sets(20), sets(), 200)
	e.put(901, "2027-03-01", "squats", sets(15), sets(), 200)
	e.wantLog(902, "2027-03-02", "squats", sets())
	e.wantLog(901, "2027-03-02", "squats", sets(20))
	e.wantLog(901, "2027-03-01", "squats", sets(15))
}

func TestLastTime(t *testing.T) {
	e := newEnv(t)
	e.put(901, "2027-02-20", "plank", sets(60, 45), sets(), 200)
	e.put(901, "2027-02-25", "plank", total(90), sets(), 200)
	e.put(902, "2027-02-28", "plank", sets(5), sets(), 200)
	last := e.log(901, "2027-03-02", "plank").Last
	if last == nil || last.Date != "2027-02-25" || !last.Log.equal(total(90)) {
		t.Fatalf("got %+v", last)
	}
	if last := e.log(901, "2027-02-25", "plank").Last; last == nil || last.Date != "2027-02-20" {
		t.Fatalf("got %+v", last)
	}
	if last := e.log(901, "2027-02-20", "plank").Last; last != nil {
		t.Fatalf("got %+v, want none", last)
	}
}

func TestOtherPhoneChangedTheDay(t *testing.T) {
	e := newEnv(t)
	e.put(901, "today", "crunches", sets(30), sets(), 200)
	if got := e.put(901, "today", "crunches", sets(10), sets(), 409); !got.equal(sets(30)) {
		t.Fatalf("conflict returned %+v", got)
	}
	e.wantLog(901, "today", "crunches", sets(30))
}

func TestRetryAfterLostResponse(t *testing.T) {
	e := newEnv(t)
	e.put(901, "today", "crunches", sets(30), sets(), 200)
	e.put(901, "today", "crunches", sets(30), sets(), 200)
	e.wantLog(901, "today", "crunches", sets(30))
}

func TestInvalidInput(t *testing.T) {
	e := newEnv(t)
	both := total(5)
	both.Sets = []int{5}
	for name, log := range map[string]Log{
		"zero": sets(0), "negative": sets(-1), "too large": sets(maxReps + 1), "zero total": total(0),
		"sets and total": both, "too many sets": sets(make([]int, maxSets+1)...),
	} {
		t.Run(name, func(t *testing.T) { e.t = t; e.put(901, "today", "squats", log, sets(), 400) })
	}
	e.t = t
	e.put(901, "2027-03-03", "squats", sets(5), sets(), 400) // tomorrow
	e.put(901, "2027-02-30", "squats", sets(5), sets(), 400)
	e.put(901, "today", "sit-ups", sets(5), sets(), 404)
	e.put(999, "today", "squats", sets(5), sets(), 404)
	e.do("GET", "/api/people/999/exercise-days/today", "", 404, nil)
	e.do("PUT", "/api/people/901/exercise-days/today/squats", `{"log":{"sets":[5]}}`, 400, nil)
}

func TestTodayFollowsWarsawTime(t *testing.T) {
	for name, c := range map[string]struct{ utc, want string }{
		"winter, before midnight": {"2027-01-01T22:59:59Z", "2027-01-01"},
		"winter, midnight":        {"2027-01-01T23:00:00Z", "2027-01-02"},
		"summer, before midnight": {"2027-07-01T21:59:59Z", "2027-07-01"},
		"summer, midnight":        {"2027-07-01T22:00:00Z", "2027-07-02"},
		"day clocks go forward":   {"2027-03-28T22:00:00Z", "2027-03-29"},
		"day clocks go back":      {"2027-10-31T22:59:59Z", "2027-10-31"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.now, _ = time.Parse(time.RFC3339, c.utc)
			if got := e.day(901, "today"); got.Date != c.want || got.Today != c.want {
				t.Fatalf("got %+v, want %s", got.Date, c.want)
			}
		})
	}
}

func TestHiddenExerciseStaysOnDaysWithEntries(t *testing.T) {
	e := newEnv(t)
	e.put(901, "2027-03-01", "crunches", sets(9), sets(), 200)
	if _, err := e.db.Exec(`UPDATE exercises SET hidden = 1 WHERE slug = 'crunches'`); err != nil {
		t.Fatal(err)
	}
	if n := len(e.day(901, "today").Exercises); n != 7 {
		t.Fatalf("%d exercises today, want 7", n)
	}
	e.wantLog(901, "2027-03-01", "crunches", sets(9))
}

func TestWeights(t *testing.T) {
	e := newEnv(t)
	if _, err := e.db.Exec(`INSERT INTO exercises (slug, name, unit, position) VALUES ('bench', 'Bench press', 'weight', 9), ('bike', 'Cycling', 'kilometres', 10)`); err != nil {
		t.Fatal(err)
	}
	lift := func(reps []int, grams ...int) Log { return Log{Sets: reps, Weights: grams} }
	first := lift([]int{8, 5}, 60000, 62500)
	e.put(901, "2027-03-01", "bench", first, sets(), 200)
	e.wantLog(901, "2027-03-01", "bench", first)
	// The same repetitions with another weight are a change.
	heavier := lift([]int{8, 5}, 60000, 65000)
	e.put(901, "2027-03-01", "bench", heavier, sets(8, 5), 409)
	e.put(901, "2027-03-01", "bench", heavier, first, 200)
	if last := e.log(901, "2027-03-02", "bench").Last; last == nil || !last.Log.equal(heavier) {
		t.Errorf("last time: %+v", last)
	}
	for _, bad := range []Log{sets(8), total(8), lift([]int{8}, 0), lift([]int{8}, 1_000_001), lift([]int{8}, 1, 2)} {
		e.put(901, "2027-03-02", "bench", bad, sets(), 400)
	}
	e.put(901, "2027-03-02", "push-ups", lift([]int{8}, 60000), sets(), 400)
	e.put(901, "2027-03-02", "bike", total(42_500), sets(), 200)
	e.put(902, "2027-03-02", "bike", total(1_000_001), sets(), 400)
	e.put(901, "2027-03-01", "bench", sets(), heavier, 200)
	e.wantLog(901, "2027-03-01", "bench", sets())
}

func TestEachPersonHasTheirOwnList(t *testing.T) {
	e := newEnv(t)
	names := func(person int) string {
		var all []string
		for _, x := range e.day(person, "today").Exercises {
			all = append(all, x.Name)
		}
		return strings.Join(all, ", ")
	}
	const eight = "Push-ups, Crunches, Plank, Side plank, Dead bugs, Bulgarian split squats, Squats, Wall sit"
	e.do("POST", "/api/people/901/exercises", `{"name":"Swimming","unit":"metres"}`, 200, nil)
	e.do("PUT", "/api/people/901/exercises/1", `{"name":"Push-ups","unit":"reps","shown":false}`, 200, nil)
	e.do("PUT", "/api/people/901/exercises", `{"ids":[9,8,7,6,5,4,3,2,1]}`, 200, nil)
	if got := names(901); got != "Swimming, Wall sit, Squats, Bulgarian split squats, Dead bugs, Side plank, Plank, Crunches" {
		t.Errorf("first: %s", got)
	}
	if got := names(902); got != eight {
		t.Errorf("second: %s", got)
	}
	e.do("PUT", "/api/people/902/exercises/9", `{"name":"Swimming","unit":"metres","shown":true}`, 200, nil)
	if got := names(902); got != eight+", Swimming" {
		t.Errorf("second after turning it on: %s", got)
	}
}
