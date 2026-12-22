package household

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

const maxChallengeDays = 366

type member struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Colour string `json:"colour"`
	// running is false for someone who does not want to see anything about runs.
	running bool
}

type comparison struct {
	ID   string `json:"id"` // week, last_week or month
	From string `json:"from"`
	To   string `json:"to"`
	Rows []row  `json:"rows"`
}

// row is one person in a comparison. Null means that nothing can be said yet.
type row struct {
	PersonID     int64    `json:"person_id"`
	Steps        *float64 `json:"steps"`
	Usual        *float64 `json:"usual"` // per cent
	ActiveDays   *float64 `json:"active_days"`
	ExerciseDays *float64 `json:"exercise_days"`
	RunKm        *float64 `json:"run_km"`
}

type challenge struct {
	ID        int64         `json:"id"`
	Name      string        `json:"name"`
	Mode      string        `json:"mode"`
	Measure   string        `json:"measure"`
	Target    *int64        `json:"target"`
	From      string        `json:"from"`
	To        string        `json:"to"`
	State     string        `json:"state"` // upcoming, running or finished
	CreatedBy *int64        `json:"created_by"`
	People    []participant `json:"people"`
}

type participant struct {
	PersonID int64  `json:"person_id"`
	Status   string `json:"status"` // invited or accepted
	// Course is the score after each day. Null: this measure needs a week of
	// steps before the start.
	Course []float64 `json:"course"`
}

type answer struct {
	Today  string `json:"today"`
	Joined bool   `json:"joined"`
	// MayChange is false for a profile that belongs to another login.
	MayChange bool `json:"may_change"`
	// The rest is empty for someone who has not joined.
	Members    []member     `json:"members"`
	Periods    []comparison `json:"periods"`
	Challenges []challenge  `json:"challenges"`
}

type handler struct {
	db  *sql.DB
	now func() time.Time
}

// Register adds the household routes.
//
//	GET    /api/people/{person}/household
//	PUT    /api/people/{person}/household               {"joined": true}
//	POST   /api/people/{person}/challenges
//	PUT    /api/people/{person}/challenges/{id}         {"accept": true}, or false to decline or leave
//	DELETE /api/people/{person}/challenges/{id}         only by whoever created it
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time) {
	h := handler{db, now}
	mux.HandleFunc("GET /api/people/{person}/household", h.get)
	mux.HandleFunc("PUT /api/people/{person}/household", h.join)
	mux.HandleFunc("POST /api/people/{person}/challenges", h.create)
	mux.HandleFunc("PUT /api/people/{person}/challenges/{id}", h.reply)
	mux.HandleFunc("DELETE /api/people/{person}/challenges/{id}", h.remove)
}

// mayChange reports whether this login may decide for a person. A profile linked
// to a login is decided on from that login only. One without a login of its own
// can be decided on by anyone, because its owner has no other way.
func (h handler) mayChange(r *http.Request, person int64) (bool, error) {
	var owner sql.NullString
	if err := h.db.QueryRowContext(r.Context(), `SELECT ha_user_id FROM people WHERE id = ?`, person).Scan(&owner); err != nil {
		return false, err
	}
	user, _ := ingress.UserFrom(r.Context())
	return !owner.Valid || owner.String == user.ID, nil
}

// actor returns the person a change is for, or answers the request itself.
func (h handler) actor(w http.ResponseWriter, r *http.Request) (int64, bool) {
	person, ok := people.FromPath(w, r, h.db)
	if !ok {
		return 0, false
	}
	allowed, err := h.mayChange(r, person)
	if err != nil {
		web.ServerError(w, err)
		return 0, false
	}
	if !allowed {
		web.Error(w, http.StatusForbidden, "This profile belongs to another login. Only that person can decide this.")
		return 0, false
	}
	return person, true
}

