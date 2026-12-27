package journey

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

type member struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Colour string `json:"colour"`
}

type walker struct {
	PersonID int64   `json:"person_id"`
	Status   string  `json:"status"` // invited, walking or left
	Metres   float64 `json:"metres"`
	Today    float64 `json:"today"`
	Finished *string `json:"finished"` // in a race, the day this person arrived
	Days     int     `json:"days"`     // on which they walked
	Best     float64 `json:"best"`     // metres of their longest day
	BestDay  string  `json:"best_day"`
	Most     int     `json:"most"` // days on which they walked more than anyone else, not in a race
}

type journey struct {
	ID        int64  `json:"id"`
	Route     string `json:"route"`
	Kind      string `json:"kind"` // solo, household or race
	Ride      bool   `json:"ride"` // by bike: only logged rides count, otherwise only what people walk
	From      string `json:"from"`
	State     string `json:"state"`  // upcoming, walking or finished
	Status    string `json:"status"` // the person's own: invited, walking or left
	CreatedBy *int64 `json:"created_by"`
	// The distance and everything that follows from it is everyone's together, and in
	// a race the person's own.
	Metres   float64  `json:"metres"`
	Today    float64  `json:"today"`
	Finished *string  `json:"finished"`
	Reached  []string `json:"reached"` // the day of each stop passed, without the start
	Halfway  *string  `json:"halfway"` // the day half of the way was done
	Left     *string  `json:"left"`    // the last day of someone who left
	Usual    float64  `json:"usual"`   // metres a day of everyone who takes part
	Arrival  *string  `json:"arrival"` // at the usual pace
	// Sooner is how many more metres today bring the arrival one day closer. 0 before
	// the start and after the end.
	Sooner float64 `json:"sooner"`
	// Days on which anyone walked, and the longest of them.
	Days    int      `json:"days"`
	Best    float64  `json:"best"`
	BestDay string   `json:"best_day"`
	People  []walker `json:"people"`
	// Others is what people walked who no longer take part in the household.
	Others float64 `json:"others"`
}

type answer struct {
	Today     string `json:"today"`
	On        bool   `json:"on"`
	MayChange bool   `json:"may_change"` // false for a profile that belongs to another login
	Step      Step   `json:"step"`
	// Usual is how many metres a day the person walks, to plan a journey.
	Usual float64 `json:"usual"`
	// UsualRide is the same for rides.
	UsualRide float64 `json:"usual_ride"`
	// Members are the people who can be invited or are named here. Empty for
	// someone who does not take part in the household.
	Members  []member  `json:"members"`
	Journeys []journey `json:"journeys"`
	// Routes are the ones people made that this person can see.
	Routes []Route `json:"routes"`
	// Search holds the names of the outside servers that find places and ways. Empty
	// if the search is turned off.
	Search []string `json:"search"`
}

type handler struct {
	db      *sql.DB
	now     func() time.Time
	outside *Services
}

