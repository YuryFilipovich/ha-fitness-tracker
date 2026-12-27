package journey

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMetresBetween(t *testing.T) {
	for _, c := range []struct {
		a, b point
		want float64
	}{
		// From PROJ.
		{point{52.23, 21.01}, point{38.71, -9.14}, 2764945.1503},
		{point{52.23, 21.01}, point{52.2301, 21.0102}, 17.6224},
		{point{0, 179.9}, point{0, -179.9}, 22263.8982},
	} {
		if got := metresBetween(c.a, c.b); math.Abs(got-c.want) > 0.001 {
			t.Errorf("%v to %v: %.4f instead of %.4f", c.a, c.b, got, c.want)
		}
	}
	// Opposite sides of the earth, where the formula does not settle.
	if got := metresBetween(point{10, 20}, point{-10, -160}); math.Abs(got-2e7) > 1e5 {
		t.Error(got)
	}
}

func TestWay(t *testing.T) {
	// East along a parallel with a small zigzag, then over water, then across 180 degrees.
	var first []point
	for i := range 401 {
		first = append(first, point{50 + 0.0001*float64(i%2), 170 + float64(i)/1000})
	}
	full, err := newWay([][]point{first, {{50, 179.99}, {50, -179.99}, {50, -179.99}}})
	if err != nil {
		t.Fatal(err)
	}
	want := 0.0
	for i := 1; i < len(first); i++ {
		want += metresBetween(first[i-1], first[i])
	}
	want += metresBetween(point{50, 179.99}, point{50, -179.99})
	if math.Abs(full.length()-want) > 0.001 || len(full.Ships) != 1 || full.Points[len(full.Points)-1].Lon != 180.01 {
		t.Fatal(full.length(), want, full.Ships, full.Points[len(full.Points)-1])
	}
	short := full.simplified(25)
	if len(short.Points) != 4 || short.length() != full.length() || short.Ships[0] != 2 {
		t.Fatalf("%+v", short)
	}
	packed, err := short.pack()
	if err != nil {
		t.Fatal(err)
	}
	back, err := unpackWay(packed)
	if err != nil || len(back.Points) != 4 || math.Abs(back.length()-want) > 1 || back.Ships[0] != 2 {
		t.Fatal(back, err)
	}
	// A place beside the water is nearest to the end of the land, not to the crossing.
	if at, away := back.nearest(point{50, 175}); math.Abs(at-back.At[1]) > 1 || away < 300_000 {
		t.Error(at, away)
	}
	if at, away := back.nearest(point{50.01, -179.995}); math.Abs(at-back.length()+358) > 10 || math.Abs(away-1112) > 10 {
		t.Error(at, away)
	}
	if p := back.place(back.length() - 100); math.Abs(p.Lon+179.9914) > 0.0001 {
		t.Error(p)
	}
	for _, p := range short.drawing() {
		if p[0] < 0 || p[0] > 1 || p[1] < 0 || p[1] > 1 {
			t.Error(p)
		}
	}
	if _, err := newWay([][]point{{{50, 20}, {50.001, 20}}}); err != errTooShort {
		t.Error(err)
	}
}

