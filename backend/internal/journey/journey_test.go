package journey

import (
	"compress/gzip"
	"database/sql"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

type app struct {
	t       *testing.T
	db      *sql.DB
	mux     http.Handler
	today   string
	login   string
	outside *Services
}

// newApp has Anna (1) and Ben (2) with their own logins, and Cleo (3) without one.
// Anna and Ben take part in the household.
func newApp(t *testing.T) *app {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	a := &app{t: t, db: db, today: "2027-03-10", login: "anna", outside: NewServices("", "")}
	a.exec(`INSERT INTO people (id, name, colour, ha_user_id) VALUES
		(1, 'Anna', '#ffffff', 'anna'), (2, 'Ben', '#ffffff', 'ben'), (3, 'Cleo', '#ffffff', NULL);
		INSERT INTO household_members VALUES (1, ''), (2, '')`)
	mux := http.NewServeMux()
	Register(mux, db, func() time.Time {
		at, _ := time.Parse(time.DateOnly, a.today)
		return at.Add(12 * time.Hour)
	}, a.outside)
	a.mux = ingress.Guard(netip.MustParseAddr("192.0.2.1"), mux)
	return a
}

func (a *app) exec(query string, args ...any) {
	a.t.Helper()
	if _, err := a.db.Exec(query, args...); err != nil {
		a.t.Fatal(err)
	}
}

func (a *app) call(login, method, path, body string) (int, answer, string) {
	a.t.Helper()
	r := httptest.NewRequest(method, "/api/people/"+path, strings.NewReader(body))
	r.RemoteAddr = "192.0.2.1:1"
	if login != "" {
		r.Header.Set("X-Remote-User-Id", login)
	}
	w := httptest.NewRecorder()
	a.mux.ServeHTTP(w, r)
	var got answer
	if w.Code == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			a.t.Fatal(err, w.Body)
		}
	}
	return w.Code, got, w.Body.String()
}

func (a *app) ok(login, method, path, body string) answer {
	a.t.Helper()
	code, got, text := a.call(login, method, path, body)
	if code != 200 {
		a.t.Fatalf("%s %s: %d %s", method, path, code, text)
	}
	return got
}

func (a *app) day(person int, date string, steps, km any) {
	a.t.Helper()
	a.exec(`INSERT INTO daily_metrics (person_id, date, steps_auto, distance_km_auto) VALUES (?, ?, ?, ?)
		ON CONFLICT (person_id, date) DO UPDATE SET steps_auto = excluded.steps_auto, distance_km_auto = excluded.distance_km_auto`,
		person, date, steps, km)
}

func (a *app) run(person int, date string, metres int) {
	a.t.Helper()
	a.exec(`INSERT INTO runs (person_id, date, distance_m, seconds, client_key, created_at) VALUES (?, ?, ?, 1800, hex(randomblob(8)), '')`,
		person, date, metres)
}

const start = `{"key":"a","route":"krakow-zakopane","kind":"solo","from":"2027-03-08","people":[]}`

func TestDistanceOfADay(t *testing.T) {
	a := newApp(t)
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	a.ok("anna", "POST", "1/journeys", start)
	metres := func() float64 {
		t.Helper()
		return a.ok("anna", "GET", "1/journeys", "").Journeys[0].Metres
	}
	for _, c := range []struct {
		name string
		do   func()
		want float64
	}{
		{"nothing yet", func() {}, 0},
		{"the day before does not count", func() { a.day(1, "2027-03-07", 20000, 14.0) }, 0},
		{"the sensor", func() { a.day(1, "2027-03-08", 10000, 7.5) }, 7500},
		{"a run is already part of the sensor", func() { a.run(1, "2027-03-08", 5000) }, 7500},
		{"two runs that are longer than the sensor", func() { a.run(1, "2027-03-08", 5000) }, 10000},
		{"steps where there is no distance", func() { a.day(1, "2027-03-09", 10000, nil) }, 17000},
		{"a corrected day", func() { a.exec(`UPDATE daily_metrics SET distance_km_manual = 9 WHERE date = '2027-03-09'`) }, 19000},
		{"a run on a day without anything", func() { a.run(1, "2027-03-10", 3000) }, 22000},
	} {
		c.do()
		if got := metres(); got != c.want {
			t.Errorf("%s: %v instead of %v", c.name, got, c.want)
		}
	}
}