// Register adds the journey routes.
//
//	GET    /api/journey-routes
//	GET    /api/journey-routes/{route}/{file}
//	GET    /api/people/{person}/journeys
//	PUT    /api/people/{person}/journeys        {"on": true, "step_mm": 720}, null: measured or assumed
//	POST   /api/people/{person}/journeys
//	PUT    /api/people/{person}/journeys/{id}   {"accept": true}, or false to decline or leave
//	DELETE /api/people/{person}/journeys/{id}   only by whoever created it
//
// People can make their own routes. These two ask servers outside the home:
//
//	POST   /api/people/{person}/journey-places  {"text": "Vienna"}
//	POST   /api/people/{person}/journey-routes  {"key": "…", "start": {…}, "end": {…}, "ride": false}
//
// These do not:
//
//	POST   /api/people/{person}/journey-files?key=…&start=…&end=…   a GPX file
//	GET    /api/people/{person}/journey-routes/{id}/way
//	POST   /api/people/{person}/journey-routes/{id}/milestones      {"text": "…"}, saves nothing
//	PUT    /api/people/{person}/journey-routes/{id}                 {"name": "…", "stops": […]}
//	DELETE /api/people/{person}/journey-routes/{id}
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time, outside *Services) {
	h := handler{db, now, outside}
	mux.HandleFunc("GET /api/journey-routes", func(w http.ResponseWriter, r *http.Request) {
		web.JSONIfChanged(w, r, Routes)
	})
	mux.HandleFunc("GET /api/journey-routes/{route}/{file}", serveFile)
	mux.HandleFunc("GET /api/people/{person}/journeys", h.get)
	mux.HandleFunc("PUT /api/people/{person}/journeys", h.set)
	mux.HandleFunc("POST /api/people/{person}/journeys", h.create)
	mux.HandleFunc("PUT /api/people/{person}/journeys/{id}", h.reply)
	mux.HandleFunc("DELETE /api/people/{person}/journeys/{id}", h.remove)
	mux.HandleFunc("POST /api/people/{person}/journey-places", h.places)
	mux.HandleFunc("POST /api/people/{person}/journey-routes", h.findRoute)
	mux.HandleFunc("POST /api/people/{person}/journey-files", h.upload)
	mux.HandleFunc("GET /api/people/{person}/journey-routes/{id}/way", h.ownWay)
	mux.HandleFunc("POST /api/people/{person}/journey-routes/{id}/milestones", h.milestones)
	mux.HandleFunc("PUT /api/people/{person}/journey-routes/{id}", h.changeRoute)
	mux.HandleFunc("DELETE /api/people/{person}/journey-routes/{id}", h.removeRoute)
}

func (h handler) get(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.db)
	if !ok {
		return
	}
	a, err := h.build(r, person, false)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSONIfChanged(w, r, a)
}

