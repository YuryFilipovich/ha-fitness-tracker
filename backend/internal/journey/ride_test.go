package journey

import (
	"slices"
	"testing"
)

// ride logs metres of an exercise. 100 is ridden indoors and 101 outdoors.
func (a *app) ride(person, exercise int, date string, metres ...int) {
	a.t.Helper()
	for i, m := range metres {
		a.exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at) VALUES (?, ?, ?, ?, ?, '')`,
			person, exercise, date, i+1, m)
	}
}

func newRides(t *testing.T) *app {
	a := newApp(t)
	a.exec(`INSERT INTO exercises (id, slug, name, unit, hint, position, ride) VALUES
		(100, 'own-100', 'Indoor cycling', 'kilometres', '', 20, 1), (101, 'own-101', 'Outdoor cycling', 'metres', '', 21, 1),
		(102, 'own-102', 'Swimming', 'metres', '', 22, 0), (103, 'own-103', 'Spinning class', 'seconds', '', 23, 1)`)
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	return a
}

func find(t *testing.T, a answer, kind string, ride bool) journey {
	t.Helper()
	i := slices.IndexFunc(a.Journeys, func(j journey) bool { return j.Kind == kind && j.Ride == ride })
	if i < 0 {
		t.Fatalf("no %s by bike %v: %+v", kind, ride, a.Journeys)
	}
	return a.Journeys[i]
}

func TestRidesAndWalksStayApart(t *testing.T) {
	a := newRides(t)
	a.day(1, "2027-03-09", 9000, 7.0)
	a.run(1, "2027-03-10", 5000)
	a.ride(1, 100, "2027-03-08", 90000) // before the first day
	a.ride(1, 100, "2027-03-09", 10000, 12000)
	a.ride(1, 101, "2027-03-09", 8000)
	a.ride(1, 101, "2027-03-10", 4000)
	a.ride(1, 102, "2027-03-10", 1000)
	a.ride(1, 103, "2027-03-10", 3600) // seconds are no distance
	a.ride(2, 100, "2027-03-10", 50000)
	// A page from before there were rides says nothing about them.
	a.ok("anna", "POST", "1/journeys", `{"key":"w","route":"krakow-zakopane","kind":"solo","from":"2027-03-09","people":[]}`)
	got := a.ok("anna", "POST", "1/journeys", `{"key":"r","route":"krakow-zakopane","kind":"solo","ride":true,"from":"2027-03-09","people":[]}`)
	if j := find(t, got, "solo", false); j.Metres != 12000 || j.Today != 5000 || j.Usual != 7000 {
		t.Errorf("on foot: %+v", j)
	}
	// 120 km in the two days since the first ride, without today.
	if j := find(t, got, "solo", true); j.Metres != 34000 || j.Today != 4000 || j.Usual != 60000 || j.Days != 2 || j.Best != 30000 || j.BestDay != "2027-03-09" {
		t.Errorf("by bike: %+v", j)
	}
	if got.Usual != 7000 || got.UsualRide != 60000 {
		t.Error(got.Usual, got.UsualRide)
	}
	for _, ride := range []string{"false", "true"} {
		if code, _, text := a.call("anna", "POST", "1/journeys", `{"key":"x`+ride+`","route":"krakow-zakopane","kind":"solo","ride":`+ride+`,"from":"2027-03-09","people":[]}`); code != 400 {
			t.Error("a second one:", ride, code, text)
		}
	}
	// The end is reached by riding alone, and the island hears of it.
	a.ride(1, 101, "2027-03-11", 90000)
	a.today = "2027-03-11"
	got = a.ok("anna", "GET", "1/journeys", "")
	if j := find(t, got, "solo", true); j.State != "finished" || *j.Finished != "2027-03-11" || j.Arrival != nil {
		t.Errorf("%+v", j)
	}
	if j := find(t, got, "solo", false); j.State != "walking" || j.Metres != 12000 {
		t.Errorf("%+v", j)
	}
	list, err := CompletedBy(t.Context(), a.db, 1, true, a.today, "2027-01-01", "2027-12-31")
	if err != nil || len(list) != 1 || list[0].Date != "2027-03-11" {
		t.Error(list, err)
	}
}

func TestSharedRides(t *testing.T) {
	a := newRides(t)
	a.today = "2027-03-08"
	for _, kind := range []string{"household", "race"} {
		a.ok("anna", "POST", "1/journeys", `{"key":"`+kind+`","route":"krakow-zakopane","kind":"`+kind+`","ride":true,"from":"2027-03-08","people":[2]}`)
		a.ok("anna", "POST", "1/journeys", `{"key":"w`+kind+`","route":"krakow-zakopane","kind":"`+kind+`","from":"2027-03-08","people":[2]}`)
	}
	a.ride(1, 100, "2027-03-08", 20000)
	a.ride(2, 101, "2027-03-08", 30000)
	a.day(2, "2027-03-08", 1, 3.0)
	a.today = "2027-03-09"
	a.ride(2, 101, "2027-03-09", 5000)
	for _, id := range []string{"1", "2", "3", "4"} {
		a.ok("ben", "PUT", "2/journeys/"+id, `{"accept":true}`)
	}
	got := a.ok("anna", "GET", "1/journeys", "")
	// Together counts from the day of joining, a race from its first day.
	if j := find(t, got, "household", true); j.Metres != 25000 || j.People[0].Metres != 20000 || j.People[1].Metres != 5000 || j.Usual != 50000 {
		t.Errorf("%+v", j)
	}
	if j := find(t, got, "race", true); j.Metres != 20000 || j.People[1].Metres != 35000 {
		t.Errorf("%+v", j)
	}
	if j := find(t, got, "household", false); j.Metres != 0 {
		t.Errorf("%+v", j)
	}
	if j := find(t, got, "race", false); j.Metres != 0 || j.People[1].Metres != 3000 {
		t.Errorf("%+v", j)
	}
}
