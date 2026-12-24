package island

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

type home struct {
	t   *testing.T
	db  *sql.DB
	now time.Time
	mux http.Handler
}

func open(t *testing.T, today string) *home {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	h := &home{t: t, db: db}
	h.on(today)
	mux := http.NewServeMux()
	Register(mux, db, func() time.Time { return h.now })
	h.mux = ingress.Guard(ingress.SupervisorAddr, mux)
	h.exec(`INSERT INTO people (id, name, colour, island_seed, ha_user_id) VALUES (1, 'Ann', '#ffffff', 5, 'ann'), (2, 'Bob', '#ffffff', 5, NULL)`)
	return h
}

func (h *home) on(date string) {
	now, err := time.Parse("2006-01-02 15:04", date+" 12:00")
	if err != nil {
		h.t.Fatal(err)
	}
	h.now = now
}

func (h *home) exec(query string, args ...any) {
	h.t.Helper()
	if _, err := h.db.Exec(query, args...); err != nil {
		h.t.Fatal(err)
	}
}

func (h *home) call(user, method, path, body string) (int, answer) {
	h.t.Helper()
	r := httptest.NewRequest(method, "/api/people/"+path, strings.NewReader(body))
	r.RemoteAddr = "172.30.32.2:1234"
	r.Header.Set("X-Remote-User-Id", user)
	w := httptest.NewRecorder()
	h.mux.ServeHTTP(w, r)
	var a answer
	if w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
			h.t.Fatal(err)
		}
	}
	return w.Code, a
}

func (h *home) get(path string) answer {
	h.t.Helper()
	code, a := h.call("ann", "GET", path, "")
	if code != http.StatusOK {
		h.t.Fatalf("%s: status %d", path, code)
	}
	return a
}

func (h *home) steps(from string, days, steps int) {
	h.t.Helper()
	t, _ := time.Parse(time.DateOnly, from)
	for i := range days {
		h.exec(`INSERT INTO daily_metrics (person_id, date, steps_auto) VALUES (1, ?, ?)`, t.AddDate(0, 0, i).Format(time.DateOnly), steps)
	}
}

func find(a answer, id string) Find {
	for _, f := range a.Finds {
		if f.ID == id {
			return f
		}
	}
	return Find{}
}
func dates(a answer, id string) []string { return find(a, id).Dates }

