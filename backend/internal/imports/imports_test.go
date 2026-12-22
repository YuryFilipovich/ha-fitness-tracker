package imports

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

const start = `
	INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff'), (2, 'B', '#ffffff');
	INSERT INTO daily_metrics (person_id, date, steps_auto, steps_manual, distance_km_auto, sleep_min_auto, last_sync) VALUES
		(1, '2027-01-02', 5000, NULL, 3.5, NULL, '2027-01-02T20:00:00Z'),
		(1, '2027-01-03', 6000, 6500, NULL, 400, '2027-01-03T20:00:00Z'),
		(1, '2027-01-04', 7000, NULL, NULL, NULL, '2027-01-04T20:00:00Z'),
		(2, '2027-01-01', 1, NULL, NULL, NULL, NULL)`

func setup(t *testing.T) (call func(method, path, body string) (int, string), exec func(string), dump func() string) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	exec = func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	exec(start)
	mux := http.NewServeMux()
	Register(mux, db, func() time.Time { return time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC) })
	call = func(method, path, body string) (int, string) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, "/api/people/"+path, strings.NewReader(body)))
		return w.Code, strings.TrimSpace(w.Body.String())
	}
	dump = func() string {
		t.Helper()
		rows, err := db.Query(`SELECT person_id || ' ' || date || ' ' || ifnull(steps_auto, '-') || '/' || ifnull(steps_manual, '-') || ' ' ||
			ifnull(distance_km_auto, '-') || '/' || ifnull(distance_km_manual, '-') || ' ' || ifnull(sleep_min_auto, '-') || '/' ||
			ifnull(sleep_min_manual, '-') || ' ' || ifnull(last_sync, '-') FROM daily_metrics ORDER BY 1`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var all []string
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			all = append(all, s)
		}
		return strings.Join(all, "\n")
	}
	return call, exec, dump
}

const file = `[{"date":"2026-12-31","steps":9000,"distance_km":6.25,"sleep_min":430},
	{"date":"2027-01-02","steps":5100,"distance_km":3.5},
	{"date":"2027-01-03","steps":6100,"sleep_min":400},
	{"date":"2027-01-04","steps":7000}]`

func body(key, options string, days string) string {
	return fmt.Sprintf(`{"key":%q,"source":"Apple Health",%s"days":%s}`, key, options, days)
}

func ids(t *testing.T, list string) (out []int64) {
	t.Helper()
	var all []Import
	if err := json.Unmarshal([]byte(list), &all); err != nil {
		t.Fatal(err, list)
	}
	for _, i := range all {
		out = append(out, i.ID)
	}
	return out
}

func TestOnlyEmptyDaysAreFilledUnlessAsked(t *testing.T) {
	call, _, dump := setup(t)
	before := dump()
	code, out := call("POST", "1/imports/check", `{"days":`+file+`}`)
	if code != 200 || out != `{"distance":{"empty":1,"same":1,"different":0,"corrected":0},"sleep":{"empty":1,"same":1,"different":0,"corrected":0},"steps":{"empty":1,"same":1,"different":1,"corrected":1}}` {
		t.Fatal(code, out)
	}
	if dump() != before {
		t.Fatal("looking changed something")
	}
	code, list := call("POST", "1/imports", body("a", "", file))
	if code != 200 || !strings.Contains(list, `"days":1,"from":"2026-12-31","to":"2026-12-31"`) {
		t.Fatal(code, list)
	}
	if want := "1 2026-12-31 9000/- 6.25/- 430/- -\n" + before; dump() != want {
		t.Errorf("got\n%s", dump())
	}
	// A repeated request adds nothing; the same file again has nothing left to add.
	if code, again := call("POST", "1/imports", body("a", "", file)); code != 200 || again != list {
		t.Error(code, again)
	}
	if code, _ := call("POST", "1/imports", body("b", "", file)); code != 409 {
		t.Error("nothing to import got", code)
	}
	id := ids(t, list)[0]
	if code, _ := call("DELETE", fmt.Sprint("2/imports/", id), ""); code != 404 {
		t.Error("undone through someone else:", code)
	}
	if code, out := call("DELETE", fmt.Sprint("1/imports/", id), ""); code != 200 || out != "[]" || dump() != before {
		t.Errorf("undo: %d %s\n%s", code, out, dump())
	}
	if code, _ := call("DELETE", fmt.Sprint("1/imports/", id), ""); code != 404 {
		t.Error("undone twice:", code)
	}
}

