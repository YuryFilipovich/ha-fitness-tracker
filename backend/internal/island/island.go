// Package island turns a year of days into an island. It works out what was earned
// and when; how that looks is up to the screens.
//
// The rules:
//   - An island belongs to a year. The first one starts on 1 January 2027, and nothing
//     from before counts, except to know whether a record is really new.
//   - What grows only follows from the days, so a corrected day corrects the island.
//     Days without activity take nothing away, and neither does a broken streak.
//   - A day counts for whatever it was mostly made of: walking, running or strength.
//   - Every week of a streak adds a floor to a lighthouse. A day off pauses it, as it
//     does everywhere else. A streak of a week or more leaves its tower behind.
package island

import (
	"math"
	"strconv"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
)

// FirstYear is the year of the first island.
const FirstYear = 2027

// Day is what one date brings to the island.
type Day struct {
	Steps    int64  `json:"steps"`
	Run      int64  `json:"run"`      // metres
	Strength int64  `json:"strength"` // points: one for a repetition or for two seconds
	Kind     string `json:"kind"`     // walk, run, strength, rest, or empty if nothing was recorded
	Active   bool   `json:"active"`
}

// Tower is a streak within the year. Days counts the active days in it.
type Tower struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Days     int    `json:"days"`
	Standing bool   `json:"standing"` // the streak goes on, or lasted until the end of the year
}

// Find is something rare, with every day on which it was earned.
type Find struct {
	ID    string   `json:"id"`
	Dates []string `json:"dates"`
}

// Title is the name of the island after a finished month.
type Title struct {
	Month string `json:"month"` // 2027-01
	Trait string `json:"trait"`
	Land  string `json:"land"`
}

// Level is one size of a building. Date is the day it was reached, or nil.
type Level struct {
	At   int64   `json:"at"`
	Date *string `json:"date"`
}

const (
	walkDay     = 8000 // steps
	runDay      = 4000 // metres
	strengthDay = 100  // points
)

// points turns a day's exercises into strength. Distances and own counts, such as
// laps, have no common measure with repetitions, so they add none.
func points(d progress.Day, measures map[int64]measure) int64 {
	sum := 0.0
	for id, amount := range d.Amounts {
		sum += float64(amount) * measures[id].points
	}
	return int64(math.Round(sum))
}

type measure struct {
	unit   string
	points float64
}

func measureOf(unit, countName string) measure {
	m := measure{unit: unit}
	switch {
	case unit == "reps" && countName == "":
		m.points = 1
	case unit == "seconds":
		m.points = 0.5
	case unit == "weight":
		m.points = 1.0 / 20_000 // grams lifted: 20 kg once is one point
	}
	return m
}

// shares says how much of a usual day of walking, running and strength is in a day.
// The steps of a run are not counted as walking as well.
func (d Day) shares() (walk, run, strength float64) {
	return math.Max(0, float64(d.Steps)-float64(d.Run)) / walkDay, float64(d.Run) / runDay, float64(d.Strength) / strengthDay
}

func dayOf(d progress.Day, measures map[int64]measure, running bool) Day {
	out := Day{Strength: points(d, measures), Active: d.Active()}
	if d.Steps != nil {
		out.Steps = *d.Steps
	}
	if running {
		out.Run = d.RunM
	}
	walk, run, strength := out.shares()
	switch {
	case run > 0 && run >= walk && run >= strength:
		out.Kind = "run"
	case strength > 0 && strength >= walk:
		out.Kind = "strength"
	case walk > 0 || out.Active:
		out.Kind = "walk"
	case d.Off:
		out.Kind = "rest"
	}
	return out
}

// towers finds the streaks. today is empty for a year that is over.
func towers(days []progress.Day, today string) []Tower {
	list := []Tower{}
	var open *Tower
	for _, d := range days {
		switch {
		case d.Active():
			if open == nil {
				open = &Tower{From: d.Date}
			}
			open.Days++
			open.To = d.Date
		case progress.Gap(d, today) && open != nil:
			if open.Days >= 7 {
				list = append(list, *open)
			}
			open = nil
		}
	}
	if open != nil {
		open.Standing = true
		list = append(list, *open)
	}
	return list
}

