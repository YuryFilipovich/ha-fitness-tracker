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
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff');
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
	list := call("POST", "/api/exercises", `{"name":" Pull-ups ","unit":"reps","hint":"","hidden":false}`, 200)
	added := list[len(list)-1]
	if len(list) != 9 || added.Name != "Pull-ups" || added.Slug != "own-9" || added.Used {
		t.Fatalf("added %+v", added)
	}
	call("POST", "/api/exercises", `{"name":"pull-UPS","unit":"reps"}`, 409)
	call("POST", "/api/exercises", `{"name":"","unit":"reps"}`, 400)
	call("POST", "/api/exercises", `{"name":"Row","unit":"km"}`, 400)

	// Push-ups have a record: the name can change, the unit cannot.
	call("PUT", "/api/exercises/1", `{"name":"Push-ups","unit":"seconds"}`, 409)
	call("PUT", "/api/exercises/1", `{"name":"Press-ups","unit":"reps","hidden":true}`, 200)
	call("PUT", "/api/exercises/99", `{"name":"X","unit":"reps"}`, 404)

	call("PUT", "/api/exercises", `{"ids":[9,1,2,3,4,5,6,7]}`, 409) // one is missing
	call("PUT", "/api/exercises", `{"ids":[9,1,2,3,4,5,6,7,7]}`, 409)
	list = call("PUT", "/api/exercises", `{"ids":[9,1,2,3,4,5,6,7,8]}`, 200)
	var order []int64
	for _, x := range list {
		order = append(order, x.ID)
	}
	if !slices.Equal(order, []int64{9, 1, 2, 3, 4, 5, 6, 7, 8}) || !list[1].Hidden || list[1].Name != "Press-ups" {
		t.Errorf("order %v, %+v", order, list[1])
	}
	var kept int
	if err := db.QueryRow(`SELECT amount FROM exercise_entries WHERE exercise_id = 1`).Scan(&kept); err != nil || kept != 12 {
		t.Errorf("the record became %d, %v", kept, err)
	}
}