func TestReplacingAndUndoing(t *testing.T) {
	call, _, dump := setup(t)
	before := dump()
	_, list := call("POST", "1/imports", body("a", `"replace":true,`, file))
	if out := dump(); !strings.Contains(out, "2027-01-02 5100/-") || !strings.Contains(out, "2027-01-03 6000/6500") {
		t.Errorf("a correction was replaced without asking:\n%s", out)
	}
	call("DELETE", fmt.Sprint("1/imports/", ids(t, list)[0]), "")
	_, list = call("POST", "1/imports", body("b", `"replace_corrected":true,`, file))
	if out := dump(); !strings.Contains(out, "2027-01-02 5000/-") || !strings.Contains(out, "2027-01-03 6100/-") {
		t.Errorf("replacing corrections only:\n%s", out)
	}
	call("DELETE", fmt.Sprint("1/imports/", ids(t, list)[0]), "")
	if dump() != before {
		t.Errorf("not as before:\n%s", dump())
	}
}

func TestUndoKeepsWhatChangedSince(t *testing.T) {
	call, exec, dump := setup(t)
	_, list := call("POST", "1/imports", body("a", `"replace":true,"replace_corrected":true,`, file))
	// The phone sends a late value, and two days are corrected by hand.
	exec(`UPDATE daily_metrics SET steps_auto = 5900 WHERE person_id = 1 AND date = '2027-01-02';
		UPDATE daily_metrics SET steps_manual = 1234 WHERE person_id = 1 AND date IN ('2026-12-31', '2027-01-03')`)
	call("DELETE", fmt.Sprint("1/imports/", ids(t, list)[0]), "")
	want := `1 2026-12-31 -/1234 -/- -/- -
1 2027-01-02 5900/- 3.5/- -/- 2027-01-02T20:00:00Z
1 2027-01-03 6000/1234 -/- 400/- 2027-01-03T20:00:00Z
1 2027-01-04 7000/- -/- -/- 2027-01-04T20:00:00Z
2 2027-01-01 1/- -/- -/- -`
	if dump() != want {
		t.Errorf("got\n%s", dump())
	}
}

func TestOverlappingImportsCanBeUndoneInAnyOrder(t *testing.T) {
	second := strings.NewReplacer("9000", "9900", "5100", "5200", "6100", "6200").Replace(file)
	for _, order := range [][]int{{0, 1}, {1, 0}} {
		call, _, dump := setup(t)
		before := dump()
		const all = `"replace":true,"replace_corrected":true,`
		call("POST", "1/imports", body("a", all, file))
		first := dump()
		_, list := call("POST", "1/imports", body("b", all, second))
		both := dump()
		newestFirst := ids(t, list)
		call("DELETE", fmt.Sprint("1/imports/", newestFirst[order[0]]), "")
		// Taking back the newer one shows the older one again; the other way round nothing moves
		// except what only the older one brought.
		if order[0] == 0 && dump() != first {
			t.Errorf("after undoing the newer:\n%s", dump())
		}
		if order[0] == 1 && !strings.Contains(dump(), "2027-01-03 6200/-") {
			t.Errorf("after undoing the older, from\n%s\nto\n%s", both, dump())
		}
		call("DELETE", fmt.Sprint("1/imports/", newestFirst[order[1]]), "")
		if dump() != before {
			t.Errorf("order %v leaves\n%s", order, dump())
		}
	}
}

func TestBadDaysAreRefused(t *testing.T) {
	call, _, _ := setup(t)
	for _, days := range []string{
		`[]`, `[{"date":"2027-01-10","steps":1}]`, `[{"date":"2027-02-30","steps":1}]`, `[{"date":"1999-01-01","steps":1}]`,
		`[{"date":"2027-01-01","steps":1},{"date":"2027-01-01","steps":2}]`, `[{"date":"2027-01-01","steps":1.5}]`,
		`[{"date":"2027-01-01","steps":-1}]`, `[{"date":"2027-01-01","steps":200001}]`, `[{"date":"2027-01-01","distance_km":301}]`,
		`[{"date":"2027-01-01","sleep_min":1441}]`,
	} {
		if code, out := call("POST", "1/imports/check", `{"days":`+days+`}`); code != 400 {
			t.Errorf("%s got %d %s", days, code, out)
		}
	}
}

// Twenty years in one go, which is also what the page may send at most.
func TestLongHistoryFitsInOneRequest(t *testing.T) {
	call, _, dump := setup(t)
	before := dump()
	var days []string
	for d := time.Date(2006, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() < 2026; d = d.AddDate(0, 0, 1) {
		days = append(days, fmt.Sprintf(`{"date":"%s","steps":12345,"distance_km":10.25,"sleep_min":480}`, d.Format(time.DateOnly)))
	}
	began := time.Now()
	code, list := call("POST", "1/imports", body("a", "", "["+strings.Join(days, ",")+"]"))
	if code != 200 {
		t.Fatal(code, list)
	}
	t.Logf("%d days in %v", len(days), time.Since(began))
	call("DELETE", fmt.Sprint("1/imports/", ids(t, list)[0]), "")
	if dump() != before {
		t.Error("not undone")
	}
}