// levels are the amounts at which a building gets bigger, in the unit of the exercise.
var levels = map[string][5]int64{
	"reps":       {1, 250, 1000, 3000, 8000},
	"own":        {1, 50, 200, 600, 1500}, // laps and other own counts
	"seconds":    {1, 20 * 60, 75 * 60, 4 * 3600, 10 * 3600},
	"metres":     {1, 5000, 20_000, 60_000, 150_000},
	"kilometres": {1, 50_000, 200_000, 600_000, 1_500_000},
	"weight":     {1, 5_000_000, 20_000_000, 75_000_000, 200_000_000}, // grams
}

// grow finds the day of each level of a building, the total and the first day.
func grow(days []progress.Day, exercise int64, at [5]int64) (list []Level, amount int64, since string) {
	list = make([]Level, len(at))
	for i, a := range at {
		list[i].At = a
	}
	for _, d := range days {
		n := d.Amounts[exercise]
		if n == 0 {
			continue
		}
		if since == "" {
			since = d.Date
		}
		amount += n
		for i := range list {
			if list[i].Date == nil && amount >= list[i].At {
				list[i].Date = &d.Date
			}
		}
	}
	return list, amount, since
}

const (
	stepsBefore    = 14 // days with steps before a new record means something
	runsBefore     = 3
	exerciseBefore = 10 // days with the same exercise
	comeback       = 3  // quiet days
	halfMarathon   = 21_097
)

// findAll looks for rare things in a year. all holds every day since the first record,
// up to the last one of the year; longest is the longest single run of each date.
func findAll(all []progress.Day, year int, goal int64, longest map[string]int64, running bool) []Find {
	first := strconv.Itoa(year) + "-01-01"
	dates := map[string][]string{}
	add := func(id, date string) { dates[id] = append(dates[id], date) }

	var bestSteps, steps int64
	var bestRun int64
	stepDays, runDays, quiet, active, exercised, streak := 0, 0, 0, 0, 0, 0
	seen, week := false, 0
	best, times := map[int64]int64{}, map[int64]int{}
	for _, d := range all {
		in := d.Date >= first
		if d.Steps != nil && *d.Steps > 0 {
			if in && stepDays >= stepsBefore && *d.Steps > bestSteps {
				add("whale", d.Date)
			}
			bestSteps = max(bestSteps, *d.Steps)
			stepDays++
		}
		if run := longest[d.Date]; run > 0 && running {
			if in && runDays >= runsBefore && run > bestRun {
				add("dolphins", d.Date)
			}
			if in && run >= halfMarathon {
				add("serpent", d.Date)
			}
			bestRun = max(bestRun, run)
			runDays++
		}
		record := false
		for id, amount := range d.Amounts {
			record = record || times[id] >= exerciseBefore && amount > best[id]
			best[id] = max(best[id], amount)
			times[id]++
		}
		if in && record {
			add("volcano", d.Date)
		}
		if d.Active() {
			if in && seen && quiet >= comeback {
				add("rainbow", d.Date)
			}
			seen, quiet = true, 0
		} else {
			quiet++
		}
		if !in {
			continue
		}

		before := steps
		if d.Steps != nil {
			steps += *d.Steps
		}
		if steps/1_000_000 > before/1_000_000 {
			add("balloon", d.Date)
		}
		if goal > 0 && before < goal && steps >= goal {
			add("statue", d.Date)
		}
		t, _ := time.Parse(time.DateOnly, d.Date)
		if t.Weekday() == time.Monday {
			week = 0
		}
		if !d.Active() {
			// The last day can be today, which is not over. Nothing follows it, so it
			// does not matter that it ends the count here.
			if !d.Off {
				streak = 0
			}
			continue
		}
		active++
		streak++
		week++
		if week == 7 && t.Weekday() == time.Sunday {
			add("turtle", d.Date)
		}
		if streak == 30 {
			add("chest", d.Date)
		}
		if active%100 == 0 {
			add("stones", d.Date)
		}
		if d.Exercised() {
			exercised++
			if exercised%50 == 0 {
				add("deer", d.Date)
			}
		}
	}
	list := []Find{}
	for _, id := range possible(goal, running) {
		if dates[id] != nil {
			list = append(list, Find{id, dates[id]})
		}
	}
	return list
}

