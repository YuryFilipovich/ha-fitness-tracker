package home

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/progress"
)

const unavailable = "unavailable"

// sensorIDs are all sensors that one person can have. %s is the person's name part.
var sensorIDs = []string{
	"sensor.fitness_tracker_%s_steps_left",
	"sensor.fitness_tracker_%s_step_target_progress",
	"binary_sensor.fitness_tracker_%s_step_target_met",
	"binary_sensor.fitness_tracker_%s_active_today",
	"sensor.fitness_tracker_%s_streak",
	"sensor.fitness_tracker_%s_goal_status",
}

// entity is one sensor as Home Assistant shows it.
type entity struct {
	ID         string
	State      string
	Attributes map[string]any
}

// entities works out the sensors of a person. Those that say nothing about this
// person, such as steps left without a step goal, are left out.
func entities(part, name string, stepSensor bool, n *progress.Now) []entity {
	add := func(list []entity, i int, label, icon, state string, more map[string]any) []entity {
		attributes := map[string]any{"friendly_name": name + " " + label, "icon": icon}
		for k, v := range more {
			attributes[k] = v
		}
		return append(list, entity{fmt.Sprintf(sensorIDs[i], part), state, attributes})
	}
	onOff := func(on bool) string {
		if on {
			return "on"
		}
		return "off"
	}
	measured := func(unit string) map[string]any {
		return map[string]any{"unit_of_measurement": unit, "state_class": "measurement"}
	}

	var list []entity
	if target := n.Day.StepTarget; target > 0 && stepSensor {
		steps := stepsOf(n)
		list = add(list, 0, "steps left today", "mdi:shoe-print", strconv.FormatInt(max(0, target-steps), 10), measured("steps"))
		percent := int64(math.Floor(float64(steps) / float64(target) * 100))
		list = add(list, 1, "step target progress", "mdi:progress-check", strconv.FormatInt(percent, 10), measured("%"))
		list = add(list, 2, "step target met", "mdi:flag-checkered", onOff(n.Day.StepTargetMet()), nil)
	}
	list = add(list, 3, "active today", "mdi:run", onOff(n.Day.Active()), nil)
	list = add(list, 4, "active streak", "mdi:fire", strconv.Itoa(n.Streak.Current), measured("d"))
	if n.Goal != nil && n.Goal.Started && stepSensor {
		list = add(list, 5, "step goal", "mdi:bullseye-arrow", n.Goal.Status, map[string]any{
			"device_class": "enum", "options": []string{"ahead", "on_track", "behind"}, "days_ahead": n.Goal.DaysAhead,
		})
	}
	return list
}

func stepsOf(n *progress.Now) int64 {
	if n.Day.Steps == nil {
		return 0
	}
	return *n.Day.Steps
}

type publisher struct {
	person          int64
	name, part      string
	stepSensor      bool
	wanted, present bool
}

// sendSensors updates every sensor that is wanted and removes the others. With
// stopping it marks the present ones as unavailable instead.
func (s *Service) sendSensors(ctx context.Context, stopping bool) error {
	rows, err := s.db.QueryContext(ctx, `SELECT p.id, p.name, p.step_sensor <> '', b.name_part, b.wanted, b.present
		FROM published_sensors b JOIN people p ON p.id = b.person_id WHERE b.wanted OR b.present ORDER BY p.id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var list []publisher
	for rows.Next() {
		var p publisher
		if err := rows.Scan(&p.person, &p.name, &p.stepSensor, &p.part, &p.wanted, &p.present); err != nil {
			return err
		}
		list = append(list, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	for _, p := range list {
		if stopping && !p.present {
			continue
		}
		if err := s.sendSensorsOf(ctx, p, stopping); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) sendSensorsOf(ctx context.Context, p publisher, stopping bool) error {
	send := map[string]entity{}
	if p.wanted {
		n, err := progress.Today(ctx, s.db, p.person, s.now())
		if err != nil {
			return err
		}
		for _, e := range entities(p.part, p.name, p.stepSensor, n) {
			send[e.ID] = e
		}
		// Noted first: if the app stops halfway, they are still removed later.
		if !p.present {
			if _, err := s.db.ExecContext(ctx, `UPDATE published_sensors SET present = 1 WHERE person_id = ?`, p.person); err != nil {
				return err
			}
		}
	}
	for _, pattern := range sensorIDs {
		id := fmt.Sprintf(pattern, p.part)
		if e, ok := send[id]; ok {
			if stopping {
				e.State = unavailable
			}
			if err := s.ha.SetState(ctx, id, e.State, e.Attributes); err != nil {
				return err
			}
			delete(s.gone, id)
		} else if !s.gone[id] {
			if err := s.ha.RemoveState(ctx, id); err != nil {
				return err
			}
			s.gone[id] = true
		}
	}
	if p.wanted {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `UPDATE published_sensors SET present = 0 WHERE person_id = ?`, p.person)
	return err
}

// wantSensors switches the sensors of a person on or off in the database.
func (s *Service) wantSensors(ctx context.Context, person int64, on bool) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var part string
	err = tx.QueryRowContext(ctx, `SELECT name_part FROM published_sensors WHERE person_id = ?`, person).Scan(&part)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if !on {
			return nil
		}
		var name string
		if err := tx.QueryRowContext(ctx, `SELECT name FROM people WHERE id = ?`, person).Scan(&name); err != nil {
			return err
		}
		if part, err = freePart(ctx, tx, namePart(name, person)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO published_sensors VALUES (?, ?, 1, 0)`, person, part)
	case err == nil:
		_, err = tx.ExecContext(ctx, `UPDATE published_sensors SET wanted = ? WHERE person_id = ?`, on, person)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func freePart(ctx context.Context, tx *sql.Tx, part string) (string, error) {
	try := part
	for i := 2; ; i++ {
		var taken bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM published_sensors WHERE name_part = ?)`, try).Scan(&taken); err != nil {
			return "", err
		}
		if !taken {
			return try, nil
		}
		try = fmt.Sprintf("%s_%d", part, i)
	}
}

var plainLetters = strings.NewReplacer(
	"ą", "a", "ć", "c", "ę", "e", "ł", "l", "ń", "n", "ó", "o", "ś", "s", "ź", "z", "ż", "z",
	"ä", "a", "ö", "o", "ü", "u", "ß", "ss", "å", "a", "æ", "ae", "ø", "o",
	"á", "a", "à", "a", "â", "a", "ã", "a", "ç", "c", "č", "c", "ď", "d", "é", "e", "è", "e", "ê", "e", "ë", "e", "ě", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ñ", "n", "ň", "n", "ò", "o", "ô", "o", "õ", "o", "ř", "r", "š", "s", "ť", "t",
	"ú", "u", "ù", "u", "û", "u", "ů", "u", "ý", "y", "ž", "z",
)

// namePart turns a name into the part of an entity id that stands for the person. A
// name in another script becomes a number, because half a name would be odd.
func namePart(name string, person int64) string {
	var b strings.Builder
	for _, r := range plainLetters.Replace(strings.ToLower(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r > 127:
			return fmt.Sprintf("person_%d", person)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "_"):
			b.WriteByte('_')
		}
	}
	if part := strings.Trim(b.String(), "_"); part != "" {
		return part
	}
	return fmt.Sprintf("person_%d", person)
}