func TestStep(t *testing.T) {
	a := newApp(t)
	step := func() Step {
		t.Helper()
		return a.ok("anna", "GET", "1/journeys", "").Step
	}
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	if got := step(); got != (Step{700, "assumed", false}) {
		t.Error(got)
	}
	for i := range 6 {
		a.day(1, day.Add("2027-03-01", i), 10000, 7.8)
	}
	a.day(1, "2027-03-08", 1000, 60.0) // a drive
	a.day(1, "2027-03-09", 8000, nil)
	if got := step(); got != (Step{700, "assumed", true}) {
		t.Error(got)
	}
	a.day(1, "2027-03-07", 20000, 15.6)
	if got := step(); got != (Step{780, "measured", true}) {
		t.Error(got)
	}
	if got := a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":655}`).Step; got != (Step{655, "typed", true}) {
		t.Error(got)
	}
	if code, _, _ := a.call("anna", "PUT", "1/journeys", `{"on":true,"step_mm":70}`); code != 400 {
		t.Error("70 mm accepted")
	}
}

// The length of a step changes over time, but an old day keeps the one it had.
func TestOldDaysKeepTheirStep(t *testing.T) {
	a := newApp(t)
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	for i := range 7 {
		a.day(1, day.Add("2027-01-01", i), 10000, 8.0)
	}
	a.day(1, "2026-12-20", 1000, nil) // before the first length: the nearest one there is
	for i := range 15 {
		a.day(1, day.Add("2027-01-08", i), 10000, nil)
	}
	a.today = "2027-01-22"
	from := func(date string) string { return strings.Replace(start, "2027-03-08", date, 1) }
	if j := a.ok("anna", "POST", "1/journeys", from("2027-01-08")).Journeys[0]; j.State != "finished" || *j.Finished != "2027-01-22" {
		t.Fatalf("%+v", j)
	}
	// Shorter steps later, and then more than 90 days without any distance.
	for i := range 20 {
		a.day(1, day.Add("2027-02-01", i), 10000, 6.0)
	}
	for _, a.today = range []string{"2027-03-10", "2027-09-01"} {
		if j := a.ok("anna", "GET", "1/journeys", "").Journeys[0]; j.State != "finished" || *j.Finished != "2027-01-22" {
			t.Errorf("%s: the arrival changed: %+v", a.today, j)
		}
	}
	if got := a.ok("anna", "GET", "1/journeys", "").Step; got.MM >= 700 || got.Source != "measured" {
		t.Error(got)
	}
	got := a.ok("anna", "POST", "1/journeys", strings.Replace(from("2026-12-20"), `"a"`, `"b"`, 1))
	if j := got.Journeys[1]; j.State != "finished" || *j.Finished != "2027-01-15" {
		t.Errorf("%+v", j) // 800 m, seven days of 8 km and eight days of 10,000 steps of 80 cm are 120.8 km
	}
}

func TestFollow(t *testing.T) {
	route := Route{Length: 1000, Stops: []Stop{{At: 0}, {At: 300}, {At: 600}, {At: 1000}}}
	days := map[int64]map[string]float64{
		1: {"2027-01-01": 300, "2027-01-02": 100, "2027-01-03": 600, "2027-01-04": 500},
		2: {"2027-01-01": 900, "2027-01-02": 100, "2027-01-03": 200},
	}
	// Person 2 joins on the 2nd. On the 3rd 500 m are left and 800 m are walked.
	c := follow(route, "2027-01-04", []span{{1, "2027-01-01", ""}, {2, "2027-01-02", ""}}, days)
	if c.Total != 1000 || c.Finished != "2027-01-03" || c.Today != 0 {
		t.Errorf("%+v", c)
	}
	if !slices.Equal(c.Reached, []string{"2027-01-01", "2027-01-03", "2027-01-03"}) {
		t.Error(c.Reached)
	}
	if c.Walk != (walk{3, 500, "2027-01-03", 0}) || c.WalkOf[1] != (walk{3, 375, "2027-01-03", 2}) || c.WalkOf[2] != (walk{2, 125, "2027-01-03", 0}) {
		t.Errorf("%+v %+v", c.Walk, c.WalkOf)
	}
	if math.Abs(c.ByPerson[1]-(400+375)) > 1e-6 || math.Abs(c.ByPerson[2]-(100+125)) > 1e-6 {
		t.Error(c.ByPerson)
	}
	// Someone who left keeps what they walked until then.
	c = follow(route, "2027-01-02", []span{{1, "2027-01-01", ""}, {2, "2027-01-01", "2027-01-01"}}, map[int64]map[string]float64{
		1: {"2027-01-01": 100, "2027-01-02": 50}, 2: {"2027-01-01": 200, "2027-01-02": 70},
	})
	if c.Total != 350 || c.Today != 50 || c.ByPerson[2] != 200 || c.Finished != "" || len(c.Reached) != 1 {
		t.Errorf("%+v", c)
	}
}

