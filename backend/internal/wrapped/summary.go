// Package wrapped turns one year of records into the figures for the year-end
// cards. Nothing is stored: a corrected day changes the cards at once.
package wrapped

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/running"
)

// Fewer recorded days than this say nothing about a typical Monday.
const minDaysForWeekdays = 28

// Summary is one person's year. A part is null when nothing was recorded for it,
// and its card is then left out.
type Summary struct {
	Year int `json:"year"`
	// From and To are the days that are counted. To is today during the year.
	From      string     `json:"from"`
	To        string     `json:"to"`
	Complete  bool       `json:"complete"` // the year is over
	Days      int        `json:"days"`     // calendar days from From to To
	Steps     *Steps     `json:"steps"`
	Distance  *Distance  `json:"distance"`
	Sleep     *Sleep     `json:"sleep"`
	Exercises *Exercises `json:"exercises"`
	Runs      *Runs      `json:"runs"`
	Active    *Active    `json:"active"`
	// Missing lists finished days without a step count, so that they can be typed
	// in before the year is wrapped up. Empty if steps were never recorded.
	Missing []string `json:"missing"`
}

type Steps struct {
	Total   int64          `json:"total"`
	Days    int            `json:"days"` // days with a step count
	Average int64          `json:"average"`
	Best    *progress.Best `json:"best"`
	Goal    *int64         `json:"goal"`
	GoalMet *string        `json:"goal_met"` // the date the year's goal was reached
	// Months has twelve totals. Null is a month without a single count.
	Months [12]*int64 `json:"months"`
	// Weekdays holds the average from Monday to Sunday, or null early in the year.
	Weekdays *[7]int64 `json:"weekdays"`
	// Daily has one count per counted day, null without a record.
	Daily []*int64 `json:"daily"`
}

type Distance struct {
	TotalKm float64        `json:"total_km"`
	Best    *progress.Best `json:"best"`
}

type Sleep struct {
	Nights     int            `json:"nights"`
	AverageMin int64          `json:"average_min"`
	Longest    *progress.Best `json:"longest"`
	// Months has twelve averages in minutes.
	Months [12]*int64 `json:"months"`
}

type Exercises struct {
	Reps    int64 `json:"reps"` // not what people count under another name
	Seconds int64 `json:"seconds"`
	Days    int   `json:"days"` // days with an exercise or a run, as for streaks
	// Items are the exercises that were done, most frequent first.
	Items []Item `json:"items"`
}

type Runs struct {
	Count   int      `json:"count"`
	Days    int      `json:"days"`
	Metres  int64    `json:"metres"`
	Seconds int64    `json:"seconds"`
	Longest RunBest  `json:"longest"`
	Daily   []int64  `json:"daily"` // metres per counted day
	Race    *RaceRun `json:"race"`  // the longest race that was finished
}

type RunBest struct {
	Date   string `json:"date"`
	Metres int64  `json:"metres"`
}

type RaceRun struct {
	Name    string `json:"name"`
	Date    string `json:"date"`
	Metres  int64  `json:"metres"` // as run, not as announced
	Seconds int64  `json:"seconds"`
}

type Item struct {
	Slug    string        `json:"slug"`
	Name    string        `json:"name"`
	Unit    string        `json:"unit"`
	Counted string        `json:"count_name"`
	Total   int64         `json:"total"` // grams lifted, if there are weights
	Days    int           `json:"days"`
	BestDay progress.Best `json:"best_day"`
	// BestSet is null if only day totals were entered. With weights it is the
	// heaviest set, in grams.
	BestSet *progress.Best `json:"best_set"`
}

type Active struct {
	Days int `json:"days"`
	// Calendar has one character per counted day: "0" neither, "1" step target
	// met, "2" exercised, "3" both.
	Calendar string `json:"calendar"`
	// Longest is the longest run of active days within the year.
	Longest Streak `json:"longest"`
}

type Streak struct {
	From string `json:"from"`
	To   string `json:"to"`
	Days int    `json:"days"`
}

// entry is one logged set, or a day's total when set is false.
type entry struct {
	slug, name, unit, counted string
	date                      string
	set                       bool
	amount, grams             int64 // grams is 0 without a weight
}

// period returns the first and last day that count for year on the date today, or
// false if the year has not started.
func period(year int, today string) (from, to string, ok bool) {
	from = time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	to = time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	return from, min(to, today), today >= from
}

