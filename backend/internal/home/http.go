package home

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/goals"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/week"
)

var (
	timeRE  = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	phoneRE = regexp.MustCompile(`^mobile_app_[a-z0-9_]+$`)
)

type sensorJSON struct {
	EntityID string `json:"entity_id"`
	Name     string `json:"name"`
	State    string `json:"state"`
}

type sensorsJSON struct {
	On   bool         `json:"on"`
	List []sensorJSON `json:"list"` // what Home Assistant gets, or would get
}

type remindersJSON struct {
	Phone    string `json:"phone"` // "" means no reminders
	Steps    bool   `json:"steps"`
	StepsAt  string `json:"steps_at"`
	Streak   bool   `json:"streak"`
	StreakAt string `json:"streak_at"`
	Summary  bool   `json:"summary"`
}

type phone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// settings are only filled in for the person they belong to.
type settings struct {
	MayChange   bool           `json:"may_change"`
	Sensors     *sensorsJSON   `json:"sensors"`
	Reminders   *remindersJSON `json:"reminders"`
	Phones      []phone        `json:"phones"`
	PhonesError string         `json:"phones_error"`
}

type weekly struct {
	On      bool   `json:"on"`
	ReadyAt string `json:"ready_at"`
	Ready   string `json:"ready"` // Monday of the newest summary, "" while there is none
	First   string `json:"first"` // Monday of the oldest one
	Seen    bool   `json:"seen"`  // the newest one was opened
}

// Register adds the routes.
//
//	GET  /api/people/{person}/home             sensors, reminders and the phones to choose from
//	PUT  /api/people/{person}/home/sensors     {"on": true}
//	PUT  /api/people/{person}/home/reminders
//	POST /api/people/{person}/home/test        sends a test notification
//	GET  /api/people/{person}/weekly           settings of the weekly summary
//	PUT  /api/people/{person}/weekly           {"on": true, "ready_at": "20:00"}
//	PUT  /api/people/{person}/weekly/seen      {"week": "2027-01-04"}
//	GET  /api/people/{person}/weeks/{monday}   one summary
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/people/{person}/home", s.get)
	mux.HandleFunc("PUT /api/people/{person}/home/sensors", s.putSensors)
	mux.HandleFunc("PUT /api/people/{person}/home/reminders", s.putReminders)
	mux.HandleFunc("POST /api/people/{person}/home/test", s.test)
	mux.HandleFunc("GET /api/people/{person}/weekly", s.getWeekly)
	mux.HandleFunc("PUT /api/people/{person}/weekly", s.putWeekly)
	mux.HandleFunc("PUT /api/people/{person}/weekly/seen", s.putSeen)
	mux.HandleFunc("GET /api/people/{person}/weeks/{monday}", s.getWeek)
}

func (s *Service) get(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, s.db)
	if !ok {
		return
	}
	var out settings
	var err error
	if out.MayChange, err = people.MayDecide(r, s.db, person); err == nil && out.MayChange {
		if out.Sensors, err = s.sensorsOf(r.Context(), person); err == nil {
			out.Reminders, err = s.remindersOf(r.Context(), person)
		}
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	if out.MayChange {
		out.Phones = []phone{}
		ids, err := s.ha.Phones(r.Context())
		if err != nil {
			log.Printf("list phones: %v", err)
			out.PhonesError = "Home Assistant's list of phones is not available right now."
		}
		for _, id := range ids {
			out.Phones = append(out.Phones, phone{id, phoneName(id)})
		}
	}
	web.JSON(w, http.StatusOK, out)
}

// phoneName makes "mobile_app_annas_iphone" readable. Home Assistant only gives this
// form of the name.
func phoneName(id string) string {
	words := strings.Split(strings.TrimPrefix(id, "mobile_app_"), "_")
	for i, word := range words {
		switch word {
		case "":
		case "iphone":
			words[i] = "iPhone"
		case "ipad":
			words[i] = "iPad"
		default:
			if i == 0 {
				words[i] = strings.ToUpper(word[:1]) + word[1:]
			}
		}
	}
	return strings.Join(words, " ")
}