// build works out the whole answer. With hidden, it includes the journeys of someone
// who turned them off.
func (h handler) build(r *http.Request, person int64, hidden bool) (*answer, error) {
	ctx, today := r.Context(), day.Of(h.now())
	a := &answer{Today: today, Members: []member{}, Journeys: []journey{}, Routes: []Route{}, Search: h.outside.hosts()}
	var err error
	if a.MayChange, err = people.MayDecide(r, h.db, person); err != nil {
		return nil, err
	}
	if err = h.db.QueryRowContext(ctx, `SELECT ifnull((SELECT wanted FROM journey_settings WHERE person_id = ?), 0)`,
		person).Scan(&a.On); err != nil {
		return nil, err
	}
	members, err := h.members(ctx)
	if err != nil {
		return nil, err
	}
	joined := slices.ContainsFunc(members, func(m member) bool { return m.ID == person })
	if joined {
		a.Members = members
	}
	routes, own, err := h.known(ctx, person, a.MayChange)
	if err != nil {
		return nil, err
	}
	a.Routes = own
	if a.Journeys, err = h.journeys(ctx, person, joined, a.On || hidden, routes); err != nil {
		return nil, err
	}
	if !a.On && len(a.Journeys) == 0 {
		return a, nil // most people, every minute: nothing more to work out
	}

	spans, err := h.spans(ctx, a.Journeys)
	if err != nil {
		return nil, err
	}
	// Everyone's days are read once, from the earliest day any journey needs.
	// Walks and rides are kept apart, under whether they are by bike.
	month := day.Add(today, -usualDays)
	since := map[bool]map[int64]string{false: {person: month}, true: {person: month}}
	for _, j := range a.Journeys {
		for _, s := range spans[j.ID] {
			from := min(s.From, month)
			if old, ok := since[j.Ride][s.Person]; !ok || from < old {
				since[j.Ride][s.Person] = from
			}
		}
	}
	days := map[bool]map[int64]map[string]float64{false: {}, true: {}}
	pace := map[bool]map[int64]float64{false: {}, true: {}} // each person's usual metres a day
	for id, from := range since[true] {
		if days[true][id], err = ridden(ctx, h.db, id, from, today); err != nil {
			return nil, err
		}
		if len(days[true][id]) == 0 {
			continue // most people
		}
		first, err := firstRide(ctx, h.db, id)
		if err != nil {
			return nil, err
		}
		pace[true][id] = usual(days[true][id], first, today)
	}
	for id, from := range since[false] {
		step, err := stepsOf(ctx, h.db, id, today)
		if err != nil {
			return nil, err
		}
		if id == person {
			a.Step.MM, a.Step.Source = step.on(today), step.source
			if a.Step.Used, err = stepUsed(ctx, h.db, id, today); err != nil {
				return nil, err
			}
		}
		if days[false][id], err = walked(ctx, h.db, id, step, from, today); err != nil {
			return nil, err
		}
		first, err := firstWalk(ctx, h.db, id)
		if err != nil {
			return nil, err
		}
		pace[false][id] = usual(days[false][id], first, today)
	}
	a.Usual, a.UsualRide = metres(pace[false][person]), metres(pace[true][person])
	for i := range a.Journeys {
		j := &a.Journeys[i]
		route := routes[j.Route]
		alone := func(id int64) course {
			return follow(route, today, slices.DeleteFunc(slices.Clone(spans[j.ID]), func(s span) bool { return s.Person != id }), days[j.Ride])
		}
		var c course
		if j.Kind == "race" {
			c = alone(person)
		} else {
			c = follow(route, today, spans[j.ID], days[j.Ride])
		}
		j.State = "walking"
		if today < j.From {
			j.State = "upcoming"
		}
		j.Metres, j.Today, j.Reached = metres(c.Total), metres(c.Today), c.Reached
		if j.Reached == nil {
			j.Reached = []string{}
		}
		if c.Finished != "" {
			j.State, j.Finished = "finished", &c.Finished
		}
		if c.Halfway != "" {
			j.Halfway = &c.Halfway
		}
		if j.Status == "left" {
			last := ""
			for _, s := range spans[j.ID] {
				if s.Person == person {
					last = max(last, s.To)
				}
			}
			j.Left = &last // empty for someone who left before the first day
		}
		j.Days, j.Best, j.BestDay = c.Walk.Days, metres(c.Walk.Best), c.Walk.BestDay
		j.Others = j.Metres
		for k := range j.People {
			p := &j.People[k]
			if j.Kind == "race" {
				own := alone(p.PersonID)
				p.Metres, p.Today = metres(own.Total), metres(own.Today)
				p.Days, p.Best, p.BestDay = own.Walk.Days, metres(own.Walk.Best), own.Walk.BestDay
				if own.Finished != "" {
					p.Finished = &own.Finished
				}
				if p.PersonID == person {
					j.Usual, j.Others = pace[j.Ride][person], 0
				}
				continue
			}
			p.Metres, p.Today = metres(c.ByPerson[p.PersonID]), metres(c.OfToday[p.PersonID])
			w := c.WalkOf[p.PersonID]
			p.Days, p.Best, p.BestDay, p.Most = w.Days, metres(w.Best), w.BestDay, w.Most
			j.Others -= p.Metres
			if p.Status == "walking" {
				j.Usual += pace[j.Ride][p.PersonID]
			}
		}
		// Rounding leaves a metre or two, which is nobody.
		if j.Others = math.Max(0, j.Others); j.Others < 10 {
			j.Others = 0
		}
		j.Usual = metres(j.Usual)
		if j.State != "finished" && j.Usual >= 100 {
			// The day it goes on from is walked too: today, which is not over and counts
			// as a whole usual day, or the first day.
			left := route.Length - (c.Total - c.Today)
			after := int(math.Ceil(math.Max(left-math.Max(j.Usual, c.Today), 0) / j.Usual))
			arrival := day.Add(max(today, j.From), after)
			j.Arrival = &arrival
			if after > 0 && today >= j.From {
				j.Sooner = math.Ceil(left - float64(after-1)*j.Usual - c.Today)
			}
		}
	}
	return a, nil
}

func metres(m float64) float64 { return math.Round(m) }

