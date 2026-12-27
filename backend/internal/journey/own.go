package journey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

const (
	ownPrefix = "own-"
	maxOwn    = 50       // routes of one person
	maxFile   = 15 << 20 // Home Assistant passes on at most 16 MiB
)

// known are the routes that a person can see: the prepared ones, their own, and those
// of journeys they are on or invited to.
func (h handler) known(ctx context.Context, person int64, mine bool) (map[string]Route, []Route, error) {
	all := map[string]Route{}
	for _, r := range Routes {
		all[r.ID] = r
	}
	own := []Route{}
	// A place someone starts from can be their home, so an unused route is only theirs.
	rows, err := h.db.QueryContext(ctx, `
		SELECT r.id, r.name, r.length_m, r.shape, r.stops, r.created_by IS ?1 AND ?2,
		       EXISTS (SELECT 1 FROM journeys j WHERE j.route = 'own-' || r.id)
		  FROM journey_routes r
		 WHERE r.created_by = ?1 AND ?2 OR 'own-' || r.id IN (
		       SELECT j.route FROM journeys j JOIN journey_people p ON p.journey_id = j.id
		        WHERE p.person_id = ?1 AND p.status <> 'declined')
		 ORDER BY r.id`, person, mine)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var shape, stops string
		r := Route{Own: true}
		if err := rows.Scan(&id, &r.Name, &r.Length, &shape, &stops, &r.Mine, &r.Used); err != nil {
			return nil, nil, err
		}
		if err := errors.Join(json.Unmarshal([]byte(shape), &r.Shape), json.Unmarshal([]byte(stops), &r.Stops)); err != nil {
			return nil, nil, err
		}
		for i, s := range r.Stops {
			r.Stops[i].Scene = sceneOf(s)
		}
		r.ID = ownPrefix + strconv.FormatInt(id, 10)
		all[r.ID] = r
		own = append(own, r)
	}
	return all, own, rows.Err()
}

// ownRoute answers the request itself if there is no such route. To change it, it has
// to be the person's own.
func (h handler) ownRoute(w http.ResponseWriter, r *http.Request, person int64, change bool) (int64, Route, bool) {
	mine, err := people.MayDecide(r, h.db, person)
	if err != nil {
		web.ServerError(w, err)
		return 0, Route{}, false
	}
	all, _, err := h.known(r.Context(), person, mine)
	if err != nil {
		web.ServerError(w, err)
		return 0, Route{}, false
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	route, ok := all[ownPrefix+strconv.FormatInt(id, 10)]
	if !ok || change && !route.Mine {
		web.Error(w, http.StatusNotFound, "This route no longer exists.")
		return 0, Route{}, false
	}
	return id, route, true
}

func (h handler) wayOf(ctx context.Context, id int64) ([]byte, error) {
	var packed []byte
	err := h.db.QueryRowContext(ctx, `SELECT way FROM journey_routes WHERE id = ?`, id).Scan(&packed)
	return packed, err
}

func (h handler) ownWay(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.db)
	if !ok {
		return
	}
	id, _, ok := h.ownRoute(w, r, person, false)
	if !ok {
		return
	}
	packed, err := h.wayOf(r.Context(), id)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	servePacked(w, r, packed)
}

