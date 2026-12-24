package journey

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io/fs"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

// The routes are prepared in advance by scripts/journeys. Their data comes from
// OpenStreetMap and has its own licence, see routes/LICENSE.md.
//
//go:embed routes
var embedded embed.FS

// Route is what the server has to know about a route. The way itself is only
// passed on to the page.
type Route struct {
	ID     string      `json:"id"`
	Name   string      `json:"name"`
	About  string      `json:"about"`
	Length float64     `json:"length"` // metres
	Shape  [][]float64 `json:"shape"`  // a small drawing of the way, x and y from 0 to 1
	Stops  []Stop      `json:"stops"`

	Own  bool `json:"own,omitempty"`  // made by someone, not prepared
	Mine bool `json:"mine,omitempty"` // made by the person who asks, who may change it
	Used bool `json:"used,omitempty"` // by any journey, so it cannot be deleted
}

// Stop is a milestone.
type Stop struct {
	Name  string  `json:"name"`
	At    float64 `json:"at"` // metres from the start
	About string  `json:"about"`
	// Scene is the picture on its postcard, one of scenes. Empty: the page chooses one.
	Scene string `json:"scene,omitempty"`
}

// Routes are all routes, the shortest first.
var Routes = mustRead()

func mustRead() []Route {
	names, err := fs.Glob(embedded, "routes/*/route.json")
	if err != nil {
		panic(err)
	}
	var list []Route
	for _, name := range names {
		var r Route
		body, err := embedded.ReadFile(name)
		if err == nil {
			err = json.Unmarshal(body, &r)
		}
		if err == nil && (r.ID != path.Base(path.Dir(name)) || r.Length <= 0 || len(r.Stops) < 2) {
			err = fmt.Errorf("incomplete route")
		}
		if err != nil {
			panic(fmt.Sprintf("%s: %v", name, err))
		}
		list = append(list, r)
	}
	slices.SortFunc(list, func(a, b Route) int { return int(a.Length - b.Length) })
	return list
}

// serveFile hands out a part of a route's map: "way" for the way and the whole
// map, or a piece of the detailed map, named by its place in the grid. The route
// "world" is the map of the whole earth, for routes without a map of their own.
func serveFile(w http.ResponseWriter, r *http.Request) {
	name := "routes/" + r.PathValue("route") + "/" + r.PathValue("file") + ".json.gz"
	packed, err := embedded.ReadFile(name) // refuses names with dots or more slashes
	if err != nil {
		web.Error(w, http.StatusNotFound, "There is no such map.")
		return
	}
	servePacked(w, r, packed)
}

// servePacked sends what is kept compressed. It leaves the app as plain text,
// because Home Assistant compresses what it passes on.
func servePacked(w http.ResponseWriter, r *http.Request, packed []byte) {
	hash := fnv.New128a()
	hash.Write(packed)
	tag := fmt.Sprintf(`"%x"`, hash.Sum(nil))
	w.Header().Set("ETag", tag)
	w.Header().Set("Cache-Control", "private, no-cache")
	if strings.TrimPrefix(r.Header.Get("If-None-Match"), "W/") == tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	var body bytes.Buffer
	in, err := gzip.NewReader(bytes.NewReader(packed))
	if err == nil {
		_, err = body.ReadFrom(in)
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(body.Len()))
	body.WriteTo(w)
}
