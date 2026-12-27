package exercises

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

func TestExerciseList(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff'), (2, 'B', '#ffffff');
		INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at)
		VALUES (1, 1, '2027-01-01', 1, 12, '')`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, db, time.Now)
	call := func(method, path, body string, status int) []ListItem {
		t.Helper()
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		if rec.Code != status {
			t.Fatalf("%s %s: status %d, want %d: %s", path, body, rec.Code, status, rec.Body)
		}
		var list []ListItem
		if status == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
				t.Fatal(err)
			}
		}
		return list
	}
	list := call("POST", "/api/people/1/exercises", `{"name":" Pull-ups ","unit":"reps","hint":""}`, 200)
	added := list[len(list)-1]
	if len(list) != 9 || added.Name != "Pull-ups" || added.Slug != "own-9" || added.Used || !added.Shown {
		t.Fatalf("added %+v", added)
	}
	call("POST", "/api/people/1/exercises", `{"name":"pull-UPS","unit":"reps"}`, 409)
	call("POST", "/api/people/1/exercises", `{"name":"","unit":"reps"}`, 400)
	call("POST", "/api/people/1/exercises", `{"name":"Row","unit":"km"}`, 400)

	// Whether it is a ride: a page from before there were rides says nothing, and changes nothing.
	ride := func(list []ListItem) bool { return list[len(list)-1].Ride }
	call("POST", "/api/people/2/exercises", `{"name":"Bike","unit":"reps","ride":true}`, 200)
	for _, c := range []struct {
		body string
		want bool
	}{
		{`{"name":"Bike","unit":"reps","ride":true}`, false}, {`{"name":"Bike","unit":"kilometres","ride":true}`, true},
		{`{"name":"Bike","unit":"metres"}`, true}, {`{"name":"Bike","unit":"metres","ride":false}`, false},
	} {
		if got := ride(call("PUT", "/api/people/2/exercises/10", c.body, 200)); got != c.want {
			t.Errorf("%s: a ride is %v", c.body, got)
		}
	}
	if _, err := db.Exec(`DELETE FROM exercises WHERE id = 10`); err != nil {
		t.Fatal(err)
	}

	// Push-ups have a record: the name can change, the unit cannot.
	call("PUT", "/api/people/1/exercises/1", `{"name":"Push-ups","unit":"seconds"}`, 409)
	call("PUT", "/api/people/1/exercises/1", `{"name":"Press-ups","unit":"reps","shown":false}`, 200)
	call("PUT", "/api/people/1/exercises/99", `{"name":"X","unit":"reps"}`, 404)

	call("PUT", "/api/people/1/exercises", `{"ids":[9,1,2,3,4,5,6,7]}`, 409) // one is missing
	call("PUT", "/api/people/1/exercises", `{"ids":[9,1,2,3,4,5,6,7,7]}`, 409)
	list = call("PUT", "/api/people/1/exercises", `{"ids":[9,1,2,3,4,5,6,7,8]}`, 200)
	var order []int64
	for _, x := range list {
		order = append(order, x.ID)
	}
	if !slices.Equal(order, []int64{9, 1, 2, 3, 4, 5, 6, 7, 8}) || list[1].Shown || list[1].Name != "Press-ups" {
		t.Errorf("order %v, %+v", order, list[1])
	}

	// Showing or hiding is one person's choice and changes nothing else.
	list = call("PUT", "/api/people/1/exercises/1/shown", `{"shown":true}`, 200)
	if !list[1].Shown || list[1].Name != "Press-ups" {
		t.Errorf("shown again: %+v", list[1])
	}
	call("PUT", "/api/people/1/exercises/1/shown", `{"shown":false}`, 200)
	call("PUT", "/api/people/1/exercises/1/shown", `{}`, 400)
	call("PUT", "/api/people/1/exercises/99/shown", `{"shown":true}`, 404)

	// The other person sees the new name, but keeps their own choice and order.
	other := call("GET", "/api/people/2/exercises", "", 200)
	if other[0].Name != "Press-ups" || !other[0].Shown || other[8].Name != "Pull-ups" || other[8].Shown {
		t.Errorf("the other person has %+v", other)
	}
	call("GET", "/api/people/3/exercises", "", 404)

	// Every measure can be chosen. Metres and kilometres store the same.
	call("POST", "/api/people/2/exercises", `{"name":"Bench press","unit":"weight"}`, 200)
	call("POST", "/api/people/2/exercises", `{"name":"Pool","unit":"reps","count_name":" laps "}`, 200)
	call("POST", "/api/people/2/exercises", `{"name":"Stairs","unit":"reps","count_name":"much too long word"}`, 400)
	list = call("POST", "/api/people/2/exercises", `{"name":"Cycling","unit":"kilometres","count_name":"dropped"}`, 200)
	if list[10].CountName != "laps" || list[11].CountName != "" || !list[11].Shown {
		t.Errorf("added %+v", list[9:])
	}
	if _, err := db.Exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, amount, created_at) VALUES (2, 12, '2027-01-01', 5000, '')`); err != nil {
		t.Fatal(err)
	}
	call("PUT", "/api/people/2/exercises/12", `{"name":"Cycling","unit":"reps","shown":true}`, 409)
	call("PUT", "/api/people/2/exercises/12", `{"name":"Cycling","unit":"metres","shown":true}`, 200)

	var kept int
	if err := db.QueryRow(`SELECT amount FROM exercise_entries WHERE exercise_id = 1`).Scan(&kept); err != nil || kept != 12 {
		t.Errorf("the record became %d, %v", kept, err)
	}
}