func (s *Service) sensorsOf(ctx context.Context, person int64) (*sensorsJSON, error) {
	var name string
	var stepSensor bool
	if err := s.db.QueryRowContext(ctx, `SELECT name, step_sensor <> '' FROM people WHERE id = ?`, person).Scan(&name, &stepSensor); err != nil {
		return nil, err
	}
	out := &sensorsJSON{List: []sensorJSON{}}
	part := namePart(name, person)
	err := s.db.QueryRowContext(ctx, `SELECT name_part, wanted FROM published_sensors WHERE person_id = ?`, person).Scan(&part, &out.On)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	n, err := progress.Today(ctx, s.db, person, s.now())
	if err != nil {
		return nil, err
	}
	for _, e := range entities(part, name, stepSensor, n) {
		state := e.State
		if unit, ok := e.Attributes["unit_of_measurement"].(string); ok {
			state += " " + unit
		}
		label := strings.TrimPrefix(e.Attributes["friendly_name"].(string), name+" ")
		out.List = append(out.List, sensorJSON{e.ID, strings.ToUpper(label[:1]) + label[1:], strings.ReplaceAll(state, "_", " ")})
	}
	return out, nil
}

func (s *Service) putSensors(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, s.db)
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
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.wantSensors(r.Context(), person, *in.On); err != nil {
		web.ServerError(w, err)
		return
	}
	// At once rather than within a minute. If it fails, the timer tries again.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := s.sendSensors(ctx, false); err != nil {
		log.Printf("sensors not sent yet: %v", err)
	}
	out, err := s.sensorsOf(r.Context(), person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, out)
}

func (s *Service) remindersOf(ctx context.Context, person int64) (*remindersJSON, error) {
	out := &remindersJSON{StepsAt: "19:00", StreakAt: "21:00"}
	err := s.db.QueryRowContext(ctx, `SELECT phone, steps, steps_at, streak, streak_at, summary FROM reminders WHERE person_id = ?`, person).
		Scan(&out.Phone, &out.Steps, &out.StepsAt, &out.Streak, &out.StreakAt, &out.Summary)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return out, err
}

func (s *Service) putReminders(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, s.db)
	if !ok {
		return
	}
	var in remindersJSON
	if !web.Decode(w, r, &in) {
		return
	}
	if !timeRE.MatchString(in.StepsAt) || !timeRE.MatchString(in.StreakAt) {
		web.Error(w, http.StatusBadRequest, "Enter a time such as 19:00.")
		return
	}
	if in.Phone != "" && !phoneRE.MatchString(in.Phone) {
		web.Error(w, http.StatusBadRequest, "Choose a phone from the list.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	was, err := s.remindersOf(r.Context(), person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	at, err := s.readyAt(r.Context(), person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	now := s.now().In(day.Location)
	fresh := was.Phone == "" // nothing was sent before
	_, err = s.db.ExecContext(r.Context(), `
		INSERT INTO reminders (person_id, phone, steps, steps_at, streak, streak_at, summary, steps_done, streak_done, summary_done)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ifnull(?8, ''), ifnull(?9, ''), ifnull(?10, ''))
		ON CONFLICT (person_id) DO UPDATE SET phone = ?2, steps = ?3, steps_at = ?4, streak = ?5, streak_at = ?6, summary = ?7,
			steps_done = ifnull(?8, steps_done), streak_done = ifnull(?9, streak_done), summary_done = ifnull(?10, summary_done),
			shown = CASE phone WHEN ?2 THEN shown ELSE '' END`,
		person, in.Phone, in.Steps, in.StepsAt, in.Streak, in.StreakAt, in.Summary,
		start(fresh || in.Steps != was.Steps || in.StepsAt != was.StepsAt, in.StepsAt, now),
		start(fresh || in.Streak != was.Streak || in.StreakAt != was.StreakAt, in.StreakAt, now),
		start(fresh || in.Summary != was.Summary, at, now))
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, in)
}

// start returns what to note as the last day of a reminder after a change, or nil to
// leave it. A time that has already passed today starts tomorrow, because otherwise the
// choice itself would set off a reminder. A time still to come counts today.
func start(changed bool, at string, now time.Time) any {
	switch {
	case !changed:
		return nil
	case at <= now.Format("15:04"):
		return now.Format(time.DateOnly)
	}
	return ""
}