func TestSoloJourney(t *testing.T) {
	a := newApp(t)
	if code, _, _ := a.call("anna", "POST", "1/journeys", start); code != 400 {
		t.Error("started while switched off")
	}
	if got := a.ok("anna", "GET", "1/journeys", ""); got.On || len(got.Journeys) != 0 {
		t.Error("journeys are on without being asked for")
	}
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	for i := range 28 {
		a.day(1, day.Add("2027-02-10", i), 10000, 10.0)
	}
	got := a.ok("anna", "POST", "1/journeys", start)
	if got.Usual != 10000 || len(got.Journeys) != 1 || got.Journeys[0].Usual != 10000 {
		t.Fatalf("%+v", got)
	}
	// 20 km are walked and today counts as a usual day, so 85.6 km or 9 days are left after today.
	if j := got.Journeys[0]; j.Arrival == nil || *j.Arrival != "2027-03-19" || j.Metres != 20000 || len(j.Reached) != 1 || j.Reached[0] != "2027-03-09" {
		t.Errorf("%+v %v", j, *j.Arrival)
	}
	if got = a.ok("anna", "POST", "1/journeys", start); len(got.Journeys) != 1 {
		t.Error("the same form added a second journey")
	}
	if code, _, _ := a.call("anna", "POST", "1/journeys", strings.Replace(start, `"a"`, `"b"`, 1)); code != 400 {
		t.Error("a second journey of the same kind was started")
	}
	if code, _, _ := a.call("ben", "DELETE", "1/journeys/1", ""); code != 403 {
		t.Error("another login could delete")
	}
	if got = a.ok("anna", "PUT", "1/journeys", `{"on":false,"step_mm":null}`); len(got.Journeys) != 0 {
		t.Error("shown while switched off")
	}
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	a.today = "2027-04-30"
	for i := range 60 {
		a.day(1, day.Add("2027-03-01", i), 10000, 10.0)
	}
	got = a.ok("anna", "GET", "1/journeys", "")
	if j := got.Journeys[0]; j.State != "finished" || *j.Finished != "2027-03-19" || j.Metres != Routes[0].Length || j.Arrival != nil ||
		len(j.Reached) != len(Routes[0].Stops)-1 {
		t.Errorf("%+v", j)
	}
	if got = a.ok("anna", "POST", "1/journeys", strings.Replace(start, `"a"`, `"b"`, 1)); len(got.Journeys) != 2 {
		t.Error("no new journey after the last one ended")
	}
	if got = a.ok("anna", "DELETE", "1/journeys/1", ""); len(got.Journeys) != 1 {
		t.Error("not deleted")
	}
}

