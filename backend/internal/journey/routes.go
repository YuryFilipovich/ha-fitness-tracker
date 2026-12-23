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
}

// Stop is a milestone.
type Stop struct {
	Name  string  `json:"name"`
	At    float64 `json:"at"` // metres from the start
	About string  `json:"about"`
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

func find(id string) (Route, bool) {
	i := slices.IndexFunc(Routes, func(r Route) bool { return r.ID == id })
	if i < 0 {
		return Route{}, false
	}
	return Routes[i], true
}

// serveFile hands out a part of a route's map: "way" for the way and the whole
// map, or a piece of the detailed map, named by its place in the grid. The files
// are kept compressed and leave the app as plain text, because Home Assistant
// compresses what it passes on.
func serveFile(w http.ResponseWriter, r *http.Request) {
	name := "routes/" + r.PathValue("route") + "/" + r.PathValue("file") + ".json.gz"
	packed, err := embedded.ReadFile(name) // refuses names with dots or more slashes
	if err != nil {
		web.Error(w, http.StatusNotFound, "There is no such map.")
		return
	}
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
