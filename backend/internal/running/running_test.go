package running

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

type answer struct {
	Today string
	Runs  []Run
	Races []Race
}

func newApp(t *testing.T) func(method, path, body string, status int) string {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff'), (2, 'B', '#ffffff')`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	// 00:30 in Warsaw on 3 March is still 2 March in UTC.
	Register(mux, db, func() time.Time { return time.Date(2027, 3, 2, 23, 30, 0, 0, time.UTC) })
	return func(method, path, body string, status int) string {
		t.Helper()
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, "/api/people/"+path, strings.NewReader(body)))
		if rec.Code != status {
			t.Fatalf("%s %s %s: status %d, want %d: %s", method, path, body, rec.Code, status, rec.Body)
		}
		return rec.Body.String()
	}
}

func read(t *testing.T, call func(method, path, body string, status int) string, person int) answer {
	t.Helper()
	var a answer
	if err := json.Unmarshal([]byte(call("GET", fmt.Sprintf("%d/running", person), "", 200)), &a); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestRuns(t *testing.T) {
	call := newApp(t)
	first := `{"key":"a","date":"2027-03-03","distance_m":10550,"seconds":3725,"pulse":151,"note":" windy "}`
	call("POST", "1/runs", first, 204)
	call("POST", "1/runs", first, 204) // the answer was lost and the form tried again
	call("POST", "1/runs", `{"key":"b","date":"2027-03-03","distance_m":5000,"seconds":1500,"pulse":null,"note":""}`, 204)
	call("POST", "1/runs", `{"key":"c","date":"2026-05-01","distance_m":8000,"seconds":2800,"pulse":null,"note":""}`, 204)

	a := read(t, call, 1)
	if a.Today != "2027-03-03" || len(a.Runs) != 3 || a.Runs[2].Date != "2026-05-01" {
		t.Fatalf("got %+v", a)
	}
	x := a.Runs[1]
	if x.DistanceM != 10550 || x.Seconds != 3725 || *x.Pulse != 151 || x.Note != "windy" {
		t.Errorf("first run %+v", x)
	}
	if b := read(t, call, 2); len(b.Runs) != 0 {
		t.Errorf("the other person has %+v", b.Runs)
	}

	path := fmt.Sprintf("/runs/%d", x.ID)
	change := `{"date":"2027-03-02","distance_m":10000,"seconds":3600,"pulse":null,"note":""}`
	call("PUT", "2"+path, change, 404) // not theirs
	call("DELETE", "2"+path, "", 404)
	call("PUT", "1"+path, change, 204)
	if got := read(t, call, 1).Runs[1]; got.Date != "2027-03-02" || got.Pulse != nil || got.Seconds != 3600 {
		t.Errorf("changed run %+v", got)
	}
	call("DELETE", "1"+path, "", 204)
	call("DELETE", "1"+path, "", 404)
	if n := len(read(t, call, 1).Runs); n != 2 {
		t.Errorf("%d runs after deleting", n)
	}
}

func TestRunsThatCannotBeRight(t *testing.T) {
	call := newApp(t)
	for name, body := range map[string]string{
		"tomorrow":        `{"key":"a","date":"2027-03-04","distance_m":5000,"seconds":1500}`,
		"no such date":    `{"key":"a","date":"2027-02-30","distance_m":5000,"seconds":1500}`,
		"half a year":     `{"key":"a","date":"0202-03-01","distance_m":5000,"seconds":1500}`,
		"no distance":     `{"key":"a","date":"2027-03-01","distance_m":0,"seconds":1500}`,
		"no time":         `{"key":"a","date":"2027-03-01","distance_m":5000,"seconds":0}`,
		"minutes as secs": `{"key":"a","date":"2027-03-01","distance_m":5000,"seconds":25}`,
		"minutes as hrs":  `{"key":"a","date":"2027-03-01","distance_m":5000,"seconds":90000}`,
		"pulse":           `{"key":"a","date":"2027-03-01","distance_m":5000,"seconds":1500,"pulse":15}`,
		"no key":          `{"date":"2027-03-01","distance_m":5000,"seconds":1500}`,
	} {
		t.Run(name, func(t *testing.T) { call("POST", "1/runs", body, 400) })
	}
	call("POST", "3/runs", `{}`, 404)
	call("GET", "x/running", "", 404)
}

func TestRaces(t *testing.T) {
	call := newApp(t)
	call("POST", "1/races", `{"key":"b","name":"Marathon","date":"2028-04-01","distance_m":42195}`, 204)
	call("POST", "1/races", `{"key":"a","name":"Half marathon","date":"2027-09-26","distance_m":21098}`, 204)
	call("POST", "1/races", `{"key":"c","name":" ","date":"2027-09-26","distance_m":21098}`, 400)
	races := read(t, call, 1).Races
	if len(races) != 2 || races[0].Name != "Half marathon" {
		t.Fatalf("got %+v", races)
	}
	path := fmt.Sprintf("1/races/%d", races[0].ID)
	call("PUT", path, `{"name":"Half","date":"2027-09-27","distance_m":21098}`, 204)
	call("DELETE", fmt.Sprintf("1/races/%d", races[1].ID), "", 204)
	if races = read(t, call, 1).Races; len(races) != 1 || races[0].Date != "2027-09-27" {
		t.Errorf("got %+v", races)
	}
}
