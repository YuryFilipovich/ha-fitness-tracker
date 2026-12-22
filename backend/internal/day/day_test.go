package day

import (
	"testing"
	"time"
)

func TestOfFollowsWarsawIncludingClockChanges(t *testing.T) {
	for utc, want := range map[string]string{
		"2026-12-31T22:59:59Z": "2026-12-31",
		"2026-12-31T23:00:00Z": "2027-01-01", // winter: UTC+1
		"2027-03-27T23:00:00Z": "2027-03-28", // last midnight before the spring change
		"2027-03-28T22:00:00Z": "2027-03-29", // summer: UTC+2
		"2027-10-30T22:00:00Z": "2027-10-31",
		"2027-10-31T22:30:00Z": "2027-10-31", // back to UTC+1
		"2027-10-31T23:00:00Z": "2027-11-01",
	} {
		at, err := time.Parse(time.RFC3339, utc)
		if err != nil {
			t.Fatal(err)
		}
		if got := Of(at); got != want {
			t.Errorf("Of(%s) = %s, want %s", utc, got, want)
		}
	}
}

func TestValid(t *testing.T) {
	for s, want := range map[string]bool{
		"2027-02-28": true, "2027-02-29": false, "2028-02-29": true, "2027-2-1": false, "": false,
	} {
		if Valid(s) != want {
			t.Errorf("Valid(%q) = %v", s, !want)
		}
	}
}