func TestGPX(t *testing.T) {
	track := func(parts ...string) string {
		return `<?xml version="1.0" encoding="ISO-8859-1"?><gpx><wpt lat="1" lon="1"/><trk><name>Z` + "\xfc" + `rich</name><trkseg>` +
			strings.Join(parts, "</trkseg><trkseg>") + `</trkseg></trk></gpx>`
	}
	pt := func(lat, lon string) string { return `<trkpt lat="` + lat + `" lon="` + lon + `"><ele>5</ele></trkpt>` }
	for _, c := range []struct {
		name, file string
		legs       []int
		fails      bool
	}{
		{"one track", track(pt("50", "20") + pt("50.1", "20")), []int{2}, false},
		{"a pause and a gap", track(pt("50", "20")+pt("50.1", "20"), pt("50.101", "20"), "", pt("50.2", "20")+pt("50.3", "20")), []int{3, 2}, false},
		{"a route", `<gpx><rte><rtept lat="50" lon="20"/><rtept lat="51" lon="20"/></rte></gpx>`, []int{2}, false},
		{"only marks", `<gpx><wpt lat="50" lon="20"/></gpx>`, nil, true},
		{"cut off", track(pt("50", "20"))[:120], nil, true},
		{"no place", track(pt("95", "20")), nil, true},
		{"no number", track(pt("NaN", "20")), nil, true},
		{"not a GPX file", "PK\x03\x04", nil, true},
	} {
		legs, err := readGPX(strings.NewReader(c.file))
		if (err != nil) != c.fails || len(legs) != len(c.legs) {
			t.Errorf("%s: %v %v", c.name, legs, err)
			continue
		}
		for i, n := range c.legs {
			if len(legs[i]) != n {
				t.Errorf("%s: %v", c.name, legs)
			}
		}
	}
}

func gpx(points ...point) string {
	var b strings.Builder
	b.WriteString("<gpx><trk><trkseg>")
	for _, p := range points {
		fmt.Fprintf(&b, `<trkpt lat="%v" lon="%v"/>`, p.Lat, p.Lon)
	}
	b.WriteString("</trkseg></trk></gpx>")
	return b.String()
}

