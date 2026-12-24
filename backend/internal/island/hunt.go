package island

import (
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/exercises"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
)

// Hunt is the treasure hunt of one week. Every week that lies in the year from Monday to
// Sunday has one. What it asks for follows from the four weeks up to the Friday before it:
// the weekend is left out, because a phone may send its last steps on the Monday.
type Hunt struct {
	Week   string `json:"week"` // the Monday
	Kind   string `json:"kind"` // steps, exercise, big, active, run or a type of exercise
	Target int64  `json:"target"`
	Amount int64  `json:"amount"`
	// Done is the day on which the target was reached, or empty.
	Done   string `json:"done"`
	Opened bool   `json:"opened"`
	// Find is what the opened treasure held, or empty if there was nothing left to find.
	Find string `json:"find"`
}

type treasure struct{ date, find string }

// hunts lists the hunts that have begun, the oldest first. all holds every day up to the
// newest one, without a gap.
func hunts(all []progress.Day, year int, seed int64, running bool, tags exercises.Tags, opened map[string]treasure) []Hunt {
	list := []Hunt{}
	if len(all) == 0 {
		return list
	}
	first, last := all[0].Date, all[len(all)-1].Date
	between := func(from, to string) []progress.Day {
		if to < first || from > last {
			return nil
		}
		return all[daysFrom(first, max(from, first)) : daysFrom(first, min(to, last))+1]
	}
	week := day.Monday(strconv.Itoa(year) + "-01-07") // the first Monday of the year
	end := strconv.Itoa(year) + "-12-31"
	for i := 0; week <= last && day.Add(week, 6) <= end; i, week = i+1, day.Add(week, 7) {
		h := Hunt{Week: week}
		of := tagsOn(tags, week)
		h.Kind, h.Target = task(between(day.Add(week, -30), day.Add(week, -3)), int64(i)+seed, running, of)
		for _, d := range between(week, day.Add(week, 6)) {
			h.count(d, running, of)
			if h.Done == "" && h.Amount >= h.Target {
				h.Done = d.Date
			}
		}
		if t, ok := opened[week]; ok {
			h.Opened, h.Done, h.Find = true, t.date, t.find
		}
		list = append(list, h)
	}
	return list
}

// tagsOn tells which types of exercise were done on a day, by the types that count in the
// week of a hunt.
func tagsOn(tags exercises.Tags, week string) func(d progress.Day, tag string) bool {
	return func(d progress.Day, tag string) bool {
		for id := range d.Amounts {
			if tags.On(id, week) == tag {
				return true
			}
		}
		return false
	}
}

func (h *Hunt) count(d progress.Day, running bool, of func(progress.Day, string) bool) {
	switch {
	case h.Kind == "steps" && d.Steps != nil:
		h.Amount += *d.Steps
	case h.Kind == "big" && d.Steps != nil:
		h.Amount = max(h.Amount, *d.Steps)
	case h.Kind == "exercise" && d.Exercised(), h.Kind == "active" && d.Active(), of(d, h.Kind):
		h.Amount++
	case h.Kind == "run" && running:
		h.Amount += d.RunM
	}
}

// task chooses what a hunt asks for: about as much as in a usual week before it. The kinds
// that fit someone take turns.
func task(before []progress.Day, turn int64, running bool, of func(progress.Day, string) bool) (kind string, target int64) {
	var steps, metres int64
	stepDays, exercised, active := 0, 0, 0
	tagged := map[string]int{}
	for _, d := range before {
		if d.Steps != nil && *d.Steps > 0 {
			steps += *d.Steps
			stepDays++
		}
		if d.Exercised() {
			exercised++
		}
		if d.Active() {
			active++
		}
		if running {
			metres += d.RunM
		}
		for _, tag := range exercises.TagNames {
			if of(d, tag) {
				tagged[tag]++
			}
		}
	}
	type choice struct {
		kind   string
		target int64
	}
	fits := []choice{}
	// A type of exercise is only asked of someone who does it, and once a week is enough.
	addTag := func(tag string) {
		if n := tagged[tag]; n > 0 {
			fits = append(fits, choice{tag, upTo(math.Round(float64(n)/4), 1, 1, 5)})
		}
	}
	usual := float64(steps) / float64(max(stepDays, 1))
	if stepDays >= 7 {
		fits = append(fits, choice{"steps", upTo(usual*7*0.95, 1000, 14_000, 84_000)})
	}
	addTag("strength")
	if stepDays >= 7 {
		fits = append(fits, choice{"big", upTo(usual*1.25, 500, 4000, 20_000)})
	}
	addTag("core")
	if active > 0 {
		fits = append(fits, choice{"active", upTo(math.Round(float64(active)/4), 1, 3, 6)})
	}
	addTag("cardio")
	if metres > 0 {
		fits = append(fits, choice{"run", upTo(float64(metres)/4, 1000, 3000, 60_000)})
	}
	addTag("stretch")
	if exercised >= 6 { // someone who does it once a week is not asked for more
		fits = append(fits, choice{"exercise", upTo(math.Round(float64(exercised)/4), 1, 2, 5)})
	}
	if len(fits) == 0 {
		return "active", 3
	}
	c := fits[turn%int64(len(fits))]
	return c.kind, c.target
}

// upTo rounds up to a multiple of step and keeps the result between two limits.
func upTo(v float64, step, low, high int64) int64 {
	return min(max(int64(math.Ceil(v/float64(step)-1e-9))*step, low), high)
}

func daysFrom(from, to string) int {
	a, _ := time.Parse(time.DateOnly, from)
	b, _ := time.Parse(time.DateOnly, to)
	return int(b.Sub(a).Hours() / 24)
}

// inside picks the find that a treasure holds a star for: one that still misses stars, and
// twice as often one that is not there yet. The same chest always holds the same, however
// often it is asked for. The statue stands for the year's steps, so no treasure helps it.
func inside(possible []string, finds []Find, seed int64, week string) string {
	stars := map[string]int{}
	for _, f := range finds {
		stars[f.ID] = len(f.Dates)
	}
	pool := []string{}
	for _, id := range possible {
		switch n := stars[id]; {
		case id == "statue" || n >= mostStars:
		case n == 0:
			pool = append(pool, id, id)
		default:
			pool = append(pool, id)
		}
	}
	if len(pool) == 0 {
		return ""
	}
	rnd := rand.New(rand.NewPCG(uint64(seed), uint64(daysFrom(day.First, week))))
	return pool[rnd.IntN(len(pool))]
}

// withTreasures adds the stars from opened treasures to the earned ones, and leaves out
// what has none.
func withTreasures(finds []Find, hunts []Hunt, possible []string) []Find {
	byID := map[string]Find{}
	for _, f := range finds {
		byID[f.ID] = f
	}
	for _, h := range hunts {
		if h.Find == "" {
			continue
		}
		f, ok := byID[h.Find]
		if !ok {
			f = Find{ID: h.Find, Next: milestones[h.Find][0]}
		}
		f.Dates = append(slices.Clone(f.Dates), h.Done)
		byID[h.Find] = f
	}
	list := []Find{}
	for _, id := range possible {
		f, ok := byID[id]
		if !ok || len(f.Dates) == 0 {
			continue
		}
		slices.Sort(f.Dates)
		if len(f.Dates) >= mostStars {
			f.Dates, f.Next = f.Dates[:mostStars], 0
		}
		list = append(list, f)
	}
	return list
}
