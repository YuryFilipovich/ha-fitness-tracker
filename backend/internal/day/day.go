// Package day converts moments to calendar dates in the home's time zone.
package day

import (
	"time"
	_ "time/tzdata" // the container has no time zone files
)

// Location is the time zone that every date in the app follows. The tests use
// this value; the app itself calls Use at start-up.
var Location = mustLoad("Europe/Warsaw")

// Use sets Location to a named time zone, such as "Europe/Warsaw". Call it
// before anything else reads a date.
func Use(name string) error {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return err
	}
	Location = loc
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
func Of(t time.Time) string { return t.In(Location).Format(time.DateOnly) }

// Valid reports whether s is a real date written as YYYY-MM-DD.
func Valid(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}