func (s *Service) test(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, s.db)
	if !ok {
		return
	}
	saved, err := s.remindersOf(r.Context(), person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	if saved.Phone == "" {
		web.Error(w, http.StatusConflict, "Choose a phone first.")
		return
	}
	phones, err := s.ha.Phones(r.Context())
	if err == nil && !slices.Contains(phones, saved.Phone) {
		web.Error(w, http.StatusConflict, "Home Assistant no longer knows this phone. Choose another one.")
		return
	}
	if err == nil {
		err = s.ha.Notify(r.Context(), saved.Phone, ha.Notification{
			Title: "Fitness Tracker", Message: "This phone gets your reminders.", Tag: tag(person) + "-test",
		})
	}
	if err != nil {
		log.Printf("test notification: %v", err)
		web.Error(w, http.StatusBadGateway, "Home Assistant could not send the notification. The app log has the details.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) readyAt(ctx context.Context, person int64) (string, error) {
	at := "20:00"
	err := s.db.QueryRowContext(ctx, `SELECT ready_at FROM weekly_summaries WHERE person_id = ?`, person).Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return at, err
}

func (s *Service) weeklyOf(ctx context.Context, person int64) (*weekly, error) {
	out := &weekly{ReadyAt: "20:00"}
	var seen string
	err := s.db.QueryRowContext(ctx, `SELECT wanted, ready_at, seen FROM weekly_summaries WHERE person_id = ?`, person).
		Scan(&out.On, &out.ReadyAt, &seen)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if !out.On {
		return out, nil
	}
	first, err := progress.FirstDate(ctx, s.db, person)
	if err != nil || first == "" {
		return out, err
	}
	if ready := week.Ready(s.now(), out.ReadyAt); ready >= goals.Monday(first) {
		out.Ready, out.First, out.Seen = ready, goals.Monday(first), seen >= ready
	}
	return out, nil
}

func (s *Service) getWeekly(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, s.db)
	if !ok {
		return
	}
	s.answerWeekly(w, r, person)
}

func (s *Service) answerWeekly(w http.ResponseWriter, r *http.Request, person int64) {
	out, err := s.weeklyOf(r.Context(), person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSONIfChanged(w, r, out)
}

func (s *Service) putWeekly(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, s.db)
	if !ok {
		return
	}
	var in struct {
		On      *bool  `json:"on"`
		ReadyAt string `json:"ready_at"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if in.On == nil || !timeRE.MatchString(in.ReadyAt) {
		web.Error(w, http.StatusBadRequest, "Enter a time such as 20:00.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	was, err := s.weeklyOf(r.Context(), person)
	if err == nil {
		_, err = s.db.ExecContext(r.Context(), `INSERT INTO weekly_summaries (person_id, wanted, ready_at) VALUES (?1, ?2, ?3)
			ON CONFLICT (person_id) DO UPDATE SET wanted = ?2, ready_at = ?3`, person, *in.On, in.ReadyAt)
	}
	if err == nil {
		_, err = s.db.ExecContext(r.Context(), `UPDATE reminders SET summary_done = ifnull(?, summary_done) WHERE person_id = ?`,
			start(!was.On || was.ReadyAt != in.ReadyAt, in.ReadyAt, s.now().In(day.Location)), person)
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	s.answerWeekly(w, r, person)
}

func (s *Service) putSeen(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, s.db)
	if !ok {
		return
	}
	var in struct {
		Week string `json:"week"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if !day.Valid(in.Week) || in.Week > day.Of(s.now()) {
		web.Error(w, http.StatusBadRequest, "This is not a week.")
		return
	}
	if _, err := s.db.ExecContext(r.Context(), `UPDATE weekly_summaries SET seen = MAX(seen, ?) WHERE person_id = ?`, in.Week, person); err != nil {
		web.ServerError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) getWeek(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, s.db)
	if !ok {
		return
	}
	monday, today := r.PathValue("monday"), day.Of(s.now())
	if !day.Valid(monday) || goals.Monday(monday) != monday || monday > today {
		web.Error(w, http.StatusBadRequest, fmt.Sprintf("%q is not the Monday of a week so far.", monday))
		return
	}
	out, err := week.Build(r.Context(), s.db, person, monday, today)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, out)
}