func TestOwnRouteFromAFile(t *testing.T) {
	a := newApp(t)
	file := gpx(point{50, 20}, point{50.5, 20}, point{51, 20})
	if code, _, _ := a.call("anna", "POST", "1/journey-files?key=r", file); code != 400 {
		t.Error("saved although journeys are off:", code)
	}
	for _, p := range []string{"anna/1", "ben/2"} {
		login, id, _ := strings.Cut(p, "/")
		a.ok(login, "PUT", id+"/journeys", `{"on":true,"step_mm":null}`)
	}
	add := "1/journey-files?" + url.Values{"key": {"r"}, "start": {" My  home\x00"}, "end": {"<b>End</b>"}}.Encode()
	if code, _, _ := a.call("ben", "POST", add, file); code != 403 {
		t.Error("someone else saved a route:", code)
	}
	a.ok("anna", "POST", add, file)
	got := a.ok("anna", "POST", add, file) // sent twice
	if len(got.Routes) != 1 {
		t.Fatalf("%+v", got.Routes)
	}
	r := got.Routes[0]
	if r.ID != "own-1" || r.Name != "My home to <b>End</b>" || r.Length != 111239 || !r.Mine || r.Used || r.Stops[1].At != 111239 {
		t.Fatalf("%+v", r)
	}

	// Milestones: a pasted answer is checked against the way and saves nothing.
	check := func(text string) (int, struct {
		Along    []pass
		Stops    []Stop
		Problems []string
	}, string) {
		body, _ := json.Marshal(map[string]string{"text": text})
		req := httptest.NewRequest("POST", "/api/people/1/journey-routes/1/milestones", bytes.NewReader(body))
		req.RemoteAddr = "192.0.2.1:1"
		req.Header.Set("X-Remote-User-Id", "anna")
		w := httptest.NewRecorder()
		a.mux.ServeHTTP(w, req)
		var out struct {
			Along    []pass
			Stops    []Stop
			Problems []string
		}
		json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out, w.Body.String()
	}
	if code, out, text := check(""); code != 200 || len(out.Along) != 13 || out.Along[6] != (pass{56, 50.5, 20}) || len(out.Stops) != 2 {
		t.Error(code, text)
	}
	code, out, text := check("Sure [here you go]:\n```json\n" + `[
		{"name":"Far", "lat":50.75, "lon":"20.05", "about":"Line\none", "scene":"a dragon"},
		{"name":"Near", "lat":50.25, "lon":19.99, "about":"<script>alert(1)</script>", "scene":" Lake"},
		{"name":"Paris", "lat":48.85, "lon":2.35, "about":"-"},
		{"name":"near", "lat":50.26, "lon":19.99, "scene":7},
		{"name":"Nowhere", "lat":"north", "lon":3},
		{"lat":50.3, "lon":20},
		{"name":"End", "lat":51, "lon":20, "about":"The end."}]` + "\n```\nHave fun!")
	if code != 200 || len(out.Stops) != 4 || len(out.Problems) != 4 {
		t.Fatal(code, text)
	}
	if s := out.Stops[1]; s.Name != "Near" || math.Abs(s.At-27807) > 20 || s.About != "<script>alert(1)</script>" || s.Scene != "lake" {
		t.Error(s)
	}
	if s := out.Stops[2]; s.Name != "Far" || s.About != "Line one" || s.Scene != "" || out.Stops[3] != (Stop{Name: "<b>End</b>", At: 111239, About: "The end."}) {
		t.Error(out.Stops)
	}
	if code, out, _ := check(`[{“name”: “Near”, “lat”: 50.25, “lon”: 19.99, “about”: “Fine”}]`); code != 200 || len(out.Stops) != 3 {
		t.Error("typographic quotes:", code, out)
	}
	for _, text := range []string{"I cannot do that.", `[{"name":"Near"`, "[]", "[1,2]"} {
		if code, _, _ := check(text); code != 400 {
			t.Errorf("%q: %d", text, code)
		}
	}
	save := func(stops []Stop) int {
		body, _ := json.Marshal(map[string]any{"name": "Up north", "stops": stops})
		code, _, _ := a.call("anna", "PUT", "1/journey-routes/1", string(body))
		return code
	}
	if code := save([]Stop{out.Stops[0], out.Stops[2], out.Stops[1], out.Stops[3]}); code != 400 {
		t.Error("milestones out of order:", code)
	}
	if s := sceneOf(Stop{Name: "gdańsk"}); s != "harbour" {
		t.Error("a place of a prepared route:", s)
	}
	out.Stops[2].Scene = "dragon" // from a page that knows more pictures
	if code := save(out.Stops); code != 200 {
		t.Error(code)
	}
	if s := a.ok("anna", "GET", "1/journeys", "").Routes[0].Stops; s[1].Scene != "lake" || s[2].Scene != "" {
		t.Error(s)
	}
	if code, _, _ := a.call("ben", "PUT", "1/journey-routes/1", `{"name":"x","stops":[]}`); code != 403 {
		t.Error(code)
	}

	// Ben sees it only once a journey there includes him.
	if got := a.ok("ben", "GET", "1/journeys", ""); len(got.Routes) != 0 {
		t.Error("Ben sees Anna's unused route")
	}
	if code, _, _ := a.call("ben", "GET", "2/journey-routes/1/way", ""); code != 404 {
		t.Error(code)
	}
	if code, _, _ := a.call("ben", "POST", "2/journeys", `{"key":"z","route":"own-1","kind":"solo","from":"2027-03-08","people":[]}`); code != 400 {
		t.Error(code)
	}
	a.ok("anna", "POST", "1/journeys", `{"key":"j","route":"own-1","kind":"race","from":"2027-03-10","people":[2]}`)
	if got := a.ok("ben", "GET", "2/journeys", ""); len(got.Routes) != 1 || got.Routes[0].Mine || got.Routes[0].Name != "Up north" {
		t.Error(got.Routes)
	}
	if code, _, _ := a.call("ben", "GET", "2/journey-routes/1/way", ""); code != 200 {
		t.Error(code)
	}
	if code, _, _ := a.call("ben", "DELETE", "2/journey-routes/1", ""); code != 404 {
		t.Error(code)
	}
	if code, _, _ := a.call("anna", "DELETE", "1/journey-routes/1", ""); code != 409 {
		t.Error("deleted a route that is in use:", code)
	}
	a.day(1, "2027-03-10", 1, 30.0)
	j := a.ok("anna", "DELETE", "1/journeys/1", "")
	if len(j.Journeys) != 0 || j.Routes[0].Used {
		t.Error(j)
	}
	if got := a.ok("anna", "DELETE", "1/journey-routes/1", ""); len(got.Routes) != 0 {
		t.Error(got.Routes)
	}
	// Browsers keep the maps, so a number never comes back.
	if got := a.ok("anna", "POST", strings.Replace(add, "key=r", "key=s", 1), file); got.Routes[0].ID != "own-2" {
		t.Error(got.Routes[0].ID)
	}
}

