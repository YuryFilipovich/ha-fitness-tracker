package island

import (
	"net/http"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
)

// span makes days from one date on. Each number is the steps of a day, and -1 a day without any.
func span(from string, steps ...int64) []progress.Day {
	days := []progress.Day{}
	for i, n := range steps {
		d := progress.Day{Date: day.Add(from, i), StepTarget: 8000}
		if n >= 0 {
			d.Steps = &n
		}
		days = append(days, d)
	}
	return days
}
func same(n int, steps int64) []int64 { return slices.Repeat([]int64{steps}, n) }

func TestAHuntForEveryFullWeek(t *testing.T) {
	for year := 2027; year <= 2040; year++ {
		first := strconv.Itoa(year) + "-01-01"
		all := span(first, same(daysFrom(first, strconv.Itoa(year+1)+"-01-01"), 9000)...)
		list := hunts(all, year, 7, true, nil, nil)
		if len(list) != 51 && len(list) != 52 {
			t.Fatalf("%d: %d hunts", year, len(list))
		}
		for i, h := range list {
			if h.Week != day.Monday(h.Week) || h.Week < first || day.Add(h.Week, 6) > all[len(all)-1].Date || i > 0 && h.Week != day.Add(list[i-1].Week, 7) {
				t.Errorf("%d: %+v", year, h)
			}
		}
		if day.Add(list[0].Week, -7) >= first || day.Add(list[len(list)-1].Week, 13) <= all[len(all)-1].Date {
			t.Errorf("%d: a week is missing", year)
		}
	}
	if list := hunts(span("2027-01-01", 1, 1, 1), 2027, 0, false, nil, nil); len(list) != 0 {
		t.Errorf("before the first Monday: %+v", list)
	}
}

func TestWhatAHuntAsksFor(t *testing.T) {
	usual := span("2027-02-01", same(28, 9000)...)
	for _, c := range []struct {
		name    string
		days    []progress.Day
		turn    int64
		running bool
		kind    string
		target  int64
	}{
		{"nothing known", nil, 5, true, "active", 3},
		{"steps", usual, 0, true, "steps", 60_000}, // 59,850
		{"one big day", usual, 1, true, "big", 11_500},
		{"active days", usual, 2, true, "active", 6}, // seven would leave no room
		{"it starts again", usual, 3, true, "steps", 60_000},
		{"too few days with steps", span("2027-02-01", same(6, 3000)...), 0, true, "active", 3},
		{"very few steps", span("2027-02-01", same(28, 100)...), 0, true, "steps", 14_000},
		{"very many steps", span("2027-02-01", same(28, 40_000)...), 1, true, "big", 20_000},
	} {
		if kind, target := task(c.days, c.turn, c.running, tagsOn(nil, "")); kind != c.kind || target != c.target {
			t.Errorf("%s: %s %d, want %s %d", c.name, kind, target, c.kind, c.target)
		}
	}
	runs := span("2027-02-01", same(28, -1)...)
	for i := range 28 {
		if i%4 == 0 {
			runs[i].RunM = 5200
		}
	}
	if kind, target := task(runs, 1, true, tagsOn(nil, "")); kind != "run" || target != 10_000 { // 36.4 km in four weeks
		t.Errorf("a runner: %s %d", kind, target)
	}
	for turn := range int64(6) {
		if kind, _ := task(runs, turn, false, tagsOn(nil, "")); kind == "run" {
			t.Error("a run is asked of someone without running")
		}
	}
}

func TestAHuntIsDoneOnTheDayOfItsTarget(t *testing.T) {
	days := span("2027-01-01", append(same(31, 8000), 10_000, 10_000, 20_000, 14_000, 0, 5000, 90_000)...) // the week from 1 February
	for turn, want := range map[int64]Hunt{
		0: {Kind: "steps", Target: 54_000, Amount: 149_000, Done: "2027-02-04"},
		1: {Kind: "big", Target: 10_000, Amount: 90_000, Done: "2027-02-01"},
		2: {Kind: "active", Target: 6, Amount: 5},
	} {
		list := hunts(days, 2027, turn-4+30, false, nil, nil) // the fifth hunt
		got := list[len(list)-1]
		want.Week = "2027-02-01"
		if (4+turn-4+30)%3 != turn%3 {
			t.Fatal("the test is wrong")
		}
		if got != want {
			t.Errorf("%+v, want %+v", got, want)
		}
	}
	// The Sunday steps that arrive on Monday do not change what the new week asks for.
	before := hunts(days, 2027, 0, false, nil, nil)
	late := int64(100_000)
	days[29].Steps, days[30].Steps = &late, &late
	after := hunts(days, 2027, 0, false, nil, nil)
	if a, b := before[len(before)-1], after[len(after)-1]; a != b {
		t.Errorf("%+v became %+v", a, b)
	}
}

