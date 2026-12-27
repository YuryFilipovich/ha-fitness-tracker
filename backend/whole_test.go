package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

// These tests use the app as a whole: the same routes as the released one, a real
// database file, and records that are entered through the API like people do.

type app struct {
	t   testing.TB
	db  *sql.DB
	h   http.Handler
	now time.Time
}

// newApp has two people, Ann (1) and Bob (2), who use everything there is.
func newApp(t testing.TB, now string) *app {
	t.Helper()
	outside := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/states":
			io.WriteString(w, `[{"entity_id":"sensor.example_steps","state":"12","attributes":{"unit_of_measurement":"steps"}}]`)
		case "/services":
			io.WriteString(w, `[{"domain":"notify","services":{"mobile_app_example_phone":{}}}]`)
		default:
			io.WriteString(w, `{}`)
		}
	}))
	t.Cleanup(outside.Close)
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	a := &app{t: t, db: db}
	a.at(now)
	options := filepath.Join(t.TempDir(), "options.json")
	if err := os.WriteFile(options, []byte(`{"route_search":false,"custom_css":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	mux, _, _, _ := routes(db, ha.New(outside.URL+"/", ""), func() time.Time { return a.now }, options)
	a.h = ingress.Guard(ingress.SupervisorAddr, mux)

	for i, name := range []string{"Ann", "Bob"} {
		p, user := fmt.Sprintf("people/%d/", i+1), strings.ToLower(name)
		a.ok(user, "POST", "people", fmt.Sprintf(`{"name":%q,"colour":"#ff7a1a","step_sensor":"sensor.example_steps","step_goal":3650000}`, name))
		a.ok(user, "PUT", "me", fmt.Sprintf(`{"person_id":%d}`, i+1))
		a.ok(user, "PUT", p+"household", `{"joined":true}`)
		a.ok(user, "PUT", p+"body", `{"on":true}`)
		a.ok(user, "PUT", p+"weekly-goals", `{"on":true}`)
		a.ok(user, "PUT", p+"weekly", `{"on":true,"ready_at":"20:00"}`)
		a.ok(user, "PUT", p+"journeys", `{"on":true,"step_mm":700}`)
		a.ok(user, "PUT", p+"home/reminders", `{"phone":"mobile_app_example_phone","steps":true,"steps_at":"19:00","streak":true,"streak_at":"21:00","summary":true}`)
	}
	return a
}

func (a *app) at(s string) {
	a.t.Helper()
	now, err := time.ParseInLocation("2006-01-02 15:04", s, day.Location())
	if err != nil {
		a.t.Fatal(err)
	}
	a.now = now
}

func (a *app) call(user, method, path, body string) (int, string) {
	r := httptest.NewRequest(method, "/api/", strings.NewReader(body))
	r.URL.Path, r.URL.RawQuery, _ = strings.Cut("/api/"+path, "?")
	r.RemoteAddr = "172.30.32.2:1234"
	r.Header.Set("X-Remote-User-Id", user)
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func (a *app) ok(user, method, path, body string) string {
	a.t.Helper()
	code, out := a.call(user, method, path, body)
	if code >= 300 {
		a.t.Fatalf("%s %s %s: %d %s", method, path, body, code, out)
	}
	return out
}

// get reads an answer into v.
func (a *app) get(path string, v any) {
	a.t.Helper()
	if err := json.Unmarshal([]byte(a.ok("ann", "GET", path, "")), v); err != nil {
		a.t.Fatalf("%s: %v", path, err)
	}
}

// writes has one request that works for every address that takes something. They are
// sent in this order, on 10 March 2027.
var writes = []struct{ route, path, body string }{
	{"POST /api/people", "people", `{"name":"Cleo","colour":"#338ced","step_sensor":"","distance_sensor":"","sleep_sensor":"","step_goal":4000000}`},
	{"PUT /api/people/{person_id}", "people/1", `{"name":"Ann","colour":"#338ced","step_sensor":"sensor.example_steps","distance_sensor":"","sleep_sensor":"","step_goal":4000000}`},
	{"PUT /api/me", "me", `{"person_id":1}`},
	{"PUT /api/people/{person}/running", "people/1/running", `{"running":true}`},
	{"PUT /api/people/{person}/units", "people/1/units", `{"distance_unit":"mi","weight_unit":"lb"}`},
	{"PUT /api/people/{person}/days-off-shown", "people/1/days-off-shown", `{"days_off":true}`},
	{"PUT /api/people/{person_id}/days/{date}", "people/1/days/2027-03-09", `{"steps":12000,"distance_km":9.5,"sleep_min":444}`},
	{"PUT /api/people/{person}/exercise-days/{date}/{exercise}", "people/1/exercise-days/2027-03-10/squats", `{"log":{"sets":[10,12],"total":null},"expected":{"sets":[],"total":null}}`},
	{"POST /api/people/{person}/exercises", "people/1/exercises", `{"name":"Bench press","unit":"weight","count_name":"","hint":"Slowly","tag":"strength","shown":true}`},
	{"PUT /api/people/{person}/exercises/{id}", "people/1/exercises/9", `{"name":"Bench","unit":"weight","count_name":"","hint":"","tag":"strength","shown":true}`},
	{"PUT /api/people/{person}/exercises/{id}/shown", "people/1/exercises/9/shown", `{"shown":true}`},
	{"PUT /api/people/{person}/exercises", "people/1/exercises", `{"ids":[2,1,3,4,5,6,7,8,9]}`},
	{"PUT /api/people/{person}/weekly-goals", "people/1/weekly-goals", `{"on":true}`},
	{"PUT /api/people/{person}/weekly-goals/{exercise}", "people/1/weekly-goals/7", `{"target":100}`},
	{"PUT /api/people/{person}/days-off", "people/1/days-off", `{"days":{"2027-03-08":"rest"}}`},
	{"POST /api/people/{person}/runs", "people/1/runs", `{"key":"run","date":"2027-03-10","distance_m":10000,"seconds":3300,"pulse":150,"note":"Rain"}`},
	{"PUT /api/people/{person}/runs/{id}", "people/1/runs/1", `{"key":"","date":"2027-03-09","distance_m":11000,"seconds":3400,"pulse":null,"note":""}`},
	{"POST /api/people/{person}/races", "people/1/races", `{"key":"race","name":"City run","date":"2027-05-01","distance_m":10000}`},
	{"PUT /api/people/{person}/races/{id}", "people/1/races/1", `{"key":"","name":"City run","date":"2027-05-02","distance_m":21097}`},
	{"PUT /api/people/{person}/body", "people/1/body", `{"on":true}`},
	{"PUT /api/people/{person}/body/{date}", "people/1/body/2027-03-09", `{"weight_g":80500,"waist_mm":900,"fat_permille":185}`},
	{"PUT /api/people/{person}/body/sensors", "people/1/body/sensors", `{"weight":"sensor.example_weight","fat":""}`},
	{"PUT /api/people/{person}/household", "people/1/household", `{"joined":true}`},
	{"POST /api/people/{person}/challenges", "people/1/challenges", `{"key":"c1","name":"March","mode":"together","measure":"run_km","target":100.5,"from":"2027-03-10","to":"2027-03-31","people":[2]}`},
	{"PUT /api/people/{person}/challenges/{id}", "people/1/challenges/1", `{"accept":true}`},
	{"PUT /api/people/{person}/css", "people/1/css", `{"css":":root { --accent: #338ced }"}`},
	{"PUT /api/people/{person}/journeys", "people/1/journeys", `{"on":true,"step_mm":720}`},
	{"POST /api/people/{person}/journeys", "people/1/journeys", `{"key":"j1","route":"warsaw-krakow","kind":"household","from":"2027-03-10","people":[2]}`},
	{"PUT /api/people/{person}/journeys/{id}", "people/1/journeys/1", `{"accept":true}`},
	{"POST /api/people/{person}/journey-places", "people/1/journey-places", `{"text":"Gdynia"}`},
	{"POST /api/people/{person}/journey-routes", "people/1/journey-routes", `{"key":"r1","start":{"name":"A","detail":"","lat":50,"lon":20},"end":{"name":"B","detail":"","lat":51,"lon":20}}`},
	{"POST /api/people/{person}/journey-files", "people/1/journey-files?key=f1&start=A&end=B", `<gpx><rte><rtept lat="50" lon="20"/><rtept lat="51" lon="20"/></rte></gpx>`},
	{"POST /api/people/{person}/journey-routes/{id}/milestones", "people/1/journey-routes/1/milestones", `{"text":""}`},
	{"PUT /api/people/{person}/journey-routes/{id}", "people/1/journey-routes/1", `{"name":"Hills","stops":[{"name":"A","at":0},{"name":"B","at":111195}]}`},
	{"POST /api/people/{person}/imports/check", "people/1/imports/check", `{"days":[{"date":"2027-02-01","steps":8000,"distance_km":6.1,"sleep_min":400}]}`},
	{"POST /api/people/{person}/imports", "people/1/imports", `{"key":"i1","source":"Apple Health","replace":false,"replace_corrected":false,"days":[{"date":"2027-02-01","steps":8000,"distance_km":6.1,"sleep_min":400}]}`},
	{"PUT /api/people/{person}/home/sensors", "people/1/home/sensors", `{"on":true}`},
	{"PUT /api/people/{person}/home/reminders", "people/1/home/reminders", `{"phone":"mobile_app_example_phone","steps":true,"steps_at":"19:00","streak":true,"streak_at":"21:00","summary":true}`},
	{"POST /api/people/{person}/home/test", "people/1/home/test", ``},
	{"PUT /api/people/{person}/weekly", "people/1/weekly", `{"on":true,"ready_at":"20:00"}`},
	{"PUT /api/people/{person}/weekly/seen", "people/1/weekly/seen", `{"week":"2027-03-01"}`},
	{"PUT /api/people/{person}/island", "people/1/island", `{"on":true}`},
	{"PUT /api/people/{person}/island/buildings/{exercise}", "people/1/island/buildings/7", `{"look":""}`},
	{"POST /api/people/{person}/island/treasures/{week}", "people/1/island/treasures/2027-03-01", ``},
	{"DELETE /api/people/{person}/challenges/{id}", "people/1/challenges/1", ``},
	{"DELETE /api/people/{person}/journeys/{id}", "people/1/journeys/1", ``},
	{"DELETE /api/people/{person}/journey-routes/{id}", "people/1/journey-routes/1", ``},
	{"DELETE /api/people/{person}/imports/{id}", "people/1/imports/1", ``},
	{"DELETE /api/people/{person}/runs/{id}", "people/1/runs/1", ``},
	{"DELETE /api/people/{person}/races/{id}", "people/1/races/1", ``},
	{"DELETE /api/people/{person}/body", "people/1/body", ``},
}

// refused are the requests above that may not work in a test, and why.
var refused = map[string]int{
	"POST /api/people/{person}/journey-places":          http.StatusForbidden, // the search is off
	"POST /api/people/{person}/journey-routes":          http.StatusForbidden,
	"POST /api/people/{person}/island/treasures/{week}": http.StatusConflict, // no finished hunt
}

// reads are the addresses that every screen is made of.
var reads = []struct{ route, path string }{
	{"GET /api/people", "people"},
	{"GET /api/me", "me"},
	{"GET /api/sensors", "sensors"},
	{"GET /api/journey-routes", "journey-routes"},
	{"GET /api/journey-routes/{route}/{file}", "journey-routes/warsaw-krakow/way"},
	{"GET /api/people/{person_id}/days", "people/1/days"},
	{"GET /api/people/{person_id}/sensor-status", "people/1/sensor-status"},
	{"GET /api/people/{person}/badges", "people/1/badges"},
	{"GET /api/people/{person}/body", "people/1/body"},
	{"GET /api/people/{person}/css", "people/1/css"},
	{"GET /api/people/{person}/days-off", "people/1/days-off"},
	{"GET /api/people/{person}/exercise-days/{date}", "people/1/exercise-days/2026-12-01"},
	{"GET /api/people/{person}/exercises", "people/1/exercises"},
	{"GET /api/people/{person}/export", "people/1/export"},
	{"GET /api/people/{person}/home", "people/1/home"},
	{"GET /api/people/{person}/household", "people/1/household"},
	{"GET /api/people/{person}/imports", "people/1/imports"},
	{"GET /api/people/{person}/island", "people/1/island"},
	{"GET /api/people/{person}/journeys", "people/1/journeys"},
	{"GET /api/people/{person}/progress", "people/1/progress"},
	{"GET /api/people/{person}/progress/{date}", "people/1/progress/2026-12-01"},
	{"GET /api/people/{person}/running", "people/1/running"},
	{"GET /api/people/{person}/weekly", "people/1/weekly"},
	{"GET /api/people/{person}/weekly-goals", "people/1/weekly-goals"},
	{"GET /api/people/{person}/weeks/{monday}", "people/1/weeks/2026-12-28"},
	{"GET /api/people/{person}/wrapped", "people/1/wrapped"},
}

// everyScreen fails if anything can no longer be opened.
func (a *app) everyScreen(when string) {
	a.t.Helper()
	for _, x := range reads {
		if code, out := a.call("ann", "GET", x.path, ""); code != 200 {
			a.t.Fatalf("%s: GET %s: %d %s", when, x.path, code, out)
		}
	}
}

// TestListsAreComplete finds the addresses in the code, so that a new one cannot be
// forgotten in the lists above.
func TestListsAreComplete(t *testing.T) {
	var listed, found []string
	for _, x := range writes {
		listed = append(listed, x.route)
	}
	for _, x := range reads {
		listed = append(listed, x.route)
	}
	// "GET /api/people/{person}/journey-routes/{id}/way" needs a route of the person's own.
	listed = append(listed, "GET /api/people/{person}/journey-routes/{id}/way")
	route := regexp.MustCompile(`HandleFunc\("([A-Z]+ /api/[^"]*)"`)
	if err := filepath.WalkDir("internal", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		body, err := os.ReadFile(path)
		for _, m := range route.FindAllStringSubmatch(string(body), -1) {
			found = append(found, m[1])
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	slices.Sort(listed)
	slices.Sort(found)
	if len(found) < 70 || !slices.Equal(listed, found) {
		t.Errorf("in the code:\n%s\nin the lists:\n%s", strings.Join(found, "\n"), strings.Join(listed, "\n"))
	}
}

// TestNonsenseIsRefused sends every address what no form would send. The app has to say
// no with a sentence, or take it and still open every screen afterwards.
func TestNonsenseIsRefused(t *testing.T) {
	values := []string{`null`, `true`, `""`, `" "`, `"2027-02-30"`, `"9999-12-31"`, `"\u0000"`, `"🏃\u200b'\"<b>"`, `-1`, `0`, `0.5`, `1e300`,
		`9223372036854775807`, `9223372036854775808`, `[]`, `[null]`, `{}`, `"` + strings.Repeat("x", 5000) + `"`}
	bodies := []string{``, `null`, `[]`, `{}`, `7`, `{"unknown":1}`, `{"`, `<xml>`, strings.Repeat(`[`, 20_000)}
	ids := []string{"0", "-1", "999", "x", "1.5", "99999999999999999999", "\x00", " ", "own-1", "2027-02-30", "0202-01-01", "9999-12-31", "10000-01-01"}

	a := newApp(t, "2027-03-10 12:00")
	check := func(method, path, body string) {
		t.Helper()
		code, out := a.call("ann", method, path, body)
		short := body[:min(len(body), 200)]
		if code == 424 { // Home Assistant or another server said no
			return
		}
		if code >= 500 || code == 0 {
			t.Errorf("%s %s %s: %d %s", method, path, short, code, out)
		}
		if code >= 400 {
			var said struct{ Error string }
			if err := json.Unmarshal([]byte(out), &said); err != nil || said.Error == "" {
				t.Errorf("%s %s %s: %d without a sentence: %q", method, path, short, code, out)
			}
			return
		}
		if method == "GET" {
			return
		}
		for _, x := range []string{"people", "people/1/progress", "people/1/household", "people/1/journeys", "people/1/island", "people/1/running", "people/1/export", "people/1/exercise-days/2027-03-10", "people/1/home"} {
			if code, out := a.call("ann", "GET", x, ""); code != 200 {
				t.Fatalf("after %s %s %s: GET %s: %d %s", method, path, short, x, code, out)
			}
		}
	}
	for _, w := range writes {
		method, _, _ := strings.Cut(w.route, " ")
		if method == "DELETE" {
			continue
		}
		for _, body := range bodies {
			check(method, w.path, body)
		}
		for _, body := range mutations(w.body, values) {
			check(method, w.path, body)
		}
	}
	for _, x := range writes {
		method, _, _ := strings.Cut(x.route, " ")
		parts := strings.Split(strings.TrimPrefix(x.path, "people/"), "/")
		for i := range parts {
			for _, id := range ids {
				changed := slices.Clone(parts)
				changed[i] = id
				check(method, "people/"+strings.Join(changed, "/"), x.body)
			}
		}
	}
	for _, x := range reads {
		for _, q := range []string{"date", "from", "to", "year"} {
			for _, id := range ids {
				check("GET", x.path+"?"+q+"="+id, "")
			}
		}
		parts := strings.Split(x.path, "/")
		for i := range parts {
			for _, id := range ids {
				changed := slices.Clone(parts)
				changed[i] = id
				check("GET", strings.Join(changed, "/"), "")
			}
		}
	}
	// Nothing of this got in the way of ordinary use.
	b := newApp(t, "2027-03-10 12:00")
	for _, w := range writes {
		method, _, _ := strings.Cut(w.route, " ")
		code, out := b.call("ann", method, w.path, w.body)
		if want := refused[w.route]; want != 0 && code != want || want == 0 && code >= 300 {
			t.Errorf("%s %s: %d %s", method, w.path, code, out)
		}
		b.everyScreen("after " + w.route)
	}
}

// mutations replaces every value inside a JSON text by each of the others, one at a time.
func mutations(body string, values []string) []string {
	var root any
	if json.Unmarshal([]byte(body), &root) != nil {
		return nil
	}
	var out []string
	keep := func(v string) {
		text, err := json.Marshal(root)
		if err != nil {
			panic(err)
		}
		out = append(out, strings.Replace(string(text), `"MARK"`, v, 1))
	}
	var walk func(any)
	walk = func(node any) {
		switch x := node.(type) {
		case map[string]any:
			for _, k := range slices.Sorted(keysOf(x)) {
				was := x[k]
				x[k] = "MARK"
				for _, v := range values {
					keep(v)
				}
				x[k] = was
				walk(was)
			}
		case []any:
			for i := range x {
				was := x[i]
				x[i] = "MARK"
				for _, v := range values {
					keep(v)
				}
				x[i] = was
				walk(was)
			}
		}
	}
	walk(root)
	return out
}

func keysOf(m map[string]any) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// TestLargestRecords fills a week with the most that every form accepts. The sums still
// have to fit everywhere.
func TestLargestRecords(t *testing.T) {
	a := newApp(t, "2027-12-20 12:00")
	a.ok("ann", "PUT", "people/1", `{"name":"Ann","colour":"#338ced","step_goal":100000000}`)
	units := []string{"reps", "seconds", "metres", "kilometres", "weight"}
	for i, unit := range units {
		a.ok("ann", "POST", "people/1/exercises", fmt.Sprintf(`{"name":"Most %s","unit":%q,"shown":true}`, unit, unit))
		most := 0
		for size := 1_000_000_000; size > 0; size /= 10 { // the limit, digit by digit
			for ; ; most += size {
				body := fmt.Sprintf(`{"log":{"sets":[%d]%s},"expected":{"sets":[]}}`, most+size, map[bool]string{true: `,"weights":[1000]`}[unit == "weight"])
				if code, _ := a.call("bob", "PUT", fmt.Sprintf("people/2/exercise-days/2020-01-01/own-%d", 9+i), body); code >= 300 && code != 409 {
					break
				}
			}
		}
		heaviest := 0
		for grams := 100_000; grams <= 100_000_000; grams *= 2 {
			body := fmt.Sprintf(`{"log":{"sets":[1],"weights":[%d]},"expected":{"sets":[]}}`, grams)
			if code, _ := a.call("bob", "PUT", fmt.Sprintf("people/2/exercise-days/2020-01-02/own-%d", 9+i), body); code < 300 || code == 409 {
				heaviest = grams
			}
		}
		sets, weights := []int{}, []int{}
		for range 20 {
			sets = append(sets, most)
			if unit == "weight" {
				weights = append(weights, heaviest)
			}
		}
		text, _ := json.Marshal(map[string]any{"log": map[string]any{"sets": sets, "weights": weights}, "expected": map[string]any{"sets": []int{}}})
		for d := range 14 {
			a.ok("ann", "PUT", fmt.Sprintf("people/1/exercise-days/%s/own-%d", day.Add("2027-12-07", d), 9+i), string(text))
		}
	}
	for d := range 13 {
		date := day.Add("2027-12-07", d)
		a.ok("ann", "PUT", "people/1/days/"+date, `{"steps":200000,"distance_km":300,"sleep_min":1440}`)
		a.ok("ann", "POST", "people/1/runs", fmt.Sprintf(`{"key":%q,"date":%q,"distance_m":300000,"seconds":172800,"note":%q}`, date, date, strings.Repeat("ż", 500)))
	}
	a.everyScreen("with the largest records")
}

// TestEveryTurnOfTheYear opens every screen around the days on which dates go wrong most
// easily: New Year, the leap day, both clock changes, and the first day of Wrapped.
func TestEveryTurnOfTheYear(t *testing.T) {
	for _, first := range []string{"2026-12-30", "2027-02-27", "2027-03-27", "2027-10-30", "2027-12-13", "2027-12-30", "2028-02-27", "2028-12-30"} {
		t.Run(first, func(t *testing.T) {
			t.Parallel()
			a := newApp(t, first+" 08:00")
			a.ok("ann", "POST", "people/1/journeys", fmt.Sprintf(`{"key":"solo","route":"warsaw-krakow","kind":"solo","from":%q,"people":[]}`, first))
			for i := range 5 {
				date := day.Add(first, i)
				for _, clock := range []string{"00:00", "02:30", "23:59"} {
					a.at(date + " " + clock)
					a.everyScreen(date + " " + clock)
					var p struct {
						Today string
						Days  []struct{ Date string }
					}
					a.get("people/1/progress", &p)
					if p.Today != date || p.Days[len(p.Days)-1].Date != date {
						t.Fatalf("at %s %s today is %s, and the graphs end on %s", date, clock, p.Today, p.Days[len(p.Days)-1].Date)
					}
				}
				a.ok("ann", "PUT", "people/1/exercise-days/"+date+"/squats", `{"log":{"sets":[10]},"expected":{"sets":[]}}`)
				if i > 0 {
					a.ok("ann", "PUT", "people/1/days/"+day.Add(date, -1), `{"steps":11000,"distance_km":8}`)
				}
				var p struct {
					Streaks struct{ Active, Exercise struct{ Current int } }
				}
				a.get("people/1/progress", &p)
				if p.Streaks.Active.Current != i+1 || p.Streaks.Exercise.Current != i+1 {
					t.Errorf("the streaks on %s are %+v, want %d", date, p.Streaks, i+1)
				}
			}
		})
	}
}

// TestScreensAgree adds up a year of invented records by itself and compares every
// screen that shows a sum of them.
func TestScreensAgree(t *testing.T) {
	a := newApp(t, "2027-12-20 12:00")
	const today = "2027-12-20"
	rnd := rand.New(rand.NewPCG(7, 2027))
	type sums struct {
		steps, squats, plank, runM int64
		runs, exerciseDays         int
	}
	perDay := map[string]sums{}
	for date := "2027-01-01"; date <= today; date = day.Add(date, 1) {
		var s sums
		if date < today && rnd.IntN(12) > 0 {
			s.steps = int64(2000 + rnd.IntN(16_000))
			a.ok("ann", "PUT", "people/1/days/"+date, fmt.Sprintf(`{"steps":%d}`, s.steps))
		}
		if rnd.IntN(3) == 0 {
			x, y := 5+rnd.IntN(20), 5+rnd.IntN(20)
			s.squats = int64(x + y)
			a.ok("ann", "PUT", "people/1/exercise-days/"+date+"/squats", fmt.Sprintf(`{"log":{"sets":[%d,%d]},"expected":{"sets":[]}}`, x, y))
		}
		if rnd.IntN(4) == 0 {
			s.plank = int64(20 + rnd.IntN(200))
			a.ok("ann", "PUT", "people/1/exercise-days/"+date+"/plank", fmt.Sprintf(`{"log":{"sets":[],"total":%d},"expected":{"sets":[]}}`, s.plank))
		}
		for range rnd.IntN(8) / 6 {
			m := int64(3000 + 100*rnd.IntN(90))
			s.runs, s.runM = s.runs+1, s.runM+m
			a.ok("ann", "POST", "people/1/runs", fmt.Sprintf(`{"key":%q,"date":%q,"distance_m":%d,"seconds":%d}`, fmt.Sprint(date, s.runs), date, m, m*36/100))
		}
		if s.squats+s.plank+s.runM > 0 {
			s.exerciseDays = 1
		}
		perDay[date] = s
	}
	between := func(from, to string) (n sums) {
		for date := from; date <= min(to, today); date = day.Add(date, 1) {
			s := perDay[date]
			n.steps, n.squats, n.plank, n.runM = n.steps+s.steps, n.squats+s.squats, n.plank+s.plank, n.runM+s.runM
			n.runs, n.exerciseDays = n.runs+s.runs, n.exerciseDays+s.exerciseDays
		}
		return n
	}
	same := func(what string, got, want any) {
		t.Helper()
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	year := between("2027-01-01", today)

	var progress struct {
		Days []struct {
			Date  string
			Steps int64
		}
		Exercises []struct {
			Slug string
			Days map[string]int64
		}
		Goal struct{ Done int64 }
	}
	a.get("people/1/progress", &progress)
	var steps int64
	for _, d := range progress.Days {
		steps += d.Steps
	}
	same("Progress, steps", steps, year.steps)
	same("Progress, the goal", progress.Goal.Done, year.steps)
	for _, x := range progress.Exercises {
		var sum int64
		for _, n := range x.Days {
			sum += n
		}
		same("Progress, "+x.Slug, sum, map[string]int64{"squats": year.squats, "plank": year.plank}[x.Slug])
	}

	for monday := "2026-12-28"; monday <= today; monday = day.Add(monday, 7) {
		var w struct {
			Steps        int64
			ExerciseDays int `json:"exercise_days"`
			Runs         int
			RunM         int64 `json:"run_m"`
			Exercises    []struct {
				Name  string
				Total int64
			}
		}
		a.get("people/1/weeks/"+monday, &w)
		want := between(monday, day.Add(monday, 6))
		same("the week of "+monday, fmt.Sprint(w.Steps, w.ExerciseDays, w.Runs, w.RunM), fmt.Sprint(want.steps, want.exerciseDays, want.runs, want.runM))
		for _, x := range w.Exercises {
			same(x.Name+" in the week of "+monday, x.Total, map[string]int64{"Squats": want.squats, "Plank": want.plank}[x.Name])
		}
	}

	var home struct {
		Periods []struct {
			ID, From, To string
			Rows         []struct {
				PersonID     int64    `json:"person_id"`
				Steps        *float64 `json:"steps"`
				ExerciseDays float64  `json:"exercise_days"`
				RunKm        float64  `json:"run_km"`
			}
		}
	}
	a.get("people/1/household", &home)
	same("the number of periods", len(home.Periods), 3)
	for _, p := range home.Periods {
		want := between(p.From, p.To)
		got := p.Rows[0]
		var steps float64
		if got.Steps != nil {
			steps = *got.Steps
		}
		same("Together, "+p.ID, fmt.Sprintf("%.0f %.0f %.1f", steps, got.ExerciseDays, got.RunKm), fmt.Sprintf("%d %d %.1f", want.steps, want.exerciseDays, float64(want.runM)/1000))
	}

	var wrapped struct{ Summary map[string]any }
	a.get("people/1/wrapped", &wrapped)
	text, _ := json.Marshal(wrapped.Summary)
	// Its cards are tested in their own package. Here the totals must appear in them.
	for what, n := range map[string]int64{"steps": year.steps, "squats": year.squats, "plank": year.plank, "metres run": year.runM} {
		if !regexp.MustCompile(fmt.Sprintf(`\D%d\D`, n)).Match(text) {
			t.Errorf("Wrapped does not show %d %s: %s", n, what, text)
		}
	}
	var island struct {
		Buildings []struct {
			Name   string
			Amount int64
		}
	}
	a.get("people/1/island", &island)
	for _, b := range island.Buildings {
		same("the island, "+b.Name, b.Amount, map[string]int64{"Squats": year.squats, "Plank": year.plank}[b.Name])
	}
}

// TestManyAtOnce lets two phones, a PC and the sensors save at the same moment. Nothing
// may be lost or answered with an error.
func TestManyAtOnce(t *testing.T) {
	a := newApp(t, "2027-03-10 12:00")
	const each = 25
	var all sync.WaitGroup
	for device := range 4 {
		for _, person := range []int{1, 2} {
			all.Go(func() {
				for i := range each {
					key := fmt.Sprint(device, "-", person, "-", i)
					for range 2 { // an answer got lost, so the page sends it again
						if code, out := a.call("ann", "POST", fmt.Sprintf("people/%d/runs", person), fmt.Sprintf(`{"key":%q,"date":"2027-03-10","distance_m":1000,"seconds":360}`, key)); code != 204 {
							t.Errorf("a run: %d %s", code, out)
						}
					}
					date := day.Add("2027-01-01", device*each%60+i%15)
					if code, out := a.call("ann", "PUT", fmt.Sprintf("people/%d/days/%s", person, date), `{"steps":9000}`); code != 200 {
						t.Errorf("a day: %d %s", code, out)
					}
					if code, out := a.call("ann", "GET", fmt.Sprintf("people/%d/progress", person), ""); code != 200 {
						t.Errorf("Progress: %d %s", code, out)
					}
				}
			})
		}
	}
	all.Wait()
	for _, person := range []int{1, 2} {
		var got struct{ Runs []struct{ ID int64 } }
		a.get(fmt.Sprintf("people/%d/running", person), &got)
		if len(got.Runs) != 4*each {
			t.Errorf("%d runs of person %d, want %d", len(got.Runs), person, 4*each)
		}
	}
	// Four phones change the same exercise from the same starting point: one wins, and
	// the others hear about it instead of overwriting.
	codes := make([]int, 4)
	for i := range codes {
		all.Go(func() {
			codes[i], _ = a.call("ann", "PUT", "people/1/exercise-days/2027-03-10/squats", fmt.Sprintf(`{"log":{"sets":[%d]},"expected":{"sets":[]}}`, 10+i))
		})
	}
	all.Wait()
	slices.Sort(codes)
	if !slices.Equal(codes, []int{200, 409, 409, 409}) {
		t.Errorf("four changes at once were answered with %v", codes)
	}
	var check string
	if err := a.db.QueryRow(`PRAGMA integrity_check`).Scan(&check); err != nil || check != "ok" {
		t.Errorf("integrity check: %s %v", check, err)
	}
}

// TestLargeRequestIsRefused keeps a mistake in the page from filling the memory.
func TestLargeRequestIsRefused(t *testing.T) {
	a := newApp(t, "2027-03-10 12:00")
	body := `{"css":"` + string(bytes.Repeat([]byte("a"), 2<<20)) + `"}`
	if code, out := a.call("ann", "PUT", "people/1/css", body); code != 400 {
		t.Errorf("two megabytes of CSS: %d %s", code, out)
	}
}
