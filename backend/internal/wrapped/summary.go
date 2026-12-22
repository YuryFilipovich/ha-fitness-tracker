// Package wrapped turns one year of records into the figures for the year-end
// cards. Nothing is stored: a corrected day changes the cards at once.
package wrapped

import (
	"cmp"
	"math"
	"slices"
	"time"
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
	Active    *Active    `json:"active"`
	// Missing lists finished days without a step count, so that they can be typed
	// in before the year is wrapped up. Empty if steps were never recorded.
	Missing []string `json:"missing"`
}

// Best is the highest value and the first date it was reached.
type Best struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

type Steps struct {
	Total   int64   `json:"total"`
	Days    int     `json:"days"` // days with a step count
	Average int64   `json:"average"`
	Best    Best    `json:"best"`
	Goal    *int64  `json:"goal"`
	GoalMet *string `json:"goal_met"` // the date the year's goal was reached
	// Months has twelve totals. Null is a month without a single count.
	Months [12]*int64 `json:"months"`
	// Weekdays holds the average from Monday to Sunday, or null early in the year.
	Weekdays *[7]int64 `json:"weekdays"`
}

type Distance struct {
	TotalKm float64 `json:"total_km"`
	Best    Best    `json:"best"`
}

type Sleep struct {
	Nights     int   `json:"nights"`
	AverageMin int64 `json:"average_min"`
	Longest    Best  `json:"longest"`
	// Months has twelve averages in minutes.
	Months [12]*int64 `json:"months"`
}

type Exercises struct {
	Reps    int64 `json:"reps"`
	Seconds int64 `json:"seconds"`
	Days    int   `json:"days"` // days with at least one exercise
	// Items are the exercises that were done, most frequent first.
	Items []Item `json:"items"`
	// Months has twelve numbers of days with at least one exercise.
	Months [12]int `json:"months"`
}

type Item struct {
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	Unit    string `json:"unit"`
	Total   int64  `json:"total"`
	Days    int    `json:"days"`
	BestDay Best   `json:"best_day"`
	// BestSet is null if only day totals were entered.
	BestSet *Best `json:"best_set"`
}

type Active struct {
	Days int `json:"days"`
	// Calendar has one character per counted day: "0" neither, "1" step target
	// met, "2" exercised, "3" both.
	Calendar string `json:"calendar"`
	// Longest is the longest run of active days, null if there was none.
	Longest *Streak `json:"longest"`
}

type Streak struct {
	From string `json:"from"`
	To   string `json:"to"`
	Days int    `json:"days"`
}

// record is what one day holds. Nil means nothing was recorded.
type record struct {
	steps    *int64
	km       *float64
	sleepMin *int64
}

// entry is one logged set, or a day's total when set is false.
type entry struct {
	slug, name, unit string
	date             string
	set              bool
	amount           int64
}

// summarize counts the days of year up to and including today. entries must be
// in order of date. It returns false if the year has not started.
func summarize(year int, today string, goal *int64, records map[string]record, entries []entry) (Summary, bool) {
	first := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC)
	s := Summary{Year: year, From: first.Format(time.DateOnly), To: last.Format(time.DateOnly), Missing: []string{}}
	if today < s.From {
		return s, false
	}
	s.Complete = today > s.To
	if !s.Complete {
		s.To = today
	}

	s.Exercises = exercises(s.To, entries)
	exercised := map[string]bool{}
	for _, e := range entries {
		exercised[e.date] = true
	}

	steps, distance, sleep, active := Steps{Goal: goal}, Distance{}, Sleep{}, Active{}
	var weekdaySum, weekdayDays [7]int64
	var sleepSum int64
	var sleepSums, sleepNights [12]int64
	var calendar []byte
	var streak Streak
	var missing []string
	daysInYear := int64(last.YearDay())

	for d := first; d.Format(time.DateOnly) <= s.To; d = d.AddDate(0, 0, 1) {
		date, month := d.Format(time.DateOnly), int(d.Month())-1
		r := records[date]
		s.Days++
		mark := byte('0')

		if r.steps != nil {
			n := *r.steps
			steps.Total += n
			steps.Days++
			raise(&steps.Best, date, float64(n))
			if steps.Months[month] == nil {
				steps.Months[month] = new(int64)
			}
			*steps.Months[month] += n
			weekday := (int(d.Weekday()) + 6) % 7
			weekdaySum[weekday] += n
			weekdayDays[weekday]++
			if goal != nil {
				if steps.GoalMet == nil && steps.Total >= *goal {
					steps.GoalMet = &date
				}
				if n*daysInYear >= *goal {
					mark++
				}
			}
		} else if date < today {
			missing = append(missing, date)
		}
		if r.km != nil {
			distance.TotalKm += *r.km
			raise(&distance.Best, date, *r.km)
		}
		if r.sleepMin != nil {
			sleep.Nights++
			sleepSum += *r.sleepMin
			sleepSums[month] += *r.sleepMin
			sleepNights[month]++
			raise(&sleep.Longest, date, float64(*r.sleepMin))
		}

		if exercised[date] {
			mark += 2
		}
		calendar = append(calendar, mark)
		if mark == '0' {
			streak = Streak{}
			continue
		}
		active.Days++
		if streak.Days == 0 {
			streak.From = date
		}
		streak.To = date
		streak.Days++
		if active.Longest == nil || streak.Days > active.Longest.Days {
			longest := streak
			active.Longest = &longest
		}
	}

	if steps.Total > 0 {
		steps.Average = average(steps.Total, int64(steps.Days))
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
		s.Distance = &distance
	}
	if sleep.Nights > 0 {
		sleep.AverageMin = average(sleepSum, int64(sleep.Nights))
		for i, nights := range sleepNights {
			if nights > 0 {
				sleep.Months[i] = new(average(sleepSums[i], nights))
			}
		}
		s.Sleep = &sleep
	}
	if active.Days > 0 {
		active.Calendar = string(calendar)
		s.Active = &active
	}
	return s, true
}

// exercises adds up the entries up to the date to, or returns nil if there are none.
func exercises(to string, entries []entry) *Exercises {
	type dayOf struct{ slug, date string }
	x := Exercises{}
	items := map[string]*Item{}
	perDay := map[dayOf]int64{}
	dates := map[string]bool{}
	for _, e := range entries {
		if e.date > to {
			continue
		}
		it := items[e.slug]
		if it == nil {
			it = &Item{Slug: e.slug, Name: e.name, Unit: e.unit}
			items[e.slug] = it
		}
		it.Total += e.amount
		if e.unit == "seconds" {
			x.Seconds += e.amount
		} else {
			x.Reps += e.amount
		}
		key := dayOf{e.slug, e.date}
		if perDay[key] == 0 {
			it.Days++
		}
		perDay[key] += e.amount
		raise(&it.BestDay, e.date, float64(perDay[key]))
		if e.set {
			if it.BestSet == nil {
				it.BestSet = &Best{}
			}
			raise(it.BestSet, e.date, float64(e.amount))
		}
		if !dates[e.date] {
			dates[e.date] = true
			x.Days++
			month, _ := time.Parse(time.DateOnly, e.date)
			x.Months[month.Month()-1]++
		}
	}
	if x.Days == 0 {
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

func raise(b *Best, date string, value float64) {
	if value > b.Value {
		*b = Best{date, value}
	}
}

func average(sum, n int64) int64 { return int64(math.Round(float64(sum) / float64(n))) }