func TestSharedJourney(t *testing.T) {
	a := newApp(t)
	for _, p := range []int{1, 2} {
		for i := range 15 {
			a.day(p, day.Add("2027-03-01", i), 1000, 1.0*float64(p))
		}
	}
	const shared = `{"key":"s","route":"krakow-zakopane","kind":"household","from":"2027-03-10","people":[2]}`
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	for body, why := range map[string]string{
		strings.Replace(shared, "[2]", "[3]", 1):              "someone outside the household",
		strings.Replace(shared, "[2]", "[]", 1):               "nobody",
		strings.Replace(shared, "03-10", "03-09", 1):          "a start before anyone could agree",
		strings.Replace(shared, "krakow-zakopane", "../x", 1): "an unknown route",
	} {
		if code, _, _ := a.call("anna", "POST", "1/journeys", body); code != 400 {
			t.Errorf("%s: %d", why, code)
		}
	}
	got := a.ok("anna", "POST", "1/journeys", shared)
	if j := got.Journeys[0]; j.Metres != 1000 || j.Today != 1000 || len(j.People) != 2 || j.People[1].Status != "invited" {
		t.Errorf("%+v", j)
	}
	// Ben never turned journeys on, but sees the invitation and joins two days later.
	a.today = "2027-03-12"
	got = a.ok("ben", "GET", "2/journeys", "")
	if got.On || len(got.Journeys) != 1 || got.Journeys[0].Status != "invited" {
		t.Fatalf("%+v", got)
	}
	if code, _, _ := a.call("anna", "PUT", "2/journeys/1", `{"accept":true}`); code != 403 {
		t.Error("Anna could accept for Ben")
	}
	got = a.ok("ben", "PUT", "2/journeys/1", `{"accept":true}`)
	if j := got.Journeys[0]; !got.On || j.Metres != 3000+2000 || j.People[1].Metres != 2000 {
		t.Errorf("only days from joining count: %+v", j)
	}
	// Leaving keeps that day. Coming back on the same day does not count it twice.
	a.ok("ben", "PUT", "2/journeys/1", `{"accept":false}`)
	got = a.ok("ben", "PUT", "2/journeys/1", `{"accept":true}`)
	if j := got.Journeys[0]; j.Metres != 5000 {
		t.Errorf("after coming back: %+v", j)
	}
	a.ok("ben", "PUT", "2/journeys/1", `{"accept":false}`)
	a.today = "2027-03-14"
	got = a.ok("anna", "GET", "1/journeys", "")
	if j := got.Journeys[0]; j.Metres != 5000+2000 || j.People[1].Status != "left" || j.Usual != 1000 {
		t.Errorf("after leaving: %+v", j)
	}
	a.ok("ben", "PUT", "2/journeys/1", `{"accept":true}`)
	if j := a.ok("anna", "GET", "1/journeys", "").Journeys[0]; j.Metres != 7000+2000 {
		t.Errorf("the days between count: %+v", j)
	}

	// Leaving the household ends it as well, and takes the name away but not the distance.
	tx, err := a.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := LeaveShared(tx, 2, a.today); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`DELETE FROM household_members WHERE person_id = 2`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	a.today = "2027-03-15"
	j := a.ok("anna", "GET", "1/journeys", "").Journeys[0]
	if j.Metres != 10000 || len(j.People) != 1 || j.Others != 4000 {
		t.Errorf("after leaving the household: %+v", j)
	}
	if got := a.ok("ben", "GET", "2/journeys", ""); len(got.Journeys) != 0 || len(got.Members) != 0 {
		t.Errorf("Ben still sees it: %+v", got)
	}
	if code, _, _ := a.call("ben", "PUT", "2/journeys/1", `{"accept":true}`); code != 404 {
		t.Error("Ben could come back without the household")
	}
}

// The list for the island agrees with what the Journey tab says.
// The passport needs the day of the stamp for half of the way, and where the stamps of
// someone who left end.
func TestHalfwayAndLeft(t *testing.T) {
	a := newApp(t)
	for _, p := range []string{"anna/1", "ben/2"} {
		login, id, _ := strings.Cut(p, "/")
		a.ok(login, "PUT", id+"/journeys", `{"on":true,"step_mm":null}`)
	}
	a.ok("anna", "POST", "1/journeys", `{"key":"k","route":"krakow-zakopane","kind":"household","from":"2027-03-10","people":[2]}`)
	a.ok("ben", "PUT", "2/journeys/1", `{"accept":true}`)
	a.day(1, "2027-03-10", 1, 30.0)
	a.day(2, "2027-03-10", 1, 27.0)
	if j := a.ok("ben", "GET", "2/journeys", "").Journeys[0]; j.Halfway != nil || j.Left != nil {
		t.Errorf("57 of 115.6 km: %+v", j)
	}
	a.day(2, "2027-03-10", 1, 28.0)
	if j := a.ok("anna", "GET", "1/journeys", "").Journeys[0]; j.Halfway == nil || *j.Halfway != "2027-03-10" {
		t.Errorf("58 of 115.6 km: %+v", j)
	}
	if j := a.ok("ben", "PUT", "2/journeys/1", `{"accept":false}`).Journeys[0]; j.Left == nil || *j.Left != "2027-03-10" {
		t.Errorf("left: %+v", j)
	}
	if j := a.ok("anna", "GET", "1/journeys", "").Journeys[0]; j.Left != nil {
		t.Errorf("Anna is still there: %+v", j)
	}
}