// summarize expects every date of the period in days, and entries in order of date.
// Runs and races outside the period are left out.
func summarize(year int, today string, goal *int64, days []progress.Day, entries []entry, runs []running.Run, races []running.Race) Summary {
	s := Summary{Year: year, From: days[0].Date, To: days[len(days)-1].Date, Days: len(days), Missing: []string{}}
	s.Complete = s.To < today
	s.Exercises = exercises(entries)
	s.Runs = sumRuns(days, runs, races)
	if s.Exercises != nil {
		for _, d := range days {
			if d.Exercised() {
				s.Exercises.Days++
			}
		}
	}

	steps, distance, sleep, active := Steps{Goal: goal}, Distance{}, Sleep{}, Active{}
	var weekdaySum, weekdayDays [7]int64
	var sleepSum int64
	var sleepSums, sleepNights [12]int64
	var calendar []byte
	var missing []string

	for _, d := range days {
		t, _ := time.Parse(time.DateOnly, d.Date)
		month := int(t.Month()) - 1
		steps.Daily = append(steps.Daily, d.Steps)
		if d.Steps != nil {
			steps.Total += *d.Steps
			steps.Days++
			if steps.Months[month] == nil {
				steps.Months[month] = new(int64)
			}
			*steps.Months[month] += *d.Steps
			weekday := (int(t.Weekday()) + 6) % 7
			weekdaySum[weekday] += *d.Steps
			weekdayDays[weekday]++
			if goal != nil && steps.GoalMet == nil && steps.Total >= *goal {
				steps.GoalMet = &d.Date
			}
		} else if d.Date < today {
			missing = append(missing, d.Date)
		}
		if d.DistanceKm != nil {
			distance.TotalKm += *d.DistanceKm
		}
		if d.SleepMin != nil {
			sleep.Nights++
			sleepSum += *d.SleepMin
			sleepSums[month] += *d.SleepMin
			sleepNights[month]++
		}

		mark := byte('0')
		if d.StepTargetMet() {
			mark++
		}
		if d.Exercised() {
			mark += 2
		}
		calendar = append(calendar, mark)
		if d.Active() {
			active.Days++
		}
	}

	if steps.Total > 0 {
		steps.Average = average(steps.Total, int64(steps.Days))
		steps.Best = progress.FindBest(days, progress.StepsOf)
		if steps.Days >= minDaysForWeekdays && !slices.Contains(weekdayDays[:], 0) {
			steps.Weekdays = &[7]int64{}
			for i := range weekdaySum {
				steps.Weekdays[i] = average(weekdaySum[i], weekdayDays[i])
			}
		}
		s.Steps = &steps
		s.Missing = append(s.Missing, missing...)
	}
	if distance.TotalKm > 0 {
		distance.TotalKm = math.Round(distance.TotalKm*10) / 10
		distance.Best = progress.FindBest(days, progress.DistanceOf)
		s.Distance = &distance
	}
	if sleep.Nights > 0 {
		sleep.AverageMin = average(sleepSum, int64(sleep.Nights))
		sleep.Longest = progress.FindBest(days, func(d progress.Day) float64 {
			if d.SleepMin == nil {
				return 0
			}
			return float64(*d.SleepMin)
		})
		for i, nights := range sleepNights {
			if nights > 0 {
				sleep.Months[i] = new(average(sleepSums[i], nights))
			}
		}
		s.Sleep = &sleep
	}
	if active.Days > 0 {
		active.Calendar = string(calendar)
		best := progress.FindStreak(days, today, progress.Day.Active)
		active.Longest = Streak{best.BestFrom, best.BestTo, best.Best}
		s.Active = &active
	}
	return s
}

// sumRuns adds up the runs within days, or returns nil if there are none.
func sumRuns(days []progress.Day, runs []running.Run, races []running.Race) *Runs {
	from, to := days[0].Date, days[len(days)-1].Date
	x := Runs{}
	for _, d := range days {
		x.Daily = append(x.Daily, d.RunM)
		if d.RunM > 0 {
			x.Days++
		}
	}
	for _, r := range runs {
		if r.Date < from || r.Date > to {
			continue
		}
		x.Count++
		x.Metres += r.DistanceM
		x.Seconds += r.Seconds
		// Runs come newest first. Of equally long ones the first run counts.
		if r.DistanceM >= x.Longest.Metres {
			x.Longest = RunBest{r.Date, r.DistanceM}
		}
		for _, race := range races {
			// The same rule as on the Running screen: a run on the day of the race
			// that covers the distance, allowing for GPS error.
			finished := r.Date == race.Date && float64(r.DistanceM) >= float64(race.DistanceM)*0.97
			if finished && (x.Race == nil || r.DistanceM > x.Race.Metres) {
				x.Race = &RaceRun{race.Name, r.Date, r.DistanceM, r.Seconds}
			}
		}
	}
	if x.Count == 0 {
		return nil
	}
	return &x
}

// exercises adds up the entries, or returns nil if there are none. Days is left
// to the caller, because runs count too.
func exercises(entries []entry) *Exercises {
	type dayOf struct{ slug, date string }
	x := Exercises{}
	items := map[string]*Item{}
	perDay := map[dayOf]int64{}
	for _, e := range entries {
		it := items[e.slug]
		if it == nil {
			it = &Item{Slug: e.slug, Name: e.name, Unit: e.unit, Counted: e.counted}
			items[e.slug] = it
		}
		amount, best := e.amount, e.amount
		switch {
		case e.unit == "seconds":
			x.Seconds += e.amount
		case e.unit == "weight":
			x.Reps += e.amount
			amount, best = e.amount*e.grams, e.grams
		case e.unit == "reps" && e.counted == "":
			x.Reps += e.amount
		}
		it.Total += amount
		key := dayOf{e.slug, e.date}
		if perDay[key] == 0 {
			it.Days++
		}
		perDay[key] += amount
		raise(&it.BestDay, e.date, float64(perDay[key]))
		if e.set {
			if it.BestSet == nil {
				it.BestSet = &progress.Best{}
			}
			raise(it.BestSet, e.date, float64(best))
		}
	}
	if len(items) == 0 {
		return nil
	}
	for _, it := range items {
		x.Items = append(x.Items, *it)
	}
	slices.SortFunc(x.Items, func(a, b Item) int {
		return cmp.Or(cmp.Compare(b.Days, a.Days), cmp.Compare(a.Name, b.Name))
	})
	return &x
}

func raise(b *progress.Best, date string, value float64) {
	if value > b.Value {
		*b = progress.Best{Date: date, Value: value}
	}
}

func average(sum, n int64) int64 { return int64(math.Round(float64(sum) / float64(n))) }