func TestNothingCountsBeforeNewYear(t *testing.T) {
	h := open(t, "2026-12-31")
	h.steps("2026-12-01", 31, 9000)
	h.exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES (1, 1, '2026-12-30', 1, 300, '')`)
	a := h.get("1/island")
	if a.State != "waiting" || a.Year != 2027 || len(a.Days) != 0 || len(a.Buildings) != 0 || len(a.Towers) != 0 {
		t.Fatalf("before the start: %+v", a)
	}
	h.on("2027-01-01")
	a = h.get("1/island")
	if a.State != "growing" || len(a.Days) != 1 || a.Days[0].Kind != "" || len(a.Buildings) != 0 || len(a.Towers) != 0 {
		t.Fatalf("on the first day: %+v", a)
	}
	// Midnight is the one at home, not in UTC.
	h.now = time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC)
	if a = h.get("1/island"); a.State != "growing" || a.Today != "2027-01-01" {
		t.Errorf("half past midnight in Warsaw: %s, %s", a.State, a.Today)
	}
}

func TestYearsAreSeparateIslands(t *testing.T) {
	h := open(t, "2028-01-02")
	h.steps("2027-12-30", 4, 9000)
	a := h.get("1/island")
	if a.Year != 2028 || len(a.Days) != 2 || !reflect.DeepEqual(a.Years, []int{2028, 2027}) {
		t.Errorf("new year: %d, %d days, %v", a.Year, len(a.Days), a.Years)
	}
	a = h.get("1/island?year=2027")
	if a.State != "finished" || len(a.Days) != 365 || a.Days[364].Steps != 9000 || len(a.Titles) != 1 {
		t.Errorf("old year: %s, %d days, %+v", a.State, len(a.Days), a.Titles)
	}
	for _, year := range []string{"2026", "2029", "x"} {
		if code, _ := h.call("ann", "GET", "1/island?year="+year, ""); code != http.StatusBadRequest {
			t.Errorf("year %s: status %d", year, code)
		}
	}
}

func TestDaysBuildingsAndTowers(t *testing.T) {
	h := open(t, "2027-01-20")
	log := func(exercise int, date string, amount int, grams any) {
		h.exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, weight_g, created_at) VALUES (1, ?, ?, 1, ?, ?, '')`, exercise, date, amount, grams)
	}
	h.exec(`INSERT INTO exercises (id, slug, name, unit, count_name, position) VALUES (9, 'own-9', 'Bench', 'weight', '', 9), (10, 'own-10', 'Swim', 'reps', 'laps', 10)`)
	for d := 1; d <= 8; d++ { // a streak of 8 days
		log(1, time.Date(2027, 1, d, 0, 0, 0, 0, time.UTC).Format(time.DateOnly), 40, nil)
	}
	h.steps("2027-01-01", 1, 9000) // more walking than 40 push-ups
	log(9, "2027-01-10", 10, 60_000)
	log(10, "2027-01-10", 60, nil)
	h.exec(`INSERT INTO days_off VALUES (1, '2027-01-11', 'sick', 'ann')`)
	log(3, "2027-01-12", 90, nil)
	h.exec(`INSERT INTO runs (person_id, date, distance_m, seconds, client_key, created_at) VALUES (1, '2027-01-20', 5000, 1800, 'a', '')`)

	a := h.get("1/island")
	kinds := ""
	for _, d := range a.Days {
		kinds += (d.Kind + "-")[:1]
	}
	if kinds != "wsssssss-srs-------r" {
		t.Errorf("kinds: %s", kinds)
	}
	// 10 times 60 kg is worth 30 points, and laps none.
	if a.Days[9].Strength != 30 || a.Days[11].Strength != 45 {
		t.Errorf("strength: %d, %d", a.Days[9].Strength, a.Days[11].Strength)
	}
	want := []Tower{{"2027-01-01", "2027-01-08", 8, false}, {"2027-01-20", "2027-01-20", 1, true}}
	if !reflect.DeepEqual(a.Towers, want) {
		t.Errorf("towers: %+v", a.Towers)
	}
	push := a.Buildings[0]
	if push.Look != "fortress" || push.Amount != 320 || *push.Levels[1].Date != "2027-01-07" || push.Levels[2].Date != nil {
		t.Errorf("push-ups: %+v", push)
	}
	if b := a.Buildings[2]; b.Look != "forge" || b.Amount != 600_000 {
		t.Errorf("bench: %+v", b)
	}
	if b := a.Buildings[3]; b.Look != "observatory" || *b.Levels[1].Date != "2027-01-10" {
		t.Errorf("laps: %+v", b)
	}
	// Why a day was off is nobody's business, and running can be switched off.
	h.exec(`UPDATE people SET running = 0 WHERE id = 1`)
	a = h.get("1/island")
	if d := a.Days[19]; d.Run != 0 || d.Kind != "walk" || !d.Active {
		t.Errorf("a run of someone without running: %+v", d)
	}
	for _, id := range a.Possible {
		if id == "dolphins" || id == "serpent" || id == "statue" {
			t.Errorf("%s cannot be found without running or a goal", id)
		}
	}
}