func TestScenes(t *testing.T) {
	page, err := os.ReadFile("../../../frontend/src/lib/passport/scenes.ts")
	if err != nil {
		t.Fatal(err)
	}
	list, _, _ := strings.Cut(string(page), "} as const")
	var drawn []string
	for _, m := range regexp.MustCompile(`(?m)^  (\w+): '`).FindAllStringSubmatch(list, -1) {
		drawn = append(drawn, m[1])
	}
	if !slices.Equal(drawn, scenes) {
		t.Errorf("the page draws %v, the server knows %v", drawn, scenes)
	}
	for _, r := range Routes {
		for _, s := range r.Stops {
			if knownScene(s.Scene) == "" {
				t.Errorf("%s, %s: no picture %q", r.ID, s.Name, s.Scene)
			}
		}
	}
}

func TestCompletedBy(t *testing.T) {
	a := newApp(t)
	by := func(person int64, from, to string) []Completed {
		t.Helper()
		list, err := CompletedBy(t.Context(), a.db, person, true, a.today, from, to)
		if err != nil {
			t.Fatal(err)
		}
		return list
	}
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	a.ok("ben", "PUT", "2/journeys", `{"on":true,"step_mm":null}`)
	a.ok("anna", "POST", "1/journeys", start)
	a.ok("anna", "POST", "1/journeys", `{"key":"r","route":"krakow-zakopane","kind":"race","from":"2027-03-10","people":[2]}`)
	a.ok("ben", "PUT", "2/journeys/2", `{"accept":true}`)
	if got := by(1, "2027-01-01", "2027-12-31"); len(got) != 0 {
		t.Errorf("nothing walked yet: %+v", got)
	}
	a.today = "2027-04-30"
	for i := range 40 {
		a.day(1, day.Add("2027-03-08", i), 10000, 10.0)
		a.day(2, day.Add("2027-03-08", i), 5000, 5.0)
	}
	for person, login := range map[int64]string{1: "anna", 2: "ben"} {
		want := []string{}
		for _, j := range a.ok(login, "GET", string(rune('0'+person))+"/journeys", "").Journeys {
			finished := j.Finished
			if j.Kind == "race" {
				for _, p := range j.People {
					if p.PersonID == person {
						finished = p.Finished
					}
				}
			}
			if finished != nil {
				want = append(want, *finished)
			}
		}
		slices.Sort(want)
		got := by(person, "2027-01-01", "2027-12-31")
		if len(got) != len(want) || len(got) == 0 {
			t.Fatalf("%s: %+v, the tab says %v", login, got, want)
		}
		for i := range got {
			if got[i].Date != want[i] || got[i].Name == "" {
				t.Errorf("%s: %+v, the tab says %v", login, got, want)
			}
		}
	}
	if got := by(1, "2027-03-22", "2027-12-31"); len(got) != 0 {
		t.Errorf("another time: %+v", got)
	}
	a.ok("anna", "PUT", "1/journeys", `{"on":false,"step_mm":null}`)
	if got := by(1, "2027-01-01", "2027-12-31"); len(got) != 0 {
		t.Errorf("while switched off: %+v", got)
	}
}

func TestLeavingBeforeTheStart(t *testing.T) {
	a := newApp(t)
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	a.ok("anna", "POST", "1/journeys", `{"key":"s","route":"krakow-zakopane","kind":"household","from":"2027-04-01","people":[2]}`)
	a.ok("ben", "PUT", "2/journeys/1", `{"accept":true}`)
	a.ok("ben", "PUT", "2/journeys/1", `{"accept":false}`)
	a.today = "2027-04-02"
	a.day(2, "2027-04-01", 1000, 1.0)
	if j := a.ok("anna", "GET", "1/journeys", "").Journeys[0]; j.Metres != 0 {
		t.Errorf("%+v", j)
	}
}

// A journey that starts later is walked from its first day on, that day included.
func TestArrivalBeforeTheStart(t *testing.T) {
	a := newApp(t)
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	for i := range 28 {
		a.day(1, day.Add("2027-02-10", i), 10000, 10.0)
	}
	// 115.6 km at 10 km a day take twelve days: the 20th to the 31st.
	j := a.ok("anna", "POST", "1/journeys", strings.Replace(start, "03-08", "03-20", 1)).Journeys[0]
	if j.State != "upcoming" || j.Arrival == nil || *j.Arrival != "2027-03-31" {
		t.Errorf("%+v %v", j, *j.Arrival)
	}
	// Reaching the first day changes nothing.
	a.today = "2027-03-20"
	for i := range 10 {
		a.day(1, day.Add("2027-03-10", i), 10000, 10.0)
	}
	if j = a.ok("anna", "GET", "1/journeys", "").Journeys[0]; j.State != "walking" || *j.Arrival != "2027-03-31" {
		t.Errorf("%+v %v", j, *j.Arrival)
	}
}

