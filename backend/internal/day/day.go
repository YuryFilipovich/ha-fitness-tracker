// Package day converts moments to calendar dates in the home's time zone.
package day

import (
	"sync/atomic"
	"time"
	_ "time/tzdata" // the container has no time zone files
)

// current is what the tests use until something else is chosen. The app itself calls
// Use at start-up, and again when the time zone of Home Assistant changes.
var current atomic.Pointer[time.Location]

func init() { current.Store(mustLoad("Europe/Warsaw")) }

// Location is the time zone that every date in the app follows.
func Location() *time.Location { return current.Load() }

// Use sets Location to a named time zone, such as "Europe/Warsaw". It can be called
// while the app is running.
func Use(name string) error {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return err
	}
	current.Store(loc)
	return nil
}

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// Of returns the local date of t as YYYY-MM-DD.
func Of(t time.Time) string { return t.In(Location()).Format(time.DateOnly) }

// First is the earliest date that can be used. Progress and badges go through every
// day since the first record, so a mistyped year such as 0202 would keep them busy.
const First = "2000-01-01"

// Valid reports whether s is a real date written as YYYY-MM-DD, from First on.
func Valid(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil && s >= First
}

// Add moves a date by whole calendar days. A text that is no date stays as it is.
func Add(date string, n int) string {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, n).Format(time.DateOnly)
}

// Monday returns the first day of the week that a date is in.
func Monday(date string) string {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, -(int(t.Weekday())+6)%7).Format(time.DateOnly)
}
