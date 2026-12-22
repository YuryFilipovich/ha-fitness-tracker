// Package day converts moments to calendar dates in Europe/Warsaw.
package day

import (
	"time"
	_ "time/tzdata" // the container has no time zone files
)

// Location is the time zone that every date in the app follows.
var Location = mustLoad("Europe/Warsaw")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// Of returns the Warsaw date of t as YYYY-MM-DD.
func Of(t time.Time) string { return t.In(Location).Format(time.DateOnly) }

// Valid reports whether s is a real date written as YYYY-MM-DD.
func Valid(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}