// The date counts today as a usual day. Beyond that, sooner says what moves it.
func TestSooner(t *testing.T) {
	a := newApp(t)
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	for i := range 28 {
		a.day(1, day.Add("2027-02-10", i), 10000, 10.0)
	}
	get := func(km float64) journey {
		t.Helper()
		a.day(1, a.today, nil, km)
		return a.ok("anna", "GET", "1/journeys", "").Journeys[0]
	}
	a.ok("anna", "POST", "1/journeys", strings.Replace(start, "03-08", "03-10", 1))
	// 115.61 km: today and eleven days more, which leaves 5.61 km for the last one.
	for _, c := range []struct {
		km, sooner float64
		arrival    string
	}{{0, 15610, "2027-03-21"}, {10, 5610, "2027-03-21"}, {15.609, 1, "2027-03-21"}, {15.61, 10000, "2027-03-20"}, {110, 5610, "2027-03-11"}, {116, 0, ""}} {
		j := get(c.km)
		arrival := ""
		if j.Arrival != nil {
			arrival = *j.Arrival
		}
		if j.Sooner != c.sooner || arrival != c.arrival {
			t.Errorf("%v km: %v more, %s", c.km, j.Sooner, arrival)
		}
	}
}

// Days without any distance count in the usual pace, unless they are before the first record.
func TestUsualPace(t *testing.T) {
	a := newApp(t)
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	for i := range 7 {
		a.day(1, day.Add("2027-03-03", i), 10000, 10.0)
	}
	if got := a.ok("anna", "GET", "1/journeys", "").Usual; got != 10000 {
		t.Errorf("since the first record: %v", got)
	}
	a.day(1, "2027-01-01", 10000, 10.0)
	if got := a.ok("anna", "GET", "1/journeys", "").Usual; got != 2500 {
		t.Errorf("after three weeks without walking: %v", got)
	}
}

// Someone who arrived together and then turned journeys off can join the next one.
func TestAcceptWhileSwitchedOff(t *testing.T) {
	a := newApp(t)
	const shared = `{"key":"1","route":"krakow-zakopane","kind":"household","from":"2027-03-10","people":[2]}`
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	a.ok("anna", "POST", "1/journeys", shared)
	a.ok("ben", "PUT", "2/journeys/1", `{"accept":true}`)
	a.day(1, "2027-03-10", 1000, 120.0)
	a.ok("ben", "PUT", "2/journeys", `{"on":false,"step_mm":null}`)
	a.ok("anna", "POST", "1/journeys", strings.NewReplacer(`"1"`, `"2"`, "03-10", "03-11").Replace(shared))
	if got := a.ok("ben", "PUT", "2/journeys/2", `{"accept":true}`); !got.On || len(got.Journeys) != 2 {
		t.Errorf("%+v", got)
	}
	// While that one goes on, a third one is refused, also when it is not shown.
	a.exec(`INSERT INTO journeys (id, route, kind, first_day, client_key) VALUES (3, 'krakow-zakopane', 'household', '2027-03-11', '3');
		INSERT INTO journey_people VALUES (3, 2, 'invited')`)
	a.ok("ben", "PUT", "2/journeys", `{"on":false,"step_mm":null}`)
	if code, _, _ := a.call("ben", "PUT", "2/journeys/3", `{"accept":true}`); code != 409 {
		t.Errorf("a second unfinished journey: %d", code)
	}
}