func TestRace(t *testing.T) {
	a := newApp(t)
	a.today = "2027-03-08"
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	a.ok("anna", "POST", "1/journeys", `{"key":"a","route":"krakow-zakopane","kind":"race","from":"2027-03-08","people":[2]}`)
	a.ok("anna", "POST", "1/journeys", `{"key":"b","route":"krakow-zakopane","kind":"household","from":"2027-03-08","people":[2]}`)
	a.day(1, "2027-03-08", 1, 30.0)
	a.day(2, "2027-03-08", 1, 70.0)
	a.day(2, "2027-03-09", 1, 60.0)
	a.today = "2027-03-09"
	if code, _, text := a.call("anna", "POST", "1/journeys", `{"key":"c","route":"warsaw-krakow","kind":"race","from":"2027-03-09","people":[2]}`); code != 400 {
		t.Error(code, text)
	}
	race := func(login, person string) journey {
		t.Helper()
		for _, j := range a.ok(login, "GET", person+"/journeys", "").Journeys {
			if j.Kind == "race" {
				return j
			}
		}
		t.Fatal("no race")
		return journey{}
	}
	if j := race("anna", "1"); j.Metres != 30000 || j.People[1].Metres != 0 || j.People[1].Status != "invited" {
		t.Errorf("%+v", j)
	}
	// Ben answers a day later. His first day counts all the same, and he is there already.
	a.ok("ben", "PUT", "2/journeys/1", `{"accept":true}`)
	j := race("ben", "2")
	if j.Metres != 115610 || j.State != "finished" || *j.Finished != "2027-03-09" || j.People[0].Metres != 30000 || j.People[0].Finished != nil {
		t.Errorf("%+v", j)
	}
	j = race("anna", "1")
	if j.State != "walking" || j.Metres != 30000 || j.Finished != nil || *j.People[1].Finished != "2027-03-09" || j.Others != 0 || len(j.Reached) == 0 {
		t.Errorf("%+v", j)
	}
	// Leaving the race stops the marker, and taking part again catches up.
	a.ok("anna", "PUT", "1/journeys/1", `{"accept":false}`)
	a.today = "2027-03-11"
	a.day(1, "2027-03-10", 1, 10.0)
	a.day(1, "2027-03-11", 1, 5.0)
	if j := race("anna", "1"); j.Metres != 30000 || j.Status != "left" {
		t.Errorf("%+v", j)
	}
	a.ok("anna", "PUT", "1/journeys/1", `{"accept":true}`)
	if j := race("anna", "1"); j.Metres != 45000 || j.Today != 5000 {
		t.Errorf("%+v", j)
	}
}

// line packs points the way the route server does.
func line(points ...point) string {
	var b strings.Builder
	var last [2]int64
	for _, p := range points {
		for k, v := range [2]float64{p.Lat, p.Lon} {
			n := int64(math.Round(v * 1e6))
			d := (n - last[k]) << 1
			if n < last[k] {
				d = ^d
			}
			last[k] = n
			for ; d >= 32; d >>= 5 {
				b.WriteByte(byte(d&31|32) + 63)
			}
			b.WriteByte(byte(d) + 63)
		}
	}
	return b.String()
}