// possible lists what someone can find, in the order in which it is shown.
func possible(goal int64, running bool) []string {
	list := []string{"rainbow", "turtle", "whale"}
	if running {
		list = append(list, "dolphins")
	}
	list = append(list, "volcano", "chest", "deer", "stones", "balloon")
	if running {
		list = append(list, "serpent")
	}
	if goal > 0 {
		list = append(list, "statue")
	}
	return list
}

// titles names every finished month. today is empty for a year that is over.
func titles(days []progress.Day, island []Day, finds []Find, today string) []Title {
	records := map[string]bool{}
	for _, f := range finds {
		if f.ID == "whale" || f.ID == "dolphins" || f.ID == "volcano" {
			for _, date := range f.Dates {
				records[date[:7]] = true
			}
		}
	}
	list := []Title{}
	last, trait := 0.0, ""
	for from := 0; from < len(days); {
		month := days[from].Date[:7]
		to := from
		for to < len(days) && days[to].Date[:7] == month {
			to++
		}
		if today != "" && month >= today[:7] {
			break
		}
		t, effort := title(days[from:to], island[from:to], records[month], last, trait)
		if t.Trait != "" {
			t.Month = month
			list = append(list, t)
		}
		last, trait = effort, t.Trait
		from = to
	}
	return list
}

// title names one month, and returns how much was done in it on an average day. Where
// more than one trait fits, it takes one that the month before did not have.
func title(days []progress.Day, island []Day, record bool, before float64, not string) (Title, float64) {
	var walk, run, strength, weekend, squares float64
	active, full, recorded := 0, 0, 0
	each := make([]float64, len(days))
	for i, d := range island {
		w, r, s := d.shares()
		walk, run, strength = walk+w, run+r, strength+s
		each[i] = w + r + s
		if d.Active {
			active++
		}
		// A usual day of walking is no quiet day, also below the step target or without one.
		if d.Active || each[i] >= 1 {
			full++
		}
		if d.Kind != "" {
			recorded++
		}
		if t, _ := time.Parse(time.DateOnly, days[i].Date); t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
			weekend += each[i]
		}
	}
	sum := walk + run + strength
	if recorded == 0 || sum == 0 {
		return Title{}, 0
	}
	average := sum / float64(len(days))
	for _, e := range each {
		squares += (e - average) * (e - average)
	}
	spread := math.Sqrt(squares/float64(len(days))) / average

	t := Title{Land: "mixed"}
	switch top := math.Max(walk, math.Max(run, strength)); {
	case top < sum*0.45:
	case top == run:
		t.Land = "run"
	case top == strength:
		t.Land = "strength"
	default:
		t.Land = "walk"
	}
	for _, fits := range []struct {
		trait string
		ok    bool
	}{
		{"unbroken", active == len(days)},
		{"quiet", full*3 < len(days)},
		{"rising", before > 0 && average >= before*1.25},
		{"weekend", weekend >= sum*0.45},
		{"record", record},
		{"steady", spread < 0.3},
		{"stormy", spread > 0.75},
		{"bright", full*2 >= len(days)},
	} {
		if fits.ok && (t.Trait == "" || t.Trait == not) {
			t.Trait = fits.trait
		}
	}
	if t.Trait == "" {
		t.Trait = "calm"
	}
	return t, average
}
