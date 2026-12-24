package island

import (
	"context"
	"database/sql"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/exercises"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/journey"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/running"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

// looks are the buildings that the screens can draw.
var looks = []string{
	"fortress", "windmill", "bridge", "tower", "mushrooms", "roses", "temple",
	"aqueduct", "observatory", "clock", "forge", "baths", "train",
}

// usual is the building of each exercise that comes with the app.
var usual = map[string]string{
	"push-ups": "fortress", "crunches": "windmill", "plank": "bridge", "side-plank": "tower",
	"dead-bugs": "mushrooms", "bulgarian-split-squats": "roses", "squats": "temple", "wall-sit": "aqueduct",
}

// byUnit is the building of someone's own exercise, until they choose another.
var byUnit = map[string]string{
	"reps": "observatory", "seconds": "clock", "weight": "forge", "metres": "baths", "kilometres": "train",
}

type building struct {
	Exercise  int64   `json:"exercise"`
	Name      string  `json:"name"`
	Unit      string  `json:"unit"`
	CountName string  `json:"count_name"`
	Look      string  `json:"look"`
	Chosen    bool    `json:"chosen"`
	Amount    int64   `json:"amount"`
	Since     string  `json:"since"`
	Levels    []Level `json:"levels"`
}

type answer struct {
	On        bool   `json:"on"`
	MayChange bool   `json:"may_change"` // false for a profile that belongs to another login
	Today     string `json:"today"`
	Year      int    `json:"year"`
	Years     []int  `json:"years"` // the newest first
	State     string `json:"state"` // waiting, growing or finished
	Seed      int64  `json:"seed"`
	Days      []Day  `json:"days"` // from 1 January to today or to the end of the year
	// Buildings are the exercises done in the year.
	Buildings []building `json:"buildings"`
	Towers    []Tower    `json:"towers"`
	Finds     []Find     `json:"finds"`
	Possible  []string   `json:"possible"`
	// Hunts are the weekly treasure hunts that have begun, the oldest first.
	Hunts []Hunt `json:"hunts"`
	// Counts names the exercises on this person's list that count for the newest hunt, if it
	// asks for a type of exercise.
	Counts  []string            `json:"counts"`
	Voyages []journey.Completed `json:"voyages"`
	Titles  []Title             `json:"titles"`
}

type handler struct {
	db  *sql.DB
	now func() time.Time
}

// Register adds the island routes.
//
//	GET /api/people/{person}/island                       ?year=2027, or the newest one
//	PUT /api/people/{person}/island                       {"on": true}
//	PUT /api/people/{person}/island/buildings/{exercise}  {"look": "windmill"}, or "" for the usual one
//	POST /api/people/{person}/island/treasures/{week}     opens the treasure of a finished hunt
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time) {
	h := handler{db, now}
	mux.HandleFunc("GET /api/people/{person}/island", h.get)
	mux.HandleFunc("PUT /api/people/{person}/island", h.set)
	mux.HandleFunc("PUT /api/people/{person}/island/buildings/{exercise}", h.setLook)
	mux.HandleFunc("POST /api/people/{person}/island/treasures/{week}", h.open)
}

func (h handler) get(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.db)
	if !ok {
		return
	}
	today := day.Of(h.now())
	current, _ := strconv.Atoi(today[:4])
	year := max(current, FirstYear)
	if text := r.URL.Query().Get("year"); text != "" {
		asked, err := strconv.Atoi(text)
		if err != nil || asked < FirstYear || asked > year {
			web.Error(w, http.StatusBadRequest, "There is no island for this year.")
			return
		}
		year = asked
	}
	a, err := h.build(r, person, year, today)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSONIfChanged(w, r, a)
}