func TestFinds(t *testing.T) {
	h := open(t, "2027-04-30")
	h.exec(`INSERT INTO step_goals VALUES (1, 2027, 1100000)`) // 3,014 a day
	h.steps("2026-12-10", 22, 12_000)                          // the record from before is 12,000
	h.steps("2027-01-01", 40, 10_000)                          // Friday 1 January to 9 February
	h.steps("2027-02-15", 60, 10_500)                          // after five quiet days, to 15 April
	h.exec(`UPDATE daily_metrics SET steps_auto = 12000 WHERE date = '2027-01-05'`)
	h.exec(`UPDATE daily_metrics SET steps_auto = 12001 WHERE date = '2027-01-06'`)
	a := h.get("1/island")
	for id, want := range map[string]Find{
		"whale":   {Dates: []string{"2027-01-06"}, Count: 1, Next: 2},
		"rainbow": {Dates: []string{"2027-02-15"}, Count: 1, Next: 2},
		"gold":    {Dates: []string{"2027-01-30", "2027-03-16", "2027-04-15"}, Count: 3, Next: 4},
		"stones":  {Dates: []string{"2027-01-30", "2027-03-06", "2027-04-05"}, Count: 100, Next: 120},
		// 13 full weeks, of which the 1st, 2nd, 4th, 6th, 9th and 12th give a star.
		"turtle":  {Dates: []string{"2027-01-10", "2027-01-17", "2027-01-31", "2027-02-21", "2027-03-14", "2027-04-04"}, Count: 13, Next: 16},
		"balloon": {Dates: []string{"2027-01-30", "2027-03-05", "2027-04-03"}, Count: 1_034_001, Next: 1_200_000},
		"statue":  {Dates: []string{"2027-01-11", "2027-01-20", "2027-01-28", "2027-02-05", "2027-02-20", "2027-02-28", "2027-03-13", "2027-03-27", "2027-04-09"}, Count: 94, Next: 100},
		"deer":    {},
	} {
		if got := find(a, id); !reflect.DeepEqual(got.Dates, want.Dates) || got.Count != want.Count || got.Next != want.Next {
			t.Errorf("%s: %+v, want %+v", id, got, want)
		}
	}
	h.exec(`UPDATE step_goals SET target = 1000000`)
	if got := find(h.get("1/island"), "statue"); len(got.Dates) != 10 || got.Dates[9] != "2027-04-12" || got.Next != 0 {
		t.Errorf("statue: %+v", got)
	}
	h.exec(`UPDATE step_goals SET target = 1034002`)
	if got := find(h.get("1/island"), "statue"); len(got.Dates) != 9 || got.Count != 99 {
		t.Errorf("one step short of the goal: %+v", got)
	}
}

func TestADayOffPausesAndBreaksNothing(t *testing.T) {
	days := []progress.Day{}
	for i := range 40 {
		d := progress.Day{Date: time.Date(2027, 1, 1+i, 0, 0, 0, 0, time.UTC).Format(time.DateOnly), RunM: 1000}
		if i%10 == 5 {
			d.RunM, d.Off = 0, true
		}
		days = append(days, d)
	}
	list := towers(days, "2027-02-09")
	if len(list) != 1 || list[0].Days != 36 || !list[0].Standing {
		t.Errorf("towers: %+v", list)
	}
	finds, _ := findAll(days, 2027, 0, map[string]int64{}, true)
	for _, f := range finds {
		if f.ID == "gold" && !reflect.DeepEqual(f.Dates, []string{"2027-02-02"}) || f.ID == "rainbow" {
			t.Errorf("%+v", f)
		}
	}
}

