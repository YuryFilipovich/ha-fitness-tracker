package household

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/journey"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

type app struct {
	t     *testing.T
	db    *sql.DB
	mux   http.Handler
	today string
	login string
}

// newApp has Anna (1) and Ben (2) with their own logins, and Cleo (3) without one.
// Today is Wednesday 2027-03-10.
func newApp(t *testing.T) *app {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`INSERT INTO people (id, name, colour, ha_user_id) VALUES
		(1, 'Anna', '#ffffff', 'anna'), (2, 'Ben', '#ffffff', 'ben'), (3, 'Cleo', '#ffffff', NULL);
		INSERT INTO step_goals VALUES (1, 2027, 3650000)`); err != nil {
		t.Fatal(err)
	}
	// Until 7 March Anna walks 10,000 a day and Ben 4,000. This week Anna walks
	// as usual and Ben half as much again. Today has just begun.
	for i := range 40 {
		date := day.Add("2027-03-10", -i)
		anna, ben := 10000, 4000
		if date >= "2027-03-08" {
			ben = 6000
		}
		if i == 0 {
			anna, ben = 100, 50
		}
		if _, err := db.Exec(`INSERT INTO daily_metrics (person_id, date, steps_auto) VALUES (1, ?1, ?2), (2, ?1, ?3)`, date, anna, ben); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO runs (person_id, date, distance_m, seconds, client_key, created_at) VALUES
			(2, '2027-03-09', 5500, 1800, 'a', '')`); err != nil {
		t.Fatal(err)
	}
	a := &app{t: t, db: db, today: "2027-03-10", login: "anna"}
	mux := http.NewServeMux()
	Register(mux, db, func() time.Time {
		now, _ := time.Parse(time.DateOnly, a.today)
		return now.Add(8 * time.Hour)
	})
	journey.Register(mux, db, func() time.Time {
		now, _ := time.Parse(time.DateOnly, a.today)
		return now.Add(8 * time.Hour)
	}, journey.NewServices("", ""))
	a.mux = ingress.Guard(netip.MustParseAddr("192.0.2.1"), mux) // the address httptest uses
	return a
}

func (a *app) call(method, path, body string, status int) answer {
	a.t.Helper()
	req := httptest.NewRequest(method, "/api/people/"+path, strings.NewReader(body))
	req.Header.Set("X-Remote-User-Id", a.login)
	rec := httptest.NewRecorder()
	a.mux.ServeHTTP(rec, req)
	if rec.Code != status {
		a.t.Fatalf("%s %s %s: status %d, want %d: %s", method, path, body, rec.Code, status, rec.Body)
	}
	var got answer
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		a.t.Fatal(err)
	}
	return got
}

func (a *app) as(login string) *app { a.login = login; return a }

func TestNobodyAppearsWithoutJoining(t *testing.T) {
	a := newApp(t)
	if got := a.call("GET", "1/household", "", 200); got.Joined || !got.MayChange || len(got.Members) != 0 {
		t.Fatalf("at first: %+v", got)
	}
	if got := a.call("PUT", "1/household", `{"joined":true}`, 200); !got.Joined || len(got.Members) != 1 || len(got.Periods[0].Rows) != 1 {
		t.Fatalf("alone: %+v", got)
	}
	// Anna cannot decide for Ben, but she can for Cleo, who has no login.
	a.call("PUT", "2/household", `{"joined":true}`, 403)
	if got := a.call("GET", "2/household", "", 200); got.MayChange || got.Joined || len(got.Members) != 0 {
		t.Fatalf("Ben has not joined, but sees %+v", got)
	}
	a.call("PUT", "3/household", `{"joined":true}`, 200)
	a.as("ben").call("PUT", "2/household", `{"joined":true}`, 200)
	if got := a.as("anna").call("GET", "1/household", "", 200); len(got.Members) != 3 {
		t.Fatalf("all: %+v", got.Members)
	}
	a.as("ben").call("PUT", "2/household", `{"joined":false}`, 200)
	got := a.as("anna").call("GET", "1/household", "", 200)
	if len(got.Members) != 2 || len(got.Periods[0].Rows) != 2 {
		t.Fatalf("after Ben left: %+v", got)
	}
	a.as("").call("PUT", "1/household", `{"joined":false}`, 403) // no login at all
	a.call("PUT", "9/household", `{"joined":true}`, 404)
}

// Whoever leaves the household must not go on moving a shared journey.
func TestLeavingEndsSharedJourneys(t *testing.T) {
	a := newApp(t)
	a.call("PUT", "1/household", `{"joined":true}`, 200)
	a.as("ben").call("PUT", "2/household", `{"joined":true}`, 200)
	a.as("anna").call("PUT", "1/journeys", `{"on":true,"step_mm":1000}`, 200)
	a.call("POST", "1/journeys", `{"key":"a","route":"krakow-zakopane","kind":"household","from":"2027-03-10","people":[2]}`, 200)
	a.as("ben").call("PUT", "2/journeys", `{"on":true,"step_mm":1000}`, 200)
	a.call("PUT", "2/journeys/1", `{"accept":true}`, 200)
	metres := func() float64 {
		req := httptest.NewRequest("GET", "/api/people/1/journeys", nil)
		req.Header.Set("X-Remote-User-Id", "anna")
		rec := httptest.NewRecorder()
		a.mux.ServeHTTP(rec, req)
		var got struct{ Journeys []struct{ Metres float64 } }
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got.Journeys) != 1 {
			t.Fatal(err, rec.Body)
		}
		return got.Journeys[0].Metres
	}
	if m := metres(); m != 150 { // 100 steps by Anna, 50 by Ben
		t.Errorf("together: %v m", m)
	}
	a.call("PUT", "2/household", `{"joined":false}`, 200)
	a.today = "2027-03-11"
	a.call("PUT", "2/journeys", `{"on":true,"step_mm":1000}`, 200)
	if _, err := a.db.Exec(`INSERT INTO daily_metrics (person_id, date, steps_auto) VALUES (1, '2027-03-11', 1000), (2, '2027-03-11', 7000)`); err != nil {
		t.Fatal(err)
	}
	if m := metres(); m != 1150 {
		t.Errorf("after Ben left the household: %v m", m)
	}
}

func TestComparison(t *testing.T) {
	a := newApp(t)
	a.call("PUT", "1/household", `{"joined":true}`, 200)
	a.call("PUT", "3/household", `{"joined":true}`, 200)
	a.as("ben").call("PUT", "2/household", `{"joined":true}`, 200)
	got := a.call("GET", "2/household", "", 200)
	week := got.Periods[0]
	if week.ID != "week" || week.From != "2027-03-08" || got.Periods[1].To != "2027-03-07" || got.Periods[2].From != "2027-03-01" {
		t.Fatalf("periods %+v", got.Periods)
	}
	anna, ben, cleo := week.Rows[0], week.Rows[1], week.Rows[2]
	if *anna.Steps != 20100 || *ben.Steps != 12050 || cleo.Steps != nil {
		t.Errorf("steps %v %v %v", *anna.Steps, *ben.Steps, cleo.Steps)
	}
	// Two finished days: as usual, and half as much again.
	if *anna.Usual != 100 || *ben.Usual != 150 || cleo.Usual != nil {
		t.Errorf("usual %v %v %v", *anna.Usual, *ben.Usual, cleo.Usual)
	}
	// Anna reached her target twice. Ben has no goal and ran once.
	if *anna.ActiveDays != 2 || *ben.ActiveDays != 1 || *anna.ExerciseDays != 0 || *ben.ExerciseDays != 1 || *ben.RunKm != 5.5 {
		t.Errorf("anna %+v ben %+v", anna, ben)
	}

	a.today = "2027-03-08" // Monday morning
	if x := a.call("GET", "2/household", "", 200).Periods[0].Rows[1]; x.Usual != nil {
		t.Errorf("usual before a day is over: %v", *x.Usual)
	}
}

func TestChallenge(t *testing.T) {
	a := newApp(t)
	const start = `{"key":"%s","name":"March","mode":"%s","measure":"%s","target":%s,"from":"%s","to":"%s","people":[%s]}`
	form := func(key, mode, measure, target, from, to, people string) string {
		return fmt.Sprintf(start, key, mode, measure, target, from, to, people)
	}
	good := form("a", "versus", "usual", "null", "2027-03-10", "2027-03-12", "2")
	a.call("POST", "1/challenges", good, 400) // not joined
	a.call("PUT", "1/household", `{"joined":true}`, 200)
	a.call("POST", "1/challenges", good, 400) // Ben has not joined
	a.as("ben").call("PUT", "2/household", `{"joined":true}`, 200)
	for name, body := range map[string]string{
		"in the past":        form("b", "versus", "steps", "null", "2027-03-09", "2027-03-12", "2"),
		"ends before start":  form("b", "versus", "steps", "null", "2027-03-12", "2027-03-11", "2"),
		"too long":           form("b", "versus", "steps", "null", "2027-03-12", "2028-03-12", "2"),
		"alone":              form("b", "versus", "steps", "null", "2027-03-12", "2027-03-13", ""),
		"with oneself":       form("b", "versus", "steps", "null", "2027-03-12", "2027-03-13", "1"),
		"no shared target":   form("b", "together", "steps", "null", "2027-03-12", "2027-03-13", "2"),
		"shared percentages": form("b", "together", "usual", "100", "2027-03-12", "2027-03-13", "2"),
		"unknown measure":    form("b", "versus", "sleep", "null", "2027-03-12", "2027-03-13", "2"),
	} {
		t.Run(name, func(t *testing.T) { a.t = t; a.as("anna").call("POST", "1/challenges", body, 400) })
	}
	a.t = t
	a.call("POST", "1/challenges", good, 200)
	got := a.call("POST", "1/challenges", good, 200) // sent twice
	if len(got.Challenges) != 1 {
		t.Fatalf("%d challenges", len(got.Challenges))
	}
	c := got.Challenges[0]
	if c.State != "running" || c.People[0].Status != "accepted" || c.People[1].Status != "invited" || c.People[1].Course != nil {
		t.Fatalf("new challenge %+v", c)
	}
	path := fmt.Sprintf("/challenges/%d", c.ID)
	a.call("PUT", "2"+path, `{"accept":true}`, 403) // Anna cannot accept for Ben
	a.as("ben").call("PUT", "2"+path, `{"accept":true}`, 200)

	a.today = "2027-03-13"
	c = a.call("GET", "2/household", "", 200).Challenges[0]
	if c.State != "finished" || len(c.People[0].Course) != 3 || len(c.People[1].Course) != 3 {
		t.Fatalf("finished challenge %+v", c)
	}
	// 100 steps on the first day, then nothing recorded.
	if s := c.People[0].Course[2]; math.Abs(s-100.0/3/10000*100) > 1e-9 {
		t.Errorf("Anna's score %v", s)
	}
	a.call("DELETE", "2"+path, "", 404) // Ben did not create it
	a.call("PUT", "2"+path, `{"accept":false}`, 200)
	if n := len(a.call("GET", "2/household", "", 200).Challenges); n != 0 {
		t.Errorf("Ben still sees %d challenges after leaving", n)
	}
	if got := a.as("anna").call("DELETE", "1"+path, "", 200); len(got.Challenges) != 0 {
		t.Errorf("not deleted: %+v", got.Challenges)
	}
}

func TestSharedTargetInMiles(t *testing.T) {
	a := newApp(t)
	a.call("PUT", "1/household", `{"joined":true}`, 200)
	a.as("ben").call("PUT", "2/household", `{"joined":true}`, 200)
	form := `{"key":"%s","name":"Run","mode":"together","measure":"%s","target":%s,"from":"2027-03-10","to":"2027-03-12","people":[1]}`
	a.call("POST", "2/challenges", fmt.Sprintf(form, "a", "steps", "10.5"), 400)
	a.call("POST", "2/challenges", fmt.Sprintf(form, "b", "run_km", "160.934"), 200)
	got := a.call("POST", "2/challenges", fmt.Sprintf(form, "c", "steps", "5000"), 200)
	if len(got.Challenges) != 2 || *got.Challenges[0].Target != 5000 || *got.Challenges[1].Target != 160.934 {
		t.Errorf("targets: %+v", got.Challenges)
	}
}
