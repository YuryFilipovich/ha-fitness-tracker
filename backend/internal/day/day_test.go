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
		"2027-02-28": true, "2027-02-29": false, "2028-02-29": true, "2027-2-1": false, "2000-01-01": true, "0202-12-22": false, "": false,
	} {
		if Valid(s) != want {
			t.Errorf("Valid(%q) = %v", s, !want)
		}
	}
}

func TestUse(t *testing.T) {
	before := Location()
	defer func() { current.Store(before) }()
	at := time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC)
	if err := Use("America/New_York"); err != nil || Of(at) != "2026-12-31" {
		t.Errorf("New York: %s, %v", Of(at), err)
	}
	if err := Use("Mars/Olympus"); err == nil || Location().String() != "America/New_York" {
		t.Errorf("an unknown zone gave %v and %v", Location(), err)
	}
}

func TestAddAndMonday(t *testing.T) {
	for _, x := range []struct{ got, want string }{
		{Add("2027-12-31", 1), "2028-01-01"},
		{Add("2028-03-01", -1), "2028-02-29"},
		{Add("2027-03-28", 1), "2027-03-29"}, // the clocks change
		{Add("", 1), ""},
		{Monday("2027-01-01"), "2026-12-28"},
		{Monday("2027-01-04"), "2027-01-04"},
		{Monday("2027-01-10"), "2027-01-04"}, // a Sunday
	} {
		if x.got != x.want {
			t.Errorf("got %q, want %q", x.got, x.want)
		}
	}
}
