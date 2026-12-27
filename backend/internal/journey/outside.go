package journey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Services finds places and ways on servers outside the home. They are the only
// ones the app ever contacts besides Home Assistant, and only when someone presses a
// button that says so. Both are run by volunteers and allow one request a second.
type Services struct {
	Places string // a Nominatim server, or empty
	Routes string // an OSRM server for people on foot, or empty

	agent  string
	client http.Client
	gap    time.Duration
	turn   sync.Mutex
	last   time.Time
	found  map[string][]Place // earlier searches, as the rules of Nominatim ask for
}

// Place is a search result.
type Place struct {
	Name   string  `json:"name"`
	Detail string  `json:"detail"`
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
}

const (
	publicPlaces = "https://nominatim.openstreetmap.org"
	publicRoutes = "https://routing.openstreetmap.de/routed-foot"
)

// NewServices uses the given servers. Without addresses nothing is ever asked.
func NewServices(places, routes string) *Services {
	return &Services{
		Places: strings.TrimRight(places, "/"),
		Routes: strings.TrimRight(routes, "/"),
		agent:  "ha-fitness-tracker", // the rules ask for the name of the app
		client: http.Client{Timeout: time.Minute},
		gap:    1100 * time.Millisecond,
		found:  map[string][]Place{},
	}
}

// ServicesFromOptions reads the servers from the file in which Home Assistant passes
// the app's configuration. The volunteers may ask apps to use another server, so that
// has to be possible without a new version.
func ServicesFromOptions(path string) *Services {
	options := struct {
		Search bool   `json:"route_search"`
		Places string `json:"place_server"`
		Routes string `json:"route_server"`
	}{true, publicPlaces, publicRoutes}
	body, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(body, &options)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("read options: %v", err)
		return NewServices("", "") // the search may have been turned off
	}
	if !options.Search {
		return NewServices("", "")
	}
	return NewServices(options.Places, options.Routes)
}

// on says whether routes can be searched for.
func (s *Services) on() bool { return s.Places != "" && s.Routes != "" }

// hosts are the names of both servers, for the page to show.
func (s *Services) hosts() []string {
	list := []string{}
	if !s.on() {
		return list
	}
	for _, address := range []string{s.Places, s.Routes} {
		if u, err := url.Parse(address); err == nil {
			list = append(list, u.Host)
		}
	}
	return list
}

func (s *Services) search(ctx context.Context, text string) ([]Place, error) {
	key := strings.ToLower(strings.Join(strings.Fields(text), " "))
	s.turn.Lock()
	list, known := s.found[key]
	s.turn.Unlock()
	if known {
		return list, nil
	}
	var got []struct {
		Name string `json:"name"`
		Full string `json:"display_name"`
		Lat  string `json:"lat"`
		Lon  string `json:"lon"`
	}
	query := url.Values{"q": {key}, "format": {"jsonv2"}, "limit": {"6"}, "accept-language": {"en"}}
	if err := s.get(ctx, s.Places+"/search?"+query.Encode(), &got); err != nil {
		return nil, err
	}
	list = []Place{}
	for _, g := range got {
		first, rest, _ := strings.Cut(g.Full, ", ")
		name := clean(g.Name, maxName)
		if name == "" {
			name = clean(first, maxName)
		} else if first != g.Name {
			rest = g.Full
		}
		lat, err1 := strconv.ParseFloat(g.Lat, 64)
		lon, err2 := strconv.ParseFloat(g.Lon, 64)
		if err1 != nil || err2 != nil || name == "" || !(point{lat, lon}).valid() {
			continue
		}
		list = append(list, Place{name, clean(rest, 200), lat, lon})
	}
	s.turn.Lock()
	defer s.turn.Unlock()
	if len(s.found) >= 500 {
		clear(s.found)
	}
	s.found[key] = list
	return list, nil
}

// ways is the server for people on foot or on a bike. The public one keeps them apart by
// the end of the address. Any other server is used as it is.
func (s *Services) ways(ride bool) string {
	if base, ok := strings.CutSuffix(s.Routes, "/routed-foot"); ok && ride {
		return base + "/routed-bike"
	}
	return s.Routes
}

