package journey

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const (
	maxName  = 80
	maxAbout = 400
	maxStops = 60
	// Each beginning of a list is read up to where it breaks, so an endless row of them
	// would keep the server busy for minutes.
	maxLists = 20
)

// scenes are the pictures a postcard can have, drawn in
// frontend/src/lib/passport/scenes.ts.
var scenes = []string{"mountains", "hills", "fields", "vineyard", "forest", "lake", "river", "sea", "harbour",
	"oldtown", "city", "castle", "church", "ruins", "desert", "steppe", "temple", "mosque"}

// knownScene returns a scene, or nothing for any other word.
func knownScene(word string) string {
	if word = strings.ToLower(strings.TrimSpace(word)); slices.Contains(scenes, word) {
		return word
	}
	return ""
}

// sceneOf is the chosen picture, or else the one that a prepared route has for a place
// of the same name.
func sceneOf(s Stop) string {
	if s.Scene != "" {
		return s.Scene
	}
	for _, r := range Routes {
		for _, known := range r.Stops {
			if strings.EqualFold(known.Name, s.Name) {
				return known.Scene
			}
		}
	}
	return ""
}

var listStart = regexp.MustCompile(`\[\s*\{`)

// clean turns a pasted text into one line of plain text.
func clean(text string, most int) string {
	text = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == unicode.ReplacementChar:
			return -1
		}
		return r
	}, text)
	letters := []rune(strings.Join(strings.Fields(text), " "))
	if len(letters) > most {
		return strings.TrimSpace(string(letters[:most-1])) + "…"
	}
	return string(letters)
}

// number is a number that may have come as text.
type number float64

func (n *number) UnmarshalJSON(b []byte) error {
	text := strings.TrimSpace(strings.Trim(string(b), `"`))
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		v = math.NaN() // only this milestone is wrong, not the whole answer
	}
	*n = number(v)
	return nil
}

type suggestion struct {
	Name  string  `json:"name"`
	Lat   *number `json:"lat"`
	Lon   *number `json:"lon"`
	About string  `json:"about"`
	Scene any     `json:"scene"` // of any type, so that a wrong one does not cost the milestone
}

const errNoList = refusal("There is no list of milestones in this text. Copy the whole answer, from [ to ].")

// readMilestones finds the list in the answer of a language model and puts each place
// where the way passes it. The answer cannot be trusted: places far from the way are
// left out and named in the second result.
func readMilestones(text string, r Route, w way) ([]Stop, []string, error) {
	var list []suggestion
	err := errNoList
	// The answer may have other text around the list, and typographic quotes.
	straight := strings.NewReplacer("“", `"`, "”", `"`, "„", `"`, "\u00a0", " ").Replace(text)
search:
	for _, t := range []string{text, straight} {
		for _, at := range listStart.FindAllStringIndex(t, maxLists) {
			var got []suggestion
			if json.NewDecoder(strings.NewReader(t[at[0]:])).Decode(&got) == nil {
				list = got
				break search
			}
		}
	}
	if len(list) == 0 {
		return nil, nil, err
	}
	stops := slices.Clone(r.Stops[:1])
	end := r.Stops[len(r.Stops)-1]
	problems := []string{}
	reach := math.Min(10_000, math.Max(1000, r.Length/10))
	for i, s := range list {
		name := clean(s.Name, maxName)
		if name == "" {
			problems = append(problems, fmt.Sprintf("Number %d has no name.", i+1))
			continue
		}
		if s.Lat == nil || s.Lon == nil || !(point{float64(*s.Lat), float64(*s.Lon)}).valid() {
			problems = append(problems, name+" has no valid place.")
			continue
		}
		about := clean(s.About, maxAbout)
		at, away := w.nearest(point{float64(*s.Lat), float64(*s.Lon)})
		switch at = math.Round(at); {
		case away > reach:
			problems = append(problems, fmt.Sprintf("%s is about %.0f km from the way.", name, away/1000))
		case strings.EqualFold(name, stops[0].Name) || at < 200:
			stops[0].About = about
		case strings.EqualFold(name, end.Name) || at > r.Length-200:
			end.About = about
		case slices.ContainsFunc(stops, func(o Stop) bool { return strings.EqualFold(o.Name, name) }):
			problems = append(problems, name+" is there twice.")
		case len(stops) > maxStops:
			problems = append(problems, fmt.Sprintf("%s is more than %d milestones.", name, maxStops))
		default:
			scene, _ := s.Scene.(string)
			stop := Stop{name, at, about, knownScene(scene)}
			stop.Scene = sceneOf(stop)
			stops = append(stops, stop)
		}
	}
	slices.SortStableFunc(stops, func(a, b Stop) int { return int(a.At - b.At) })
	return append(stops, end), problems, nil
}

// checkStops returns the milestones as they are saved. The start and the end stay
// where they are.
func checkStops(stops []Stop, length float64) ([]Stop, error) {
	if len(stops) < 2 || len(stops) > maxStops+2 {
		return nil, refusal(fmt.Sprintf("A route can have up to %d milestones between its start and its end.", maxStops))
	}
	out := make([]Stop, len(stops))
	for i, s := range stops {
		s.Name, s.About, s.At = clean(s.Name, maxName), clean(s.About, maxAbout), math.Round(s.At)
		s.Scene = knownScene(s.Scene)
		if s.Name == "" {
			return nil, refusal("Every milestone needs a name, also the start and the end.")
		}
		switch {
		case i == 0:
			s.At = 0
		case i == len(stops)-1:
			s.At = length
		case !(s.At >= out[i-1].At && s.At <= length):
			return nil, refusal(s.Name + " is not in its place along the way.")
		}
		out[i] = s
	}
	return out, nil
}

// along are places on the way with the kilometres walked there. They tell a language
// model where the way goes.
func (w way) along(count int) []pass {
	list := make([]pass, 0, count+1)
	for i := range count + 1 {
		at := w.length() * float64(i) / float64(count)
		p := w.place(at)
		list = append(list, pass{math.Round(at / 1000), math.Round(p.Lat*100) / 100, math.Round(p.Lon*100) / 100})
	}
	return list
}

type pass struct {
	Km  float64 `json:"km"`
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}