func TestOnlyTheOwnerChangesAnIsland(t *testing.T) {
	h := open(t, "2027-02-01")
	h.exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES (1, 1, '2027-01-30', 1, 30, '')`)
	for _, c := range []struct {
		user, path, body string
		want             int
	}{
		{"bob", "1/island", `{"on": false}`, 403},
		{"bob", "1/island/buildings/1", `{"look": "windmill"}`, 403},
		{"ann", "1/island", `{}`, 400},
		{"ann", "1/island/buildings/1", `{"look": "castle"}`, 400},
		{"ann", "1/island/buildings/1", `{}`, 400},
		{"ann", "1/island/buildings/99", `{"look": "windmill"}`, 404},
		{"ann", "9/island", `{"on": false}`, 404},
		{"ann", "1/island/buildings/1", `{"look": "windmill"}`, 200},
		{"ann", "1/island/buildings/1", `{"look": "train"}`, 200},
	} {
		if code, _ := h.call(c.user, "PUT", c.path, c.body); code != c.want {
			t.Errorf("%s PUT %s %s: %d, want %d", c.user, c.path, c.body, code, c.want)
		}
	}
	if b := h.get("1/island").Buildings[0]; b.Look != "train" || !b.Chosen {
		t.Errorf("chosen: %+v", b)
	}
	if _, a := h.call("ann", "PUT", "1/island/buildings/1", `{"look": ""}`); a.Buildings[0].Look != "fortress" || a.Buildings[0].Chosen {
		t.Errorf("usual again: %+v", a.Buildings[0])
	}
	if _, a := h.call("ann", "PUT", "1/island", `{"on": false}`); a.On || len(a.Days) != 0 {
		t.Errorf("switched off: %+v", a)
	}
	if _, a := h.call("ann", "PUT", "1/island", `{"on": true}`); !a.On || len(a.Buildings) != 1 {
		t.Errorf("switched on again: %+v", a)
	}
}

func TestTwoPeopleHaveDifferentSeeds(t *testing.T) {
	h := open(t, "2027-01-01")
	if a, b := h.get("1/island").Seed, h.get("2/island").Seed; a == b {
		t.Error("the same coast for two people")
	}
}

func TestTitles(t *testing.T) {
	h := open(t, "2027-03-05")
	h.steps("2027-01-01", 31, 9000)
	h.steps("2027-02-01", 4, 15_000)
	h.exec(`INSERT INTO step_goals VALUES (1, 2027, 1000000)`)
	want := []Title{{"2027-01", "unbroken", "walk"}, {"2027-02", "quiet", "walk"}}
	if a := h.get("1/island"); !reflect.DeepEqual(a.Titles, want) {
		t.Errorf("titles: %+v", a.Titles)
	}
}

// Without a step goal no walk is an active day, but a month of long walks is not a quiet one.
func TestLongWalksAreNotAQuietMonth(t *testing.T) {
	h := open(t, "2027-03-05")
	h.steps("2027-01-01", 31, 12_000)
	h.steps("2027-02-01", 28, 2000)
	want := []Title{{"2027-01", "steady", "walk"}, {"2027-02", "quiet", "walk"}}
	if a := h.get("1/island"); !reflect.DeepEqual(a.Titles, want) {
		t.Errorf("titles: %+v", a.Titles)
	}
}

func TestLongRunsAndExerciseRecords(t *testing.T) {
	h := open(t, "2027-03-31")
	run := func(date string, metres int) {
		h.exec(`INSERT INTO runs (person_id, date, distance_m, seconds, client_key, created_at) VALUES (1, ?, ?, 6000, ?, '')`, date, metres, date+strings.Repeat("x", metres%7))
	}
	run("2026-12-01", 5000)
	run("2026-12-02", 5000)
	run("2027-01-02", 6000) // only the third run
	run("2027-01-03", 21_096)
	run("2027-01-04", 15_000) // two runs of one day are not one long run
	run("2027-01-04", 15_001)
	run("2027-01-05", 21_097)
	for d := range 12 {
		h.exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES (1, 1, ?, NULL, 20, '')`,
			time.Date(2027, 2, 1+d, 0, 0, 0, 0, time.UTC).Format(time.DateOnly))
	}
	h.exec(`UPDATE exercise_entries SET amount = 21 WHERE date IN ('2027-02-10', '2027-02-12')`) // the 10th time is too early, and the 12th only as good
	a := h.get("1/island")
	for id, want := range map[string][]string{"dolphins": {"2027-01-03", "2027-01-05"}, "serpent": {"2027-01-05"}, "volcano": nil} {
		if got := dates(a, id); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, want %v", id, got, want)
		}
	}
	h.exec(`UPDATE exercise_entries SET amount = 22 WHERE date = '2027-02-12'`)
	if got := dates(h.get("1/island"), "volcano"); !reflect.DeepEqual(got, []string{"2027-02-12"}) {
		t.Errorf("volcano: %v", got)
	}
}