func TestTreasures(t *testing.T) {
	h := open(t, "2027-01-15") // a Friday
	h.steps("2026-12-05", 41, 9000)
	h.exec(`UPDATE people SET ha_user_id = 'bob' WHERE id = 2`)
	a := h.get("1/island")
	if len(a.Hunts) != 2 || a.Hunts[0].Done == "" || a.Hunts[0].Opened {
		t.Fatalf("hunts: %+v", a.Hunts)
	}
	before := 0
	for _, f := range a.Finds {
		before += len(f.Dates)
	}
	for _, c := range []struct {
		user, path string
		want       int
	}{
		{"bob", "1/island/treasures/2027-01-04", http.StatusForbidden},
		{"ann", "1/island/treasures/2027-01-05", http.StatusNotFound}, // a Tuesday
		{"ann", "1/island/treasures/2027-01-18", http.StatusNotFound}, // next week
		{"ann", "1/island/treasures/2026-12-28", http.StatusNotFound},
		{"ann", "1/island/treasures/x", http.StatusNotFound},
		{"ann", "9/island/treasures/2027-01-04", http.StatusNotFound},
	} {
		if code, _ := h.call(c.user, "POST", c.path, ""); code != c.want {
			t.Errorf("%s %s: %d, want %d", c.user, c.path, code, c.want)
		}
	}
	// Two devices at once get the same treasure, and only one star.
	var wait sync.WaitGroup
	for range 4 {
		wait.Go(func() {
			if code, _ := h.call("ann", "POST", "1/island/treasures/2027-01-04", ""); code != http.StatusOK {
				t.Errorf("status %d", code)
			}
		})
	}
	wait.Wait()
	a = h.get("1/island")
	got := a.Hunts[0]
	after := 0
	for _, f := range a.Finds {
		after += len(f.Dates)
	}
	if !got.Opened || got.Find == "" || got.Find == "statue" || after != before+1 || !slices.Contains(dates(a, got.Find), got.Done) {
		t.Fatalf("%d stars became %d: %+v, %+v", before, after, got, a.Finds)
	}
	// It stays when the days are corrected, also without the steps that found it.
	h.exec(`DELETE FROM daily_metrics WHERE date >= '2027-01-01'`)
	a = h.get("1/island")
	if a.Hunts[0].Find != got.Find || a.Hunts[0].Done != got.Done || len(dates(a, got.Find)) != 1 {
		t.Errorf("after a correction: %+v, %+v", a.Hunts[0], a.Finds)
	}
	if code, _ := h.call("ann", "POST", "1/island/treasures/2027-01-11", ""); code != http.StatusConflict {
		t.Errorf("an unfinished hunt: %d", code)
	}
	// In the next year the old treasure can still be opened, and belongs to the old island.
	h.on("2028-02-01")
	h.steps("2027-01-11", 7, 30_000)
	if code, a := h.call("ann", "POST", "1/island/treasures/2027-01-11", ""); code != http.StatusOK || a.Year != 2027 || !a.Hunts[1].Opened {
		t.Errorf("a year later: %d, %d, %+v", code, a.Year, a.Hunts)
	}
}

func TestWhatATreasureHolds(t *testing.T) {
	all := possible(1_000_000, true)
	full := Find{Dates: make([]string, mostStars)}
	count := map[string]int{}
	for week := "2027-01-04"; week < "2060"; week = day.Add(week, 7) {
		full.ID = "whale"
		got := inside(all, []Find{full, {ID: "deer", Dates: []string{"2027-01-01"}}}, 99, week)
		if got != inside(all, []Find{full, {ID: "deer", Dates: []string{"2027-01-01"}}}, 99, week) {
			t.Fatal("the same chest holds something else")
		}
		count[got]++
	}
	if count["whale"] != 0 || count["statue"] != 0 || count[""] != 0 || len(count) != 9 || count["deer"] < 40 || count["deer"] > 170 {
		t.Errorf("held: %v", count)
	}
	finds := []Find{}
	for _, id := range all {
		if id != "statue" {
			finds = append(finds, Find{ID: id, Dates: full.Dates})
		}
	}
	if got := inside(all, finds, 99, "2027-12-20"); got != "" {
		t.Errorf("with everything legendary: %q", got)
	}
}