func TestSearch(t *testing.T) {
	if got, err := polyline("_p~iF~ps|U_ulLnnqC_mqNvxq`@"); err != nil || got[2] != (point{4.3252, -12.6453}) {
		t.Fatal(got, err) // the example from the description of the format, which has five decimals
	}
	var asked atomic.Int32
	answer := func(w http.ResponseWriter, r *http.Request) {}
	outside := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.UserAgent() != "ha-fitness-tracker" || r.Header.Get("Referer") != "" || r.Header.Get("Cookie") != "" {
			t.Error("sent", r.Header)
		}
		answer(w, r)
	}))
	defer outside.Close()
	a := newApp(t)
	a.ok("anna", "PUT", "1/journeys", `{"on":true,"step_mm":null}`)
	if got := a.ok("anna", "GET", "1/journeys", ""); len(got.Search) != 0 {
		t.Error(got.Search)
	}
	search := func(login, text string) (int, []Place, string) {
		r := httptest.NewRequest("POST", "/api/people/1/journey-places", strings.NewReader(`{"text":"`+text+`"}`))
		r.RemoteAddr = "192.0.2.1:1"
		r.Header.Set("X-Remote-User-Id", login)
		w := httptest.NewRecorder()
		a.mux.ServeHTTP(w, r)
		var list []Place
		json.Unmarshal(w.Body.Bytes(), &list)
		return w.Code, list, w.Body.String()
	}
	if code, _, _ := search("anna", "Vienna"); code != 403 {
		t.Error("searched although it is off:", code)
	}
	s := NewServices(outside.URL+"/", outside.URL+"/routed-foot")
	s.gap = 40 * time.Millisecond
	a.outside.Places, a.outside.Routes, a.outside.gap = s.Places, s.Routes, s.gap

	answer = func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" || r.URL.Query().Get("q") != "vienna" {
			t.Error(r.URL)
		}
		fmt.Fprint(w, `[{"name":"Vienna","display_name":"Vienna, Austria","lat":"48.2083537","lon":"16.3725042"},
			{"name":"","display_name":"Vienna, Virginia, United States","lat":"38.9","lon":"-77.26"},{"name":"Broken","lat":"x","lon":""}]`)
	}
	if code, _, _ := search("ben", "Vienna"); code != 403 || asked.Load() != 0 {
		t.Error(code)
	}
	code, list, text := search("anna", " Vienna ")
	if code != 200 || len(list) != 2 || list[0] != (Place{"Vienna", "Austria", 48.2083537, 16.3725042}) || list[1].Detail != "Virginia, United States" {
		t.Error(code, text)
	}
	if search("anna", "VIENNA"); asked.Load() != 1 {
		t.Error("asked again for the same place")
	}

	const find = `{"key":"%s","start":{"name":"A","detail":"","lat":50,"lon":20},"end":{"name":"B","detail":"","lat":51,"lon":20}}`
	steps := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/routed-foot/route/v1/foot/20.00000,50.00000;20.00000,51.00000" {
			t.Error(r.URL)
		}
		step := func(mode string, points ...point) string {
			text, _ := json.Marshal(line(points...))
			return fmt.Sprintf(`{"mode":%q,"geometry":%s}`, mode, text)
		}
		fmt.Fprintf(w, `{"code":"Ok","waypoints":[{"location":[20,50]},{"location":[20,51]}],"routes":[{"legs":[{"steps":[%s,%s,%s,%s]}]}]}`,
			step("walking", point{50, 20}, point{50.1, 20}), step("walking", point{50.1, 20}, point{50.2, 20}),
			step("ferry", point{50.2, 20}, point{50.8, 20}), step("walking", point{50.8, 20}, point{51, 20}, point{51, 20}))
	}
	answer = steps
	begin := time.Now()
	got := a.ok("anna", "POST", "1/journey-routes", fmt.Sprintf(find, "r"))
	if want := metresBetween(point{50, 20}, point{50.2, 20}) + metresBetween(point{50.8, 20}, point{51, 20}); got.Routes[0].Length != math.Round(want) || got.Routes[0].Name != "A to B" {
		t.Errorf("%+v, not %v", got.Routes, want)
	}
	a.ok("anna", "POST", "1/journey-routes", fmt.Sprintf(find, "r"))
	if asked.Load() != 2 {
		t.Error("asked again for a route that is saved")
	}
	// By bike, the public server has an address of its own.
	answer = func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/routed-bike/route/v1/bike/20.00000,50.00000;20.00000,51.00000" {
			t.Error(r.URL)
		}
		fmt.Fprint(w, `{"code":"NoRoute"}`)
	}
	if _, _, text := a.call("anna", "POST", "1/journey-routes", strings.Replace(fmt.Sprintf(find, "bike"), "{", `{"ride":true,`, 1)); !strings.Contains(text, "no way by bike") {
		t.Error(text)
	}
	if own := NewServices("http://a", "http://b/osrm"); own.ways(true) != "http://b/osrm" {
		t.Error(own.ways(true))
	}
	first := asked.Load()
	answer = func(w http.ResponseWriter, r *http.Request) {
		if asked.Load() == first+1 {
			w.WriteHeader(629) // a busy place server says this, and answers the next request
			return
		}
		steps(w, r)
	}
	a.ok("anna", "POST", "1/journey-routes", fmt.Sprintf(find, "s"))
	if time.Since(begin) < s.gap {
		t.Error("asked too fast")
	}
	for name, c := range map[string]struct {
		reply string
		code  int
		says  string
	}{
		"no way":       {`{"code":"NoRoute"}`, 400, "no way on foot"},
		"busy":         {`slow down`, 429, "busy"},
		"not JSON":     {`<html>`, 200, "could not be read"},
		"broken line":  {`{"code":"Ok","routes":[{"legs":[{"steps":[{"mode":"walking","geometry":"~~"}]}]}]}`, 200, "could not be read"},
		"far from any": {`{"code":"Ok","waypoints":[{"location":[25,50]},{"location":[20,51]}],"routes":[{"legs":[]}]}`, 200, "no road near"},
	} {
		answer = func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(c.code)
			fmt.Fprint(w, c.reply)
		}
		if code, _, text := a.call("anna", "POST", "1/journey-routes", fmt.Sprintf(find, name)); code != web.StatusElsewhere || !strings.Contains(text, c.says) {
			t.Errorf("%s: %d %s", name, code, text)
		}
	}
	outside.Close()
	if code, _, text := a.call("anna", "POST", "1/journey-routes", fmt.Sprintf(find, "gone")); code != web.StatusElsewhere || !strings.Contains(text, "cannot be reached") {
		t.Error(code, text)
	}
}