func (h handler) build(r *http.Request, person int64, year int, today string) (*answer, error) {
	ctx := r.Context()
	a := &answer{Today: today, Year: year, Years: []int{}, Days: []Day{}, Buildings: []building{}, Towers: []Tower{},
		Finds: []Find{}, Possible: []string{}, Hunts: []Hunt{}, Counts: []string{}, Voyages: []journey.Completed{}, Titles: []Title{}}
	current, _ := strconv.Atoi(today[:4])
	for y := max(current, FirstYear); y >= FirstYear; y-- {
		a.Years = append(a.Years, y)
	}
	from, to := strconv.Itoa(year)+"-01-01", strconv.Itoa(year)+"-12-31"
	running, seed := false, int64(0)
	err := h.db.QueryRowContext(ctx, `SELECT island, island_seed, running FROM people WHERE id = ?`, person).
		Scan(&a.On, &seed, &running)
	if err != nil {
		return nil, err
	}
	// The id keeps two people apart who were added without a number of their own.
	a.Seed = (seed + person*104_729) % 2_147_483_647
	if a.MayChange, err = people.MayDecide(r, h.db, person); err != nil {
		return nil, err
	}
	goals, err := progress.Goals(ctx, h.db, person)
	if err != nil {
		return nil, err
	}
	a.Possible = possible(goals[year], running)
	switch {
	case today < from:
		a.State = "waiting"
		return a, nil
	case today > to:
		a.State = "finished"
	default:
		a.State = "growing"
	}
	if !a.On {
		return a, nil // nothing to work out for someone who does not want it
	}

	end := min(today, to)
	first, err := progress.FirstDate(ctx, h.db, person)
	if err != nil {
		return nil, err
	}
	if first == "" || first > from {
		first = from
	}
	all, err := progress.Load(ctx, h.db, person, first, end)
	if err != nil {
		return nil, err
	}
	days := all
	for days[0].Date < from {
		days = days[1:]
	}
	longest, err := h.longest(ctx, person)
	if err != nil {
		return nil, err
	}
	measures := map[int64]measure{}
	if a.Buildings, err = h.buildings(ctx, person, days, measures); err != nil {
		return nil, err
	}
	for _, d := range days {
		a.Days = append(a.Days, dayOf(d, measures, running))
	}
	open := today
	if a.State == "finished" {
		open = ""
	}
	a.Towers = towers(days, open)
	opened, err := h.treasures(ctx, person)
	if err != nil {
		return nil, err
	}
	earned, records := findAll(all, year, goals[year], longest, running)
	tags, err := exercises.LoadTags(ctx, h.db)
	if err != nil {
		return nil, err
	}
	a.Hunts = hunts(all, year, a.Seed, running, tags, opened)
	if a.Counts, err = h.counting(ctx, person, tags, a.Hunts); err != nil {
		return nil, err
	}
	a.Finds = withTreasures(earned, a.Hunts, a.Possible)
	a.Titles = titles(days, a.Days, records, open)
	a.Voyages, err = journey.CompletedBy(ctx, h.db, person, a.MayChange, today, from, end)
	return a, err
}

// longest is the longest single run of each date.
func (h handler) longest(ctx context.Context, person int64) (map[string]int64, error) {
	runs, err := running.Runs(ctx, h.db, person)
	if err != nil {
		return nil, err
	}
	longest := map[string]int64{}
	for _, x := range runs {
		longest[x.Date] = max(longest[x.Date], x.DistanceM)
	}
	return longest, nil
}

// counting names the exercises that count for the newest hunt.
func (h handler) counting(ctx context.Context, person int64, tags exercises.Tags, hunts []Hunt) ([]string, error) {
	names := []string{}
	if len(hunts) == 0 || !slices.Contains(exercises.TagNames, hunts[len(hunts)-1].Kind) {
		return names, nil
	}
	rows, err := h.db.QueryContext(ctx, `SELECT x.id, x.name FROM exercises x
		LEFT JOIN exercise_choices c ON c.exercise_id = x.id AND c.person_id = ?
		WHERE ifnull(c.shown, NOT x.hidden) ORDER BY ifnull(c.position, x.position), x.id`, person)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		if now := hunts[len(hunts)-1]; tags.On(id, now.Week) == now.Kind {
			names = append(names, name)
		}
	}
	return names, rows.Err()
}

// treasures lists what someone has opened, by the Monday of its week.
func (h handler) treasures(ctx context.Context, person int64) (map[string]treasure, error) {
	rows, err := h.db.QueryContext(ctx, `SELECT week, date, find FROM island_treasures WHERE person_id = ?`, person)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	opened := map[string]treasure{}
	for rows.Next() {
		var week string
		var t treasure
		if err := rows.Scan(&week, &t.date, &t.find); err != nil {
			return nil, err
		}
		opened[week] = t
	}
	return opened, rows.Err()
}

