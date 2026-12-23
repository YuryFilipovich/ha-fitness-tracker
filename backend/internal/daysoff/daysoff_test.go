package daysoff

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

// Who may see and change what is tested in backend/privacy_test.go.
func TestMarkAndUndo(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO people (id, name, colour) VALUES (1, 'A', '#ffffff')`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, db, func() time.Time { return time.Date(2027, 3, 5, 12, 0, 0, 0, time.UTC) })
	put := func(in string) (int, string) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("PUT", "/api/people/1/days-off", strings.NewReader(in)))
		return rec.Code, rec.Body.String()
	}
	tooMany := make([]string, 367)
	for i := range tooMany {
		tooMany[i] = `"` + time.Date(2026, 1, 1+i, 0, 0, 0, 0, time.UTC).Format(time.DateOnly) + `":"rest"`
	}
	for _, c := range []struct {
		in   string
		want int
		has  string
	}{
		{`{"days":{"2027-03-04":"sick","2027-03-05":"sick"}}`, 200, `"private":false,"days":[{"date":"2027-03-04","reason":"sick"},{"date":"2027-03-05","reason":"sick"}]`},
		{`{"days":{"2027-03-04":"rest","2027-03-05":null}}`, 200, `"days":[{"date":"2027-03-04","reason":"rest"}]`},
		{`{"days":{"2028-03-05":"holiday"}}`, 200, "2028-03-05"}, // a year ahead
		{`{"days":{"2028-03-06":"holiday"}}`, 400, "year ahead"},
		{`{"days":{"2027-03-01":"rest","2027-03-02":"lazy"}}`, 400, "reason"},
		{`{"days":{"0202-03-01":"rest"}}`, 400, "date"},
		{`{"days":{}}`, 400, "366"},
		{`{"days":{` + strings.Join(tooMany, ",") + `}}`, 400, "366"},
		{`{"days":{"2028-03-05":null}}`, 200, `"days":[{"date":"2027-03-04","reason":"rest"}]`}, // nothing of the refused ones was saved
	} {
		if code, out := put(c.in); code != c.want || !strings.Contains(out, c.has) {
			t.Errorf("%.80s got %d %s", c.in, code, out)
		}
	}
}