func TestTypesOfExercise(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff')`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, db, func() time.Time { return time.Date(2027, 1, 6, 12, 0, 0, 0, time.UTC) }) // a Wednesday
	call := func(method, path, body string, status int) (tags []string) {
		t.Helper()
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, "/api/people/1/exercises"+path, strings.NewReader(body)))
		if rec.Code != status {
			t.Fatalf("%s %s: status %d, want %d: %s", path, body, rec.Code, status, rec.Body)
		}
		var list []ListItem
		json.Unmarshal(rec.Body.Bytes(), &list)
		for _, x := range list {
			tags = append(tags, x.Tag)
		}
		return tags
	}
	on := func(exercise int64, date, want string) {
		t.Helper()
		tags, err := LoadTags(t.Context(), db)
		if got := tags.On(exercise, date); err != nil || got != want {
			t.Errorf("exercise %d counts as %q on %s, want %q, %v", exercise, got, date, want, err)
		}
	}
	want := []string{"strength", "core", "core", "core", "core", "strength", "strength", "strength"}
	if got := call("GET", "", "", 200); !slices.Equal(got, want) {
		t.Errorf("the included ones are %v", got)
	}
	call("POST", "", `{"name":"Yoga","unit":"seconds","tag":"running"}`, 400)
	call("POST", "", `{"name":"Yoga","unit":"seconds","tag":"strength"}`, 200)
	// Nobody has logged it, so a mistake is put right at once.
	call("PUT", "/9", `{"name":"Yoga","unit":"seconds","tag":"stretch"}`, 200)
	on(9, "2027-01-04", "stretch")
	// With records the change waits for the next week, and only the last one counts.
	if _, err := db.Exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, amount, created_at) VALUES (1, 9, '2027-01-05', 600, '')`); err != nil {
		t.Fatal(err)
	}
	call("PUT", "/9", `{"name":"Yoga","unit":"seconds","tag":"core"}`, 200)
	if got := call("PUT", "/9", `{"name":"Yoga","unit":"seconds","tag":"cardio"}`, 200); got[8] != "cardio" {
		t.Errorf("the list shows %v", got)
	}
	on(9, "2027-01-04", "stretch")
	on(9, "2027-01-10", "stretch")
	on(9, "2027-01-11", "cardio")
	// A page from before the update sends no type.
	if got := call("PUT", "/9", `{"name":"Hot yoga","unit":"seconds"}`, 200); got[8] != "cardio" {
		t.Errorf("without a type it became %v", got)
	}
	if got := call("POST", "", `{"name":"Tour","unit":"kilometres"}`, 200); got[9] != "cardio" {
		t.Errorf("without a type it was added as %v", got)
	}
}