// open takes out what the treasure of a finished hunt holds. Opening it again, also from
// another device at the same moment, changes nothing.
func (h handler) open(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	week, today := r.PathValue("week"), day.Of(h.now())
	if !day.Valid(week) || week > today || week < strconv.Itoa(FirstYear) {
		web.Error(w, http.StatusNotFound, "There is no treasure hunt in this week.")
		return
	}
	year, _ := strconv.Atoi(week[:4])
	a, err := h.build(r, person, year, today)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	i := slices.IndexFunc(a.Hunts, func(x Hunt) bool { return x.Week == week })
	switch {
	case i < 0:
		web.Error(w, http.StatusNotFound, "There is no treasure hunt in this week.")
		return
	case a.Hunts[i].Done == "":
		web.Error(w, http.StatusConflict, "This treasure is not found yet.")
		return
	case !a.Hunts[i].Opened:
		_, err = h.db.ExecContext(r.Context(), `INSERT INTO island_treasures (person_id, week, date, find) VALUES (?, ?, ?, ?)
			ON CONFLICT DO NOTHING`, person, week, a.Hunts[i].Done, inside(a.Possible, a.Finds, a.Seed, week))
		if err == nil {
			a, err = h.build(r, person, year, today)
		}
		if err != nil {
			web.ServerError(w, err)
			return
		}
	}
	web.JSON(w, http.StatusOK, a)
}

// buildings lists the exercises done in the year, and notes how each one is measured.
func (h handler) buildings(ctx context.Context, person int64, days []progress.Day, measures map[int64]measure) ([]building, error) {
	rows, err := h.db.QueryContext(ctx, `SELECT x.id, x.slug, x.name, x.unit, x.count_name, ifnull(b.look, '')
		FROM exercises x LEFT JOIN island_buildings b ON b.exercise_id = x.id AND b.person_id = ?
		ORDER BY x.id`, person)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []building{}
	for rows.Next() {
		var b building
		var slug string
		if err := rows.Scan(&b.Exercise, &slug, &b.Name, &b.Unit, &b.CountName, &b.Look); err != nil {
			return nil, err
		}
		measures[b.Exercise] = measureOf(b.Unit, b.CountName)
		at := levels[b.Unit]
		if b.Unit == "reps" && b.CountName != "" {
			at = levels["own"]
		}
		if b.Levels, b.Amount, b.Since = grow(days, b.Exercise, at); b.Amount == 0 {
			continue
		}
		if b.Chosen = b.Look != ""; !b.Chosen {
			if b.Look = usual[slug]; b.Look == "" {
				b.Look = byUnit[b.Unit]
			}
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

func (h handler) set(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	var in struct {
		On *bool `json:"on"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if in.On == nil {
		web.Error(w, http.StatusBadRequest, "The request must hold on.")
		return
	}
	if _, err := h.db.ExecContext(r.Context(), `UPDATE people SET island = ? WHERE id = ?`, *in.On, person); err != nil {
		web.ServerError(w, err)
		return
	}
	h.get(w, r)
}

func (h handler) setLook(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	var in struct {
		Look *string `json:"look"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if in.Look == nil || *in.Look != "" && !slices.Contains(looks, *in.Look) {
		web.Error(w, http.StatusBadRequest, "Choose one of the buildings.")
		return
	}
	exercise, _ := strconv.ParseInt(r.PathValue("exercise"), 10, 64)
	var known bool
	err := h.db.QueryRowContext(r.Context(), `SELECT EXISTS (SELECT 1 FROM exercises WHERE id = ?)`, exercise).Scan(&known)
	switch {
	case err != nil:
	case !known:
		web.Error(w, http.StatusNotFound, "This exercise does not exist.")
		return
	case *in.Look == "":
		_, err = h.db.ExecContext(r.Context(), `DELETE FROM island_buildings WHERE person_id = ? AND exercise_id = ?`, person, exercise)
	default:
		_, err = h.db.ExecContext(r.Context(), `INSERT INTO island_buildings (person_id, exercise_id, look) VALUES (?, ?, ?)
			ON CONFLICT DO UPDATE SET look = excluded.look`, person, exercise, *in.Look)
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	h.get(w, r)
}