// places searches for a place on the outside server. It is a POST because it is not
// free of effects: what was typed leaves the home.
func (h handler) places(w http.ResponseWriter, r *http.Request) {
	if _, ok := people.Decider(w, r, h.db); !ok {
		return
	}
	var in struct {
		Text string `json:"text"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	in.Text = clean(in.Text, 200)
	if !h.outside.on() {
		web.Error(w, http.StatusForbidden, searchOff)
		return
	}
	if len([]rune(in.Text)) < 2 {
		web.Error(w, http.StatusBadRequest, "Enter the name of a place.")
		return
	}
	list, err := h.outside.search(r.Context(), in.Text)
	if err != nil {
		h.refuse(w, err, web.StatusElsewhere)
		return
	}
	web.JSON(w, http.StatusOK, list)
}

const searchOff = "The search for routes is turned off in the app’s configuration in Home Assistant."

// refuse passes on what the person can do something about.
func (h handler) refuse(w http.ResponseWriter, err error, status int) {
	var problem refusal
	switch {
	case errors.As(err, &problem):
		web.Error(w, status, string(problem))
	case errors.Is(err, context.Canceled):
		log.Print("route search: the page was closed")
	default:
		web.ServerError(w, err)
	}
}

// find looks for the way between two places on the outside server and keeps it.
func (h handler) findRoute(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	var in struct {
		Key   string `json:"key"`
		Start Place  `json:"start"`
		End   Place  `json:"end"`
		Ride  bool   `json:"ride"`
	}
	if !web.Decode(w, r, &in) || !h.mayAdd(w, r, person, in.Key) {
		return
	}
	from, to := point{in.Start.Lat, in.Start.Lon}, point{in.End.Lat, in.End.Lon}
	switch {
	case !h.outside.on():
		web.Error(w, http.StatusForbidden, searchOff)
		return
	case !from.valid() || !to.valid():
		web.Error(w, http.StatusBadRequest, "Choose where the route starts and ends.")
		return
	}
	legs, err := h.outside.route(r.Context(), from, to, in.Ride)
	if err != nil {
		h.refuse(w, err, web.StatusElsewhere)
		return
	}
	h.keep(w, r, person, in.Key, in.Start.Name, in.End.Name, legs)
}

// upload keeps the way of a GPX file. Nothing leaves the home.
func (h handler) upload(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	q := r.URL.Query()
	if !h.mayAdd(w, r, person, q.Get("key")) {
		return
	}
	legs, err := readGPX(http.MaxBytesReader(w, r.Body, maxFile))
	if err != nil {
		var large *http.MaxBytesError
		if errors.As(err, &large) {
			err = refusal("This file is larger than 15 MB.")
		}
		h.refuse(w, err, http.StatusBadRequest)
		return
	}
	h.keep(w, r, person, q.Get("key"), q.Get("start"), q.Get("end"), legs)
}

// mayAdd answers the request itself if not, also when the route is already there.
func (h handler) mayAdd(w http.ResponseWriter, r *http.Request, person int64, key string) bool {
	var on, done bool
	var count int
	err := h.db.QueryRowContext(r.Context(), `SELECT ifnull((SELECT wanted FROM journey_settings WHERE person_id = ?1), 0),
		EXISTS (SELECT 1 FROM journey_routes WHERE client_key = ?2),
		(SELECT COUNT(*) FROM journey_routes WHERE created_by = ?1)`, person, key).Scan(&on, &done, &count)
	switch {
	case err != nil:
		web.ServerError(w, err)
	case done:
		h.get(w, r)
	case key == "" || len(key) > 64:
		web.Error(w, http.StatusBadRequest, "The request must hold a key.")
	case !on:
		web.Error(w, http.StatusBadRequest, "Turn on virtual journeys in Settings first.")
	case count >= maxOwn:
		web.Error(w, http.StatusBadRequest, fmt.Sprintf("You already have %d routes. Delete one first.", maxOwn))
	default:
		return true
	}
	return false
}

func (h handler) keep(w http.ResponseWriter, r *http.Request, person int64, key, from, to string, legs [][]point) {
	full, err := newWay(legs)
	if err != nil {
		h.refuse(w, err, http.StatusBadRequest)
		return
	}
	short := full.simplified(25)
	packed, err := short.pack()
	if err != nil {
		web.ServerError(w, err)
		return
	}
	if from = clean(from, maxName); from == "" {
		from = "Start"
	}
	if to = clean(to, maxName); to == "" {
		to = "End"
	}
	length := metres(full.length())
	shape, err1 := json.Marshal(short.drawing())
	stops, err2 := json.Marshal([]Stop{{Name: from}, {Name: to, At: length}})
	_, err3 := h.db.ExecContext(r.Context(), `INSERT INTO journey_routes (name, length_m, shape, stops, created_by, client_key, way)
		VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT (client_key) DO NOTHING`,
		clean(from+" to "+to, maxName), length, string(shape), string(stops), person, key, packed)
	if err := errors.Join(err1, err2, err3); err != nil {
		web.ServerError(w, err)
		return
	}
	h.get(w, r)
}

func (h handler) changeRoute(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	var in struct {
		Name  string `json:"name"`
		Stops []Stop `json:"stops"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	id, route, ok := h.ownRoute(w, r, person, true)
	if !ok {
		return
	}
	name := clean(in.Name, maxName)
	if name == "" {
		web.Error(w, http.StatusBadRequest, "Give the route a name.")
		return
	}
	list, err := checkStops(in.Stops, route.Length)
	if err != nil {
		h.refuse(w, err, http.StatusBadRequest)
		return
	}
	stops, err := json.Marshal(list)
	if err == nil {
		_, err = h.db.ExecContext(r.Context(), `UPDATE journey_routes SET name = ?, stops = ? WHERE id = ?`, name, string(stops), id)
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	h.get(w, r)
}

// milestones checks a pasted answer and saves nothing. Without a text it only says
// where the way goes, for the question to the language model.
func (h handler) milestones(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	var in struct {
		Text string `json:"text"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	id, route, ok := h.ownRoute(w, r, person, true)
	if !ok {
		return
	}
	packed, err := h.wayOf(r.Context(), id)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	way, err := unpackWay(packed)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	var out struct {
		Along    []pass   `json:"along"`
		Stops    []Stop   `json:"stops"`
		Problems []string `json:"problems"`
	}
	out.Along, out.Stops, out.Problems = way.along(12), route.Stops, []string{}
	if strings.TrimSpace(in.Text) != "" {
		if out.Stops, out.Problems, err = readMilestones(in.Text, route, way); err != nil {
			h.refuse(w, err, http.StatusBadRequest)
			return
		}
	}
	web.JSON(w, http.StatusOK, out)
}

func (h handler) removeRoute(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	id, _, ok := h.ownRoute(w, r, person, true)
	if !ok {
		return
	}
	res, err := h.db.ExecContext(r.Context(), `DELETE FROM journey_routes WHERE id = ?1
		AND NOT EXISTS (SELECT 1 FROM journeys WHERE route = 'own-' || ?1)`, id)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		web.Error(w, http.StatusConflict, "A journey uses this route. Delete that journey first.")
		return
	}
	h.get(w, r)
}