// The length of a route is added up in advance. This adds it up again from the
// points in the app, on a round earth, and checks that everything fits together.
func TestRoutes(t *testing.T) {
	if len(Routes) < 10 {
		t.Errorf("%d routes", len(Routes))
	}
	for _, r := range Routes {
		file, err := embedded.Open("routes/" + r.ID + "/way.json.gz")
		if err != nil {
			t.Fatal(err)
		}
		in, err := gzip.NewReader(file)
		if err != nil {
			t.Fatal(err)
		}
		var way struct {
			Points []int64
			Cells  []string
			Ships  []int
			Box    [4]float64
			Map    json.RawMessage // without it, the page shows the map of the world, which is always large enough
		}
		if err := json.NewDecoder(in).Decode(&way); err != nil {
			t.Fatal(err)
		}
		var x, y, at int64
		var length, longest float64
		mercator := func(lat float64) float64 {
			return math.Log(math.Tan(math.Pi/4+lat*math.Pi/360)) * 180 / math.Pi
		}
		left, right, bottom, top := 180.0, -180.0, 180.0, -180.0
		for i := 0; i < len(way.Points); i += 3 {
			dx, dy, d := way.Points[i], way.Points[i+1], way.Points[i+2]
			x, y, at = x+dx, y+dy, at+d
			left, right = min(left, float64(x)/1e5), max(right, float64(x)/1e5)
			bottom, top = min(bottom, mercator(float64(y)/1e5)), max(top, mercator(float64(y)/1e5))
			if i == 0 {
				continue
			}
			if slices.Contains(way.Ships, i/3) {
				if d != 0 {
					t.Errorf("%s: a ship adds %d m", r.ID, d)
				}
				continue
			}
			mid := (float64(y) - float64(dy)/2) / 1e5 * math.Pi / 180
			step := math.Hypot(float64(dx)*math.Cos(mid), float64(dy)) / 1e5 * math.Pi / 180 * 6_371_009
			length += step
			longest = max(longest, step)
			if d < 0 {
				t.Fatalf("%s goes back at %d m", r.ID, at)
			}
		}
		if math.Abs(float64(at)-r.Length) > 1 {
			t.Errorf("%s: %d m on the map, %.0f m in the list", r.ID, at, r.Length)
		}
		// Straightened curves make it a little shorter, never longer.
		if share := length / r.Length; share < 0.96 || share > 1.003 {
			t.Errorf("%s: the drawn way has %.1f%% of the length", r.ID, share*100)
		}
		// The whole way fits on a phone held upright (9:19.5, with room for names) and on a
		// wide screen (16:9, with room for the buttons), without leaving the map.
		if high := mercator(way.Box[3]) - mercator(way.Box[1]); way.Map != nil && high < (right-left)/0.7*19.5/9 {
			t.Errorf("%s: the map is not high enough for a phone", r.ID)
		}
		if wide := way.Box[2] - way.Box[0]; way.Map != nil && wide < (top-bottom)*1.25*16/9 {
			t.Errorf("%s: the map is not wide enough for a wide screen", r.ID)
		}
		last := -1.0
		for i, s := range r.Stops {
			// Both ends of a crossing are at the same distance.
			if s.At < last || s.At == last && len(way.Ships) == 0 || s.Name == "" || s.About == "" {
				t.Errorf("%s: stop %d, %q, is out of order or incomplete", r.ID, i, s.Name)
			}
			last = s.At
		}
		if r.Stops[0].At != 0 || last != r.Length {
			t.Errorf("%s does not start at 0 or end at %.0f", r.ID, r.Length)
		}
		for _, c := range way.Cells {
			if _, err := embedded.Open("routes/" + r.ID + "/" + c + ".json.gz"); err != nil {
				t.Error(err)
			}
		}
		t.Logf("%-26s %5.0f km, longest piece %.1f km, %d map pieces", r.ID, r.Length/1000, longest/1000, len(way.Cells))
	}
}

func TestMapFiles(t *testing.T) {
	a := newApp(t)
	get := func(path, tag string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/api/journey-routes"+path, nil)
		r.RemoteAddr = "192.0.2.1:1"
		r.Header.Set("If-None-Match", tag)
		w := httptest.NewRecorder()
		a.mux.ServeHTTP(w, r)
		return w
	}
	var world struct{ Cells []string }
	if w := get("/world/way", ""); json.Unmarshal(w.Body.Bytes(), &world) != nil || len(world.Cells) < 400 {
		t.Fatal(w.Code, len(world.Cells))
	}
	for _, c := range world.Cells {
		if _, err := embedded.Open("routes/world/" + c + ".json.gz"); err != nil {
			t.Error(err)
		}
	}
	w := get("/krakow-zakopane/way", "")
	if w.Code != 200 || !json.Valid(w.Body.Bytes()) {
		t.Fatal(w.Code)
	}
	if again := get("/krakow-zakopane/way", "W/"+w.Header().Get("ETag")); again.Code != 304 || again.Body.Len() != 0 {
		t.Error(again.Code)
	}
	for _, path := range []string{"/krakow-zakopane/route", "/nowhere/way", "/krakow-zakopane/..%2Fwarsaw-krakow%2Fway"} {
		if w := get(path, ""); w.Code != 404 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}