func TestNoFindHasMoreThanAllItsStars(t *testing.T) {
	dates := slices.Repeat([]string{"2027-05-01"}, 9)
	hunts := []Hunt{{Find: "whale", Done: "2027-02-03"}, {Find: "whale", Done: "2027-06-03"}, {Find: "serpent", Done: "2027-06-04"}, {}}
	got := withTreasures([]Find{{ID: "whale", Dates: dates, Count: 9, Next: 10}, {ID: "deer", Count: 3, Next: 25}}, hunts, []string{"whale", "deer"})
	if len(got) != 1 || len(got[0].Dates) != mostStars || got[0].Dates[0] != "2027-02-03" || got[0].Dates[9] != "2027-05-01" || got[0].Next != 0 {
		t.Errorf("%+v", got)
	}
}

func TestHuntsForATypeOfExercise(t *testing.T) {
	h := open(t, "2027-02-10") // a Wednesday
	h.exec(`INSERT INTO exercises (id, slug, name, unit, position) VALUES (9, 'own-9', 'Cycling', 'kilometres', 9);
		INSERT INTO exercise_tags (exercise_id, tag) VALUES (9, 'cardio')`)
	log := func(date string, exercise int) {
		t.Helper()
		h.exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, amount, created_at) VALUES (1, ?, ?, 20, '')`, exercise, date)
	}
	// The four weeks before the hunt of 8 February are 9 January to 5 February.
	for i := range 12 {
		log(day.Add("2027-01-10", i*2), 1) // push-ups
	}
	log("2027-01-12", 9)
	log("2027-01-08", 3) // a plank, one day too early
	kinds := func() map[string]Hunt {
		t.Helper()
		got := map[string]Hunt{}
		for seed := range 40 {
			h.exec(`UPDATE people SET island_seed = ? WHERE id = 1`, seed)
			a := h.get("1/island")
			now := a.Hunts[len(a.Hunts)-1]
			got[now.Kind] = now
			want := map[string][]string{"cardio": {"Cycling"}, "strength": {"Push-ups", "Bulgarian split squats", "Squats", "Wall sit"}}[now.Kind]
			if !slices.Equal(a.Counts, want) && len(a.Counts)+len(want) > 0 {
				t.Errorf("%s counts %v", now.Kind, a.Counts)
			}
		}
		return got
	}
	log("2027-02-08", 1)
	log("2027-02-09", 9)
	log("2027-02-09", 3)
	log("2027-02-10", 7)
	got := kinds()
	if s, c := got["strength"], got["cardio"]; s.Target != 3 || s.Amount != 2 || s.Done != "" || c.Target != 1 || c.Amount != 1 || c.Done != "2027-02-09" {
		t.Errorf("strength %+v, cardio %+v", s, c)
	}
	for _, never := range []string{"core", "stretch", "run", "steps"} {
		if _, ok := got[never]; ok {
			t.Errorf("asked for %s, which was not done in the four weeks", never)
		}
	}
	// A type that changes next Monday leaves the hunts that have begun alone.
	h.exec(`INSERT INTO exercise_tags VALUES (1, '2027-02-15', 'stretch')`)
	if again := kinds(); len(again) != len(got) || again["strength"] != got["strength"] {
		t.Errorf("%+v became %+v", got, again)
	}
	h.on("2027-02-15")
	asked := map[string]int64{}
	for seed := range 40 {
		h.exec(`UPDATE people SET island_seed = ? WHERE id = 1`, seed)
		a := h.get("1/island")
		now := a.Hunts[len(a.Hunts)-1]
		asked[now.Kind] = now.Target
	}
	if asked["stretch"] != 3 || asked["strength"] != 1 { // ten days of push-ups, and one of squats
		t.Errorf("the new week asks for %v", asked)
	}
}