// route finds the way on foot or by bike. Parts by ferry end one leg and begin the next.
func (s *Services) route(ctx context.Context, from, to point, ride bool) ([][]point, error) {
	var got struct {
		Code   string `json:"code"`
		Routes []struct {
			Legs []struct {
				Steps []struct {
					Mode     string `json:"mode"`
					Geometry string `json:"geometry"`
				} `json:"steps"`
			} `json:"legs"`
		} `json:"routes"`
		Waypoints []struct {
			Location [2]float64 `json:"location"`
		} `json:"waypoints"`
	}
	profile, by := "foot", "on foot"
	if ride {
		profile, by = "bike", "by bike"
	}
	address := fmt.Sprintf("%s/route/v1/%s/%.5f,%.5f;%.5f,%.5f?overview=false&steps=true&geometries=polyline6",
		s.ways(ride), profile, from.Lon, from.Lat, to.Lon, to.Lat)
	if err := s.get(ctx, address, &got); err != nil {
		return nil, err
	}
	if got.Code == "NoRoute" || got.Code == "NoSegment" || got.Code == "Ok" && len(got.Routes) == 0 {
		return nil, refusal("There is no way " + by + " between these two places.")
	}
	if got.Code != "Ok" {
		log.Printf("route search: the server answered %q", got.Code)
		return nil, refusal("The server could not find this way. Very long ways can be too much for it. You can upload a GPX file instead.")
	}
	// The server starts at the nearest road it knows, however far that is.
	for i, p := range []point{from, to} {
		if i < len(got.Waypoints) && metresBetween(p, point{got.Waypoints[i].Location[1], got.Waypoints[i].Location[0]}) > 20_000 {
			return nil, refusal("There is no way " + by + " between these two places, or no road near one of them.")
		}
	}
	var legs [][]point
	afloat := true
	for _, leg := range got.Routes[0].Legs {
		for _, step := range leg.Steps {
			if step.Mode == "ferry" {
				afloat = true
				continue
			}
			points, err := polyline(step.Geometry)
			if err != nil {
				log.Printf("route search: %v", err)
				return nil, unreadable
			}
			if len(points) == 0 {
				continue
			}
			if afloat {
				legs = append(legs, nil)
				afloat = false
			}
			legs[len(legs)-1] = append(legs[len(legs)-1], points...)
		}
	}
	if len(legs) == 0 {
		return nil, errTooShort
	}
	return legs, nil
}

// polyline reads the packed points that routing servers send, with six decimals.
func polyline(text string) ([]point, error) {
	var list []point
	var at [2]int64
	for i := 0; i < len(text); {
		for k := range at {
			var value int64
			for shift := 0; ; shift += 5 {
				if i >= len(text) || shift > 40 || text[i] < 63 {
					return nil, errors.New("broken line from the route server")
				}
				c := int64(text[i] - 63)
				i++
				value |= (c & 31) << shift
				if c < 32 {
					break
				}
			}
			if value&1 == 1 {
				value = ^value
			}
			at[k] += value >> 1
		}
		p := point{float64(at[0]) / 1e6, float64(at[1]) / 1e6}
		if !p.valid() {
			return nil, errors.New("broken place from the route server")
		}
		list = append(list, p)
	}
	return list, nil
}

const (
	useFile    = " You can try again later, or upload a GPX file."
	unreadable = refusal("The answer of the server for maps could not be read." + useFile)
)

func (s *Services) get(ctx context.Context, address string, into any) error {
	// One request at a time, however many people search.
	s.turn.Lock()
	defer s.turn.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Until(s.last.Add(s.gap))):
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", s.agent)
	res, err := s.client.Do(req)
	if err == nil && res.StatusCode != http.StatusOK && res.StatusCode != http.StatusBadRequest {
		// A busy server often answers a moment later.
		log.Printf("route search: %s answered %s, asking once more", req.URL.Host, res.Status)
		res.Body.Close()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * s.gap):
		}
		res, err = s.client.Do(req)
	}
	s.last = time.Now()
	if err != nil {
		// The error would hold the address with the places in it.
		var where *url.Error
		if errors.As(err, &where) {
			err = where.Err
		}
		log.Printf("route search: %v", err)
		return refusal("The server for maps cannot be reached." + useFile)
	}
	defer res.Body.Close()
	// OSRM explains a missing way in the body of a 400.
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusBadRequest {
		log.Printf("route search: %s answered %s", req.URL.Host, res.Status)
		return refusal("The server for maps is busy or refused the request." + useFile)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<20)).Decode(into); err != nil {
		log.Printf("route search: %s: %v", req.URL.Host, err)
		return unreadable
	}
	return nil
}