// A text or a file that is made to be slow must not keep the server busy.
func TestSlowInput(t *testing.T) {
	begin := time.Now()
	r := Route{Length: 10_000, Stops: []Stop{{Name: "A"}, {Name: "B", At: 10_000}}}
	for _, text := range []string{strings.Repeat("[", 1<<20), strings.Repeat(`[{"a":`, 150_000), strings.Repeat("[1] ", 250_000)} {
		if _, _, err := readMilestones(text, r, way{}); err == nil {
			t.Error("found milestones in nothing")
		}
	}
	var leg []point
	for i := range 20_000 {
		leg = append(leg, point{40 + float64(i)*4e-5, 19 + float64(i%2)*0.0032})
	}
	w, err := newWay([][]point{leg})
	if err != nil {
		t.Fatal(err)
	}
	if short := w.simplified(25); short.length() != w.length() {
		t.Error(short.length(), w.length())
	}
	if took := time.Since(begin); took > 30*time.Second { // far less, but build machines can be slow
		t.Error("took", took)
	}
}

func TestOptions(t *testing.T) {
	file := filepath.Join(t.TempDir(), "options.json")
	if s := ServicesFromOptions(file); s.Places != publicPlaces || s.Routes != publicRoutes {
		t.Error(s.hosts())
	}
	for body, want := range map[string]string{
		`{"custom_css":true}`:                               "nominatim.openstreetmap.org routing.openstreetmap.de",
		`{"route_search":false}`:                            "",
		`{"place_server":"http://a:1/","route_server":"b"}`: "a:1 ",
		`broken`: "",
	} {
		os.WriteFile(file, []byte(body), 0o600)
		if got := strings.Join(ServicesFromOptions(file).hosts(), " "); got != want {
			t.Errorf("%s: %q", body, got)
		}
	}
}