func (h handler) members(ctx context.Context) ([]member, error) {
	rows, err := h.db.QueryContext(ctx, `SELECT p.id, p.name, p.colour
		FROM people p JOIN household_members m ON m.person_id = p.id ORDER BY p.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []member{}
	for rows.Next() {
		var m member
		if err := rows.Scan(&m.ID, &m.Name, &m.Colour); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

// journeys returns the person's journeys without distances, the newest first.
// Invitations are shown even to someone who has not turned journeys on, because
// otherwise nobody could answer them. Household journeys need the household, and
// name only people who still take part in it.
func (h handler) journeys(ctx context.Context, person int64, joined, on bool, routes map[string]Route) ([]journey, error) {
	rows, err := h.db.QueryContext(ctx, `
		SELECT j.id, j.route, CASE WHEN j.race THEN 'race' ELSE j.kind END, j.ride, j.first_day, j.created_by, me.status, p.person_id, p.status
		  FROM journeys j
		  JOIN journey_people me ON me.journey_id = j.id AND me.person_id = ?1 AND me.status <> 'declined'
		  JOIN journey_people p ON p.journey_id = j.id AND p.status <> 'declined'
		       AND (p.person_id = ?1 OR p.person_id IN (SELECT person_id FROM household_members))
		 WHERE (j.kind = 'solo' OR ?2) AND (?3 OR me.status = 'invited')
		 ORDER BY j.first_day DESC, j.id DESC, p.person_id`, person, joined, on)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []journey{}
	for rows.Next() {
		var j journey
		var p walker
		if err := rows.Scan(&j.ID, &j.Route, &j.Kind, &j.Ride, &j.From, &j.CreatedBy, &j.Status, &p.PersonID, &p.Status); err != nil {
			return nil, err
		}
		if _, known := routes[j.Route]; !known {
			continue
		}
		if len(list) == 0 || list[len(list)-1].ID != j.ID {
			list = append(list, j)
		}
		last := &list[len(list)-1]
		last.People = append(last.People, p)
	}
	return list, rows.Err()
}

func (h handler) spans(ctx context.Context, list []journey) (map[int64][]span, error) {
	spans := map[int64][]span{}
	for _, j := range list {
		rows, err := h.db.QueryContext(ctx, `SELECT person_id, first_day, ifnull(last_day, '')
			FROM journey_walks WHERE journey_id = ?`, j.ID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var s span
			if err := rows.Scan(&s.Person, &s.From, &s.To); err != nil {
				rows.Close()
				return nil, err
			}
			spans[j.ID] = append(spans[j.ID], s)
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return nil, err
		}
	}
	return spans, nil
}

func (h handler) set(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	var in struct {
		On     *bool  `json:"on"`
		StepMM *int64 `json:"step_mm"` // null: measured or assumed
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if in.On == nil {
		web.Error(w, http.StatusBadRequest, "The request must hold on.")
		return
	}
	if in.StepMM != nil && (*in.StepMM < 200 || *in.StepMM > 1500) {
		web.Error(w, http.StatusBadRequest, "Enter a step length between 20 and 150 cm (8 and 59 in), or leave it empty.")
		return
	}
	if _, err := h.db.ExecContext(r.Context(), `INSERT INTO journey_settings (person_id, wanted, step_mm) VALUES (?, ?, ?)
		ON CONFLICT (person_id) DO UPDATE SET wanted = excluded.wanted, step_mm = excluded.step_mm`, person, *in.On, in.StepMM); err != nil {
		web.ServerError(w, err)
		return
	}
	h.get(w, r)
}

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	var in struct {
		Key    string  `json:"key"`
		Route  string  `json:"route"`
		Kind   string  `json:"kind"`
		Ride   bool    `json:"ride"`
		From   string  `json:"from"`
		People []int64 `json:"people"` // whom to invite, without the creator
	}
	if !web.Decode(w, r, &in) {
		return
	}
	// A repeated request must not be refused because the first one worked.
	var done bool
	if err := h.db.QueryRowContext(r.Context(), `SELECT EXISTS (SELECT 1 FROM journeys WHERE client_key = ?)`, in.Key).Scan(&done); err != nil {
		web.ServerError(w, err)
		return
	}
	if done {
		h.get(w, r)
		return
	}
	a, err := h.build(r, person, false)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	known := slices.ContainsFunc(append(a.Routes, Routes...), func(r Route) bool { return r.ID == in.Route })
	shared := in.Kind == "household" || in.Kind == "race"
	slices.Sort(in.People)
	in.People = slices.Compact(in.People)
	stranger := func(id int64) bool {
		return id == person || !slices.ContainsFunc(a.Members, func(m member) bool { return m.ID == id })
	}
	problem := ""
	switch {
	case in.Key == "" || len(in.Key) > 64:
		problem = "The request must hold a key."
	case !a.On:
		problem = "Turn on virtual journeys in Settings first."
	case !known:
		problem = "Choose a route."
	case in.Kind != "solo" && !shared:
		problem = "Choose whether you go alone, together or in a race."
	case !day.Valid(in.From):
		problem = "Choose the first day."
	case in.From > day.Add(a.Today, 366):
		problem = "A journey can start up to a year from now."
	case in.Kind == "solo" && len(in.People) > 0:
		problem = "Only a shared journey has other people."
	case shared && len(a.Members) == 0:
		problem = "Turn on comparing in Settings first."
	case shared && in.From < a.Today:
		problem = "A shared journey can start today at the earliest."
	case shared && len(in.People) == 0:
		problem = "Choose at least one other person."
	case slices.ContainsFunc(in.People, stranger):
		problem = "Someone you chose no longer takes part. Open the form again."
	case busy(a.Journeys, in.Kind, in.Ride):
		problem = another(in.Kind, in.Ride)
	}
	if problem != "" {
		web.Error(w, http.StatusBadRequest, problem)
		return
	}
	err = h.change(r.Context(), func(tx *sql.Tx) error {
		res, err := tx.Exec(`INSERT INTO journeys (route, kind, race, ride, first_day, created_by, client_key) VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (client_key) DO NOTHING`, in.Route, map[bool]string{false: "solo", true: "household"}[shared], in.Kind == "race", in.Ride, in.From, person, in.Key)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return err // 0: the same form was sent twice
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO journey_people VALUES (?, ?, 'walking')`, id, person); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO journey_walks VALUES (?, ?, ?, NULL)`, id, person, in.From); err != nil {
			return err
		}
		for _, p := range in.People {
			if _, err := tx.Exec(`INSERT INTO journey_people VALUES (?, ?, 'invited')`, id, p); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		web.ServerError(w, err)
		return
	}
	h.get(w, r)
}

func another(kind string, ride bool) string {
	bike := ""
	if ride {
		bike = " by bike"
	}
	switch kind {
	case "solo":
		return "You are already on a journey of your own" + bike + ". Finish or delete it first."
	case "household":
		return "You are already on a shared journey" + bike + ". Finish or leave it first."
	}
	return "You are already in a race" + bike + ". Finish or leave it first."
}

// busy reports whether someone is on an unfinished journey of a kind. One of each
// is allowed on foot, as all move with the same steps, and one of each by bike.
func busy(list []journey, kind string, ride bool) bool {
	return slices.ContainsFunc(list, func(j journey) bool {
		return j.Kind == kind && j.Ride == ride && j.Status == "walking" && j.State != "finished"
	})
}

var errGone = errors.New("no such journey")

func (h handler) reply(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	var in struct {
		Accept *bool `json:"accept"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if in.Accept == nil {
		web.Error(w, http.StatusBadRequest, "The request must hold accept.")
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	today := day.Of(h.now())
	// Someone who turned journeys off sees only invitations, but still walks on others.
	a, err := h.build(r, person, true)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	list := a.Journeys
	i := slices.IndexFunc(list, func(j journey) bool { return j.ID == id && j.Kind != "solo" })
	switch {
	case i < 0:
		web.Error(w, http.StatusNotFound, "This journey no longer exists.")
		return
	case *in.Accept && list[i].Status != "walking" && list[i].State == "finished":
		web.Error(w, http.StatusConflict, "This journey has already reached its end.")
		return
	case *in.Accept && list[i].Status != "walking" && busy(list, list[i].Kind, list[i].Ride):
		web.Error(w, http.StatusConflict, another(list[i].Kind, list[i].Ride))
		return
	}
	err = h.change(r.Context(), func(tx *sql.Tx) error {
		if !*in.Accept {
			return leave(tx, person, today, id)
		}
		res, err := tx.Exec(`UPDATE journey_people SET status = 'walking'
			WHERE journey_id = ? AND person_id = ? AND status <> 'walking'`, id, person)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO journey_settings (person_id, wanted) VALUES (?, 1)
			ON CONFLICT (person_id) DO UPDATE SET wanted = 1`, person); err != nil {
			return err
		}
		if list[i].Kind == "race" {
			// Everyone in a race starts on the same day, whenever they answer.
			if _, err := tx.Exec(`DELETE FROM journey_walks WHERE journey_id = ? AND person_id = ?`, id, person); err != nil {
				return err
			}
			_, err = tx.Exec(`INSERT INTO journey_walks VALUES (?, ?, ?, NULL)`, id, person, list[i].From)
			return err
		}
		// Back on the day of leaving: that day must not count twice.
		if res, err = tx.Exec(`UPDATE journey_walks SET last_day = NULL
			WHERE journey_id = ? AND person_id = ? AND last_day >= ?`, id, person, today); err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n > 0 {
			return err
		}
		_, err = tx.Exec(`INSERT INTO journey_walks VALUES (?, ?, ?, NULL)`, id, person, max(today, list[i].From))
		return err
	})
	if err != nil {
		web.ServerError(w, err)
		return
	}
	h.get(w, r)
}

// leave ends someone's part in one shared journey. The day itself still counts.
func leave(tx *sql.Tx, person int64, today string, id int64) error {
	if _, err := tx.Exec(`UPDATE journey_people SET status = CASE status WHEN 'invited' THEN 'declined' ELSE 'left' END
		WHERE journey_id = ? AND person_id = ? AND status IN ('invited', 'walking')`, id, person); err != nil {
		return err
	}
	return endWalks(tx, `journey_id = ? AND person_id = ?`, today, id, person)
}

func endWalks(tx *sql.Tx, where, today string, args ...any) error {
	// Someone who leaves before the first day has walked nothing.
	if _, err := tx.Exec(`DELETE FROM journey_walks WHERE last_day IS NULL AND first_day > ? AND `+where,
		append([]any{today}, args...)...); err != nil {
		return err
	}
	_, err := tx.Exec(`UPDATE journey_walks SET last_day = ? WHERE last_day IS NULL AND `+where,
		append([]any{today}, args...)...)
	return err
}

// LeaveShared takes a person out of all shared journeys. Leaving the household
// calls it, so that nothing they walk afterwards reaches the others.
func LeaveShared(tx *sql.Tx, person int64, today string) error {
	const shared = `person_id = ? AND journey_id IN (SELECT id FROM journeys WHERE kind = 'household')`
	if err := endWalks(tx, shared, today, person); err != nil {
		return err
	}
	_, err := tx.Exec(`UPDATE journey_people SET status = CASE status WHEN 'invited' THEN 'declined' ELSE 'left' END
		WHERE status IN ('invited', 'walking') AND `+shared, person)
	return err
}

func (h handler) remove(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, h.db)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	res, err := h.db.ExecContext(r.Context(), `DELETE FROM journeys WHERE id = ? AND created_by = ?`, id, person)
	if err == nil {
		var n int64
		if n, err = res.RowsAffected(); err == nil && n == 0 {
			err = errGone
		}
	}
	switch {
	case errors.Is(err, errGone):
		web.Error(w, http.StatusNotFound, "This journey no longer exists.")
	case err != nil:
		web.ServerError(w, err)
	default:
		h.get(w, r)
	}
}

func (h handler) change(ctx context.Context, work func(*sql.Tx) error) error {
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := work(tx); err != nil {
		return err
	}
	return tx.Commit()
}
