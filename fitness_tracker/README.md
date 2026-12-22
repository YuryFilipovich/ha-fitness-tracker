# Fitness Tracker

Steps, distance, sleep, exercises and runs for everyone in your home, with goals, streaks, badges, challenges and a year-end Wrapped. All records stay on your own Home Assistant.

## Start

1. Start the app, turn on **Show in sidebar** and open **Fitness**.
2. Add yourself. Your Home Assistant login is linked to your profile, so the app opens on you.
3. Set a step goal for the year and choose your sensors, if you like. Each field lists the sensors of your Home Assistant and shows the current value.

## Sensors

All sensors are optional. They usually come from the Home Assistant app on your phone. Steps and distance can also be typed in for past days.

- **Steps** and **distance** must count from midnight. A sensor that counts from the last restart of the phone gives wrong totals. Distance can be in km, m, mi, ft or yd and is shown in km.
- **Sleep** is the length of the last night, in h, min or s. Without a watch or band, leave it empty: the app then leaves sleep out everywhere.

## Screens

- **Today** shows your steps, last night's sleep, your exercises and your runs. Log an exercise as sets or as one total, and use the timer for holds such as a plank. **Yesterday** and **Other day** change earlier days.
- **Progress** shows your goal, streaks, graphs, records and badges. A day is active when you reach the daily step target, or log an exercise or a run.
- **Running** shows your pace, your records and a countdown to your race. Runs are typed in, because Home Assistant does not receive workouts from the phone.
- **Together** shows everyone who takes part side by side, and lets them start challenges. It appears once you turn on the comparison in Settings.
- **Wrapped** shows your year as cards that you can save as images. It appears on 15 December 2027 and opens on 15 December of each later year.
- **Days** lists past days, to correct steps, distance and sleep.

## Use your day in Home Assistant

Turn on **Sensors in Home Assistant** in Settings. The app then adds these sensors and updates them every minute. `anna` stands for the name you had when you first turned them on.

| Sensor | Value |
| --- | --- |
| `sensor.fitness_tracker_anna_steps_left` | Steps left to today's target |
| `sensor.fitness_tracker_anna_step_target_progress` | Per cent of today's target, for a gauge |
| `binary_sensor.fitness_tracker_anna_step_target_met` | On once today's target is reached |
| `binary_sensor.fitness_tracker_anna_active_today` | On once today counts for your streak |
| `sensor.fitness_tracker_anna_streak` | Active days in a row |
| `sensor.fitness_tracker_anna_goal_status` | `ahead`, `on_track` or `behind` for the year, from 1 January |

The first three and the last need a step goal and a steps sensor. This automation turns a lamp green at the target:

```yaml
triggers:
  - trigger: state
    entity_id: binary_sensor.fitness_tracker_anna_step_target_met
    from: "off"
    to: "on"
actions:
  - action: light.turn_on
    target:
      entity_id: light.example_lamp
    data:
      color_name: green
```

Keep `from: "off"`. After a restart of Home Assistant the sensors are missing for up to a minute, and without it the automation would run again when they return. They have no settings page of their own in Home Assistant, so they cannot be renamed or put in an area there. Everyone who uses this Home Assistant can see them. Switching them off removes them.

## Reminders

Choose your phone under **Reminders on your phone** in Settings. It appears there once you are signed in to the Home Assistant app on it and allowed notifications. Then choose what you want and when:

- **Steps left:** how many steps are missing to today's target. Not sent when the target is reached, or when no steps have arrived today.
- **Streak at risk:** when a streak of two days or more would end today.
- **Weekly summary:** when your week is ready on Sunday.

A reminder disappears from the phone once it is done. If Home Assistant or the app is off at the chosen time, it is sent up to an hour later and otherwise left out.

## Settings for each person

- **Running** can be switched off. Saved runs are kept and still count for streaks.
- **Compare with the household** is off until each person turns it on. A profile linked to a login can only be joined from that login.
- **Weekly summary** is off until you turn it on. It waits on Today from Sunday at the time you choose. **Weekly summary** on Progress opens it again, with all earlier weeks.
- **Exercises:** choose which ones you see, and in which order. Your own can be measured by count, time, distance, or weight with repetitions. **+ Your own exercise** on Today adds one too.
- **Look:** change the app for yourself with your own CSS. New CSS is tried for 30 seconds and goes back by itself if it is not kept. It cannot load anything from other servers. [Names and colours to use](https://github.com/YuryFilipovich/ha-fitness-tracker/blob/main/docs/custom-css.md).
- **Your records:** download everything saved for you as CSV files.

If someone's CSS makes the app unusable, turn off **Allow own CSS** on this app's **Configuration** tab in Home Assistant and restart the app.

## Your data

- Everyone who can open the app sees and can edit every profile.
- All data stays in the app's own storage and is part of Home Assistant backups. The app stops for a moment during a backup so that the file is copied cleanly.
- Uninstalling the app deletes its data.

The screens use the Onest typeface, licensed under the [SIL Open Font License 1.1](https://openfontlicense.org).
