package home

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/goals"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/week"
)

const (
	// A reminder that could not be sent in this time is left out for the day: late at
	// night, after a restart, it would only disturb.
	window = time.Hour
	// A shorter streak is no loss worth a message.
	shortestStreak = 2
	// Steps older than this are shown with their time.
	fresh = 30 * time.Minute
)

type reminder struct {
	person                             int64
	phone                              string
	steps, streak, summary             bool
	stepsAt, streakAt, summaryAt       string
	stepsDone, streakDone, summaryDone string
	shown, shownDay                    string
	stepSensor                         bool
}

const selectReminders = `SELECT r.person_id, r.phone, r.steps, r.steps_at, r.steps_done, r.streak, r.streak_at, r.streak_done,
		r.summary AND ifnull(w.wanted, 0), ifnull(w.ready_at, ''), r.summary_done, r.shown, r.shown_day, p.step_sensor <> ''
	FROM reminders r JOIN people p ON p.id = r.person_id LEFT JOIN weekly_summaries w ON w.person_id = r.person_id
	WHERE r.phone <> '' ORDER BY r.person_id`

// remind sends what is due. A failure for one person does not stop the others.
func (s *Service) remind(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, selectReminders)
	if err != nil {
		return err
	}
	defer rows.Close()
	var list []reminder
	for rows.Next() {
		var r reminder
		if err := rows.Scan(&r.person, &r.phone, &r.steps, &r.stepsAt, &r.stepsDone, &r.streak, &r.streakAt, &r.streakDone,
			&r.summary, &r.summaryAt, &r.summaryDone, &r.shown, &r.shownDay, &r.stepSensor); err != nil {
			return err
		}
		list = append(list, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	var errs []error
	for _, r := range list {
		if err := s.remindPerson(ctx, r, s.now().In(day.Location)); err != nil {
			errs = append(errs, fmt.Errorf("reminder of person %d: %w", r.person, err))
		}
	}
	return errors.Join(errs...)
}

// due reports whether a reminder for the time at should go out now.
func due(on bool, at, done string, now time.Time) bool {
	if !on || done >= now.Format(time.DateOnly) {
		return false
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", now.Format(time.DateOnly)+" "+at, now.Location())
	return err == nil && !now.Before(t) && now.Before(t.Add(window))
}

func (s *Service) remindPerson(ctx context.Context, r reminder, now time.Time) error {
	date := now.Format(time.DateOnly)
	stepsDue := due(r.steps && r.stepSensor, r.stepsAt, r.stepsDone, now)
	streakDue := due(r.streak, r.streakAt, r.streakDone, now)
	summaryDue := now.Weekday() == time.Sunday && due(r.summary, r.summaryAt, r.summaryDone, now)
	if !stepsDue && !streakDue && !summaryDue && r.shown == "" {
		return nil
	}

	if summaryDue {
		sum, err := week.Build(ctx, s.db, r.person, goals.Monday(date), date)
		if err != nil {
			return err
		}
		if !sum.Empty() {
			units, err := people.UnitsOf(ctx, s.db, r.person)
			if err != nil {
				return err
			}
			if err := s.ha.Notify(ctx, r.phone, summaryText(sum, r.person, units)); err != nil {
				return err
			}
		}
		if err := s.done(ctx, r.person, "summary_done", date); err != nil {
			return err
		}
	}

	if !stepsDue && !streakDue && r.shown == "" {
		return nil
	}
	n, err := progress.Today(ctx, s.db, r.person, now)
	if err != nil {
		return err
	}
	left := n.Day.StepTarget - stepsOf(n)
	// Without steps from today, "10,000 left" would only mean that the phone was silent.
	// On a day off nothing is asked for, and no streak can end.
	stepsLeft := left > 0 && n.Day.Steps != nil && !n.Day.Off
	atRisk := n.Streak.Current >= shortestStreak && !n.Day.Active() && !n.Day.Off

	send := ""
	switch {
	case streakDue && atRisk: // says how many steps are left as well
		send = "streak"
	case stepsDue && stepsLeft:
		send = "steps"
	}
	if send != "" {
		synced, err := s.synced(ctx, r.person)
		if err != nil {
			return err
		}
		note := stepsText(n, synced, now)
		if send == "streak" {
			note = streakText(n, r.stepSensor && stepsLeft)
		}
		note.Tag = tag(r.person)
		if err := s.ha.Notify(ctx, r.phone, note); err != nil {
			return err
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE reminders SET shown = ?, shown_day = ? WHERE person_id = ?`, send, date, r.person); err != nil {
			return err
		}
	} else if r.shown != "" && (r.shownDay != date || n.Day.Off || r.shown == "steps" && left <= 0 || r.shown == "streak" && n.Day.Active()) {
		// Done, yesterday's, or a day off by now: take it off the phone. One try is enough for that.
		if err := s.ha.Clear(ctx, r.phone, tag(r.person)); err != nil {
			log.Printf("old reminder of person %d not taken off the phone: %v", r.person, err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE reminders SET shown = '' WHERE person_id = ?`, r.person); err != nil {
			return err
		}
	}
	if stepsDue && (n.Day.Steps != nil || n.Day.StepTarget == 0 || send == "streak") { // otherwise the phone may still send its steps
		if err := s.done(ctx, r.person, "steps_done", date); err != nil {
			return err
		}
	}
	if streakDue {
		return s.done(ctx, r.person, "streak_done", date)
	}
	return nil
}

func (s *Service) done(ctx context.Context, person int64, column, date string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE reminders SET `+column+` = ? WHERE person_id = ?`, date, person)
	return err
}

func (s *Service) synced(ctx context.Context, person int64) (time.Time, error) {
	var at string
	err := s.db.QueryRowContext(ctx, `SELECT synced_at FROM sensor_readings WHERE person_id = ? AND metric = 'steps'`, person).Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, at)
}

func tag(person int64) string { return fmt.Sprintf("fitness-tracker-%d", person) }

func stepsText(n *progress.Now, synced, now time.Time) ha.Notification {
	steps, target := stepsOf(n), n.Day.StepTarget
	text := fmt.Sprintf("%s of %s so far.", whole(steps), whole(target))
	if !synced.IsZero() && now.Sub(synced) > fresh {
		text = fmt.Sprintf("%s of %s at %s, when your phone last sent its steps.", whole(steps), whole(target), synced.In(day.Location).Format("15:04"))
	}
	return ha.Notification{Title: plural(target-steps, "step") + " left today", Message: text}
}

func streakText(n *progress.Now, stepsLeft bool) ha.Notification {
	text := "Log any exercise to keep it."
	if stepsLeft {
		text = fmt.Sprintf("Log any exercise or walk %s to keep it.", plural(n.Day.StepTarget-stepsOf(n), "more step"))
	}
	return ha.Notification{Title: fmt.Sprintf("Your %d-day streak ends today", n.Streak.Current), Message: text}
}

func summaryText(w *week.Summary, person int64, units people.Units) ha.Notification {
	title := fmt.Sprintf("Your week: %s", plural(int64(w.ActiveDays), "active day"))
	parts := []string{}
	if w.Steps != nil {
		title = fmt.Sprintf("Your week: %s", plural(*w.Steps, "step"))
		if w.StepsChange != nil && *w.StepsChange != 0 {
			direction := "more"
			if *w.StepsChange < 0 {
				direction = "fewer"
			}
			parts = append(parts, fmt.Sprintf("%d%% %s than the week before", max(*w.StepsChange, -*w.StepsChange), direction))
		}
		parts = append(parts, plural(int64(w.ActiveDays), "active day"))
	}
	if w.ExerciseDays > 0 {
		parts = append(parts, "exercise on "+plural(int64(w.ExerciseDays), "day"))
	}
	if len(w.Goals) > 0 {
		reached := 0
		for _, g := range w.Goals {
			if g.Done >= g.Target {
				reached++
			}
		}
		parts = append(parts, fmt.Sprintf("%d of %s reached", reached, plural(int64(len(w.Goals)), "weekly goal")))
	}
	if w.Runs > 0 {
		parts = append(parts, units.DistanceText(w.RunM)+" run")
	}
	text := strings.Join(parts, " · ")
	if text == "" {
		text = "Open the app to see it."
	}
	return ha.Notification{Title: title, Message: text, Tag: tag(person) + "-week"}
}

// whole writes 12345 as 12,345.
func whole(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func plural(n int64, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return whole(n) + " " + word + "s"
}