func (h handler) members(ctx context.Context) ([]member, error) {
	rows, err := h.db.QueryContext(ctx, `SELECT p.id, p.name, p.colour, p.running
		FROM people p JOIN household_members m ON m.person_id = p.id ORDER BY p.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []member{}
	for rows.Next() {
		var m member
		if err := rows.Scan(&m.ID, &m.Name, &m.Colour, &m.running); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func has(list []member, id int64) bool {
	return slices.ContainsFunc(list, func(m member) bool { return m.ID == id })
}

func (h handler) get(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.db)
	if !ok {
		return
	}
	a, err := h.build(r, person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSONIfChanged(w, r, a)
}

func (h handler) build(r *http.Request, person int64) (*answer, error) {
	ctx, today := r.Context(), day.Of(h.now())
	a := &answer{Today: today, Members: []member{}, Periods: []comparison{}, Challenges: []challenge{}}
	var err error
	if a.MayChange, err = h.mayChange(r, person); err != nil {
		return nil, err
	}
	members, err := h.members(ctx)
	if err != nil {
		return nil, err
	}
	if a.Joined = has(members, person); !a.Joined {
		return a, nil
	}
	a.Members = members
	if a.Challenges, err = h.challenges(ctx, person, members, today); err != nil {
		return nil, err
	}

	list := periods(today)
	from := today
	for _, p := range list {
		from = min(from, p.From)
	}
	for _, c := range a.Challenges {
		from = min(from, c.From)
	}
	from = addDays(from, -usualDays)
	records := map[int64]record{}
	for _, m := range members {
		days, err := progress.Load(ctx, h.db, m.ID, from, today)
		if err != nil {
			return nil, err
		}
		records[m.ID] = record{days, today}
	}

	for _, p := range list {
		c := comparison{ID: p.ID, From: p.From, To: p.To}
		for _, m := range members {
			rec := records[m.ID]
			x := row{PersonID: m.ID, Usual: rec.score("usual", p.From, p.To),
				ActiveDays:   rec.score("active_days", p.From, p.To),
				ExerciseDays: rec.score("exercise_days", p.From, p.To)}
			if m.running {
				x.RunKm = rec.score("run_km", p.From, p.To)
			}
			if slices.ContainsFunc(rec.between(p.From, p.To), func(d progress.Day) bool { return d.Steps != nil }) {
				x.Steps = rec.score("steps", p.From, p.To)
			}
			c.Rows = append(c.Rows, x)
		}
		a.Periods = append(a.Periods, c)
	}
	for i, c := range a.Challenges {
		for j, p := range c.People {
			if p.Status == "accepted" {
				a.Challenges[i].People[j].Course = records[p.PersonID].course(c.Measure, c.From, c.To)
			}
		}
	}
	return a, nil
}

// challenges returns those the person was invited to and did not decline, the
// ones ending last first. People who left the household do not appear.
func (h handler) challenges(ctx context.Context, person int64, members []member, today string) ([]challenge, error) {
	rows, err := h.db.QueryContext(ctx, `
		SELECT c.id, c.name, c.mode, c.measure, c.target, c.first_day, c.last_day, c.created_by, p.person_id, p.status
		  FROM challenges c JOIN challenge_people p ON p.challenge_id = c.id AND p.status <> 'declined'
		 WHERE EXISTS (SELECT 1 FROM challenge_people me
		                WHERE me.challenge_id = c.id AND me.person_id = ? AND me.status <> 'declined')
		 ORDER BY c.last_day DESC, c.id DESC, p.person_id`, person)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []challenge{}
	for rows.Next() {
		var c challenge
		var p participant
		if err := rows.Scan(&c.ID, &c.Name, &c.Mode, &c.Measure, &c.Target, &c.From, &c.To, &c.CreatedBy,
			&p.PersonID, &p.Status); err != nil {
			return nil, err
		}
		if len(list) == 0 || list[len(list)-1].ID != c.ID {
			switch {
			case today < c.From:
				c.State = "upcoming"
			case today > c.To:
				c.State = "finished"
			default:
				c.State = "running"
			}
			list = append(list, c)
		}
		if has(members, p.PersonID) {
			last := &list[len(list)-1]
			last.People = append(last.People, p)
		}
	}
	return list, rows.Err()
}

func (h handler) join(w http.ResponseWriter, r *http.Request) {
	person, ok := h.actor(w, r)
	if !ok {
		return
	}
	var in struct {
		Joined *bool `json:"joined"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if in.Joined == nil {
		web.Error(w, http.StatusBadRequest, "The request must hold joined.")
		return
	}
	query, args := `DELETE FROM household_members WHERE person_id = ?`, []any{person}
	if *in.Joined {
		query = `INSERT INTO household_members (person_id, joined_at) VALUES (?, ?) ON CONFLICT DO NOTHING`
		args = append(args, h.now().UTC().Format(time.RFC3339))
	}
	if _, err := h.db.ExecContext(r.Context(), query, args...); err != nil {
		web.ServerError(w, err)
		return
	}
	h.get(w, r)
}

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	person, ok := h.actor(w, r)
	if !ok {
		return
	}
	var in struct {
		Key     string  `json:"key"`
		Name    string  `json:"name"`
		Mode    string  `json:"mode"`
		Measure string  `json:"measure"`
		Target  *int64  `json:"target"`
		From    string  `json:"from"`
		To      string  `json:"to"`
		People  []int64 `json:"people"` // whom to invite, without the creator
	}
	if !web.Decode(w, r, &in) {
		return
	}
	members, err := h.members(r.Context())
	if err != nil {
		web.ServerError(w, err)
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	slices.Sort(in.People)
	in.People = slices.Compact(in.People)
	stranger := func(id int64) bool { return id == person || !has(members, id) }
	problem := ""
	switch {
	case in.Key == "" || len(in.Key) > 64:
		problem = "The request must hold a key."
	case !has(members, person):
		problem = "Turn on comparing in Settings first."
	case in.Name == "" || len([]rune(in.Name)) > 60:
		problem = "Enter a name of up to 60 characters."
	case in.Mode != "versus" && in.Mode != "together":
		problem = "Choose the kind of challenge."
	case !slices.Contains([]string{"steps", "usual", "active_days", "exercise_days", "run_km"}, in.Measure):
		problem = "Choose what counts."
	case in.Mode == "together" && in.Measure == "usual":
		problem = "A shared target needs something that can be added up."
	case in.Mode == "together" && (in.Target == nil || *in.Target < 1 || *in.Target > 100_000_000):
		problem = "Enter the target to reach together."
	case in.Mode == "versus" && in.Target != nil:
		problem = "Only a shared challenge has a target."
	case !day.Valid(in.From) || !day.Valid(in.To):
		problem = "Choose the first and the last day."
	case in.From < day.Of(h.now()):
		problem = "A challenge can start today at the earliest."
	case in.To < in.From:
		problem = "The last day is before the first day."
	case in.To > addDays(in.From, maxChallengeDays-1):
		problem = "A challenge can last up to a year."
	case len(in.People) == 0:
		problem = "Choose at least one other person."
	case slices.ContainsFunc(in.People, stranger):
		problem = "Someone you chose no longer takes part. Open the form again."
	}
	if problem != "" {
		web.Error(w, http.StatusBadRequest, problem)
		return
	}
	if err := h.insert(r.Context(), person, in.People,
		`INSERT INTO challenges (name, mode, measure, target, first_day, last_day, created_by, client_key)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (client_key) DO NOTHING`,
		in.Name, in.Mode, in.Measure, in.Target, in.From, in.To, person, in.Key); err != nil {
		web.ServerError(w, err)
		return
	}
	h.get(w, r)
}

func (h handler) insert(ctx context.Context, creator int64, invited []int64, query string, args ...any) error {
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, query, args...)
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
	const add = `INSERT INTO challenge_people (challenge_id, person_id, status) VALUES (?, ?, ?)`
	if _, err := tx.ExecContext(ctx, add, id, creator, "accepted"); err != nil {
		return err
	}
	for _, p := range invited {
		if _, err := tx.ExecContext(ctx, add, id, p, "invited"); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (h handler) reply(w http.ResponseWriter, r *http.Request) {
	person, ok := h.actor(w, r)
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
	status := "declined"
	if *in.Accept {
		status = "accepted"
	}
	h.change(w, r, `UPDATE challenge_people SET status = ?1 WHERE challenge_id = ?2 AND person_id = ?3
		AND EXISTS (SELECT 1 FROM household_members WHERE person_id = ?3)`, status, r.PathValue("id"), person)
}

func (h handler) remove(w http.ResponseWriter, r *http.Request) {
	person, ok := h.actor(w, r)
	if !ok {
		return
	}
	h.change(w, r, `DELETE FROM challenges WHERE id = ? AND created_by = ?`, r.PathValue("id"), person)
}

func (h handler) change(w http.ResponseWriter, r *http.Request, query string, args ...any) {
	var n int64
	_, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var numErr *strconv.NumError
	if err == nil {
		var res sql.Result
		if res, err = h.db.ExecContext(r.Context(), query, args...); err == nil {
			n, err = res.RowsAffected()
		}
	}
	switch {
	case errors.As(err, &numErr) || (err == nil && n == 0):
		web.Error(w, http.StatusNotFound, "This challenge no longer exists.")
	case err != nil:
		web.ServerError(w, err)
	default:
		h.get(w, r)
	}
}
