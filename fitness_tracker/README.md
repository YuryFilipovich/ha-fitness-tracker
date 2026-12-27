# Fitness Tracker

Steps, distance, sleep, exercises and runs for everyone in your home, with goals, streaks, badges, challenges and a year-end Wrapped. All records stay on your own Home Assistant.

## Start

1. Start the app, turn on **Show in sidebar** and open **Fitness**.
2. Add yourself. Your Home Assistant login is linked to your profile, so the app opens on you.
3. Set a step goal for the year and choose your sensors, if you like. Each field lists the sensors of your Home Assistant and shows the current value.

## Sensors

All sensors are optional. They usually come from the Home Assistant app on your phone. Steps and distance can also be typed in for past days.

- **Steps** and **distance** must count from midnight. A sensor that counts from the last restart of the phone gives wrong totals. Distance can be in km, m, mi, ft or yd and is shown in the unit you choose.
- **Sleep** is the length of the last night, in h, min or s. Without a watch or band, leave it empty: the app then leaves sleep out everywhere.

### On an iPhone

On an iPhone, Apple Health sensors are off until you turn them on in the Home Assistant app, under **Settings > Companion app > Sensors > Apple Health Sensors**. Turn on these three and choose them for yourself in Fitness Tracker:

| For | Name in the Home Assistant app | Sensor in Home Assistant |
| --- | --- | --- |
| Steps | Health Steps | `sensor.<your_phone>_health_steps` |
| Distance | Walking + Running Distance | `sensor.<your_phone>_walking_running_distance` |
| Sleep | Sleep Duration | `sensor.<your_phone>_sleep_duration` |

`<your_phone>` stands for the name of your phone in Home Assistant. Some installations leave that part out, and a sensor you renamed keeps your name. Start typing `health_steps` in the field to find yours. The sensor called only **Steps** counts what the iPhone itself measured, without a watch. The [Home Assistant documentation](https://companion.home-assistant.io/docs/core/sensors) describes all of them.

### Weight and body fat

Turn on **Weight, body fat and waist** in Settings, under **Features**. Then choose a weight sensor, a body fat sensor or both, or none and type the values in. Weight can be in kg, g, lb or st, body fat in %.

| For | On Android, from Health Connect | On an iPhone, from Apple Health |
| --- | --- | --- |
| Weight | `sensor.<your_phone>_weight` | `sensor.<your_phone>_weight` |
| Body fat | `sensor.<your_phone>_body_fat` | `sensor.<your_phone>_body_fat_percentage` |

- The app reads them every five minutes. A day keeps its latest reading, and a value you typed is never replaced.
- **Android** tells when you stepped on the scale, so each value goes to the right day, also when the phone sends it later. The newest one from the last 30 days is there at once.
- **An iPhone** does not tell that. Its first value can be up to a year old, so Progress shows it and asks for the day. Each new value after that is saved for the day it arrives. Exactly the same weight twice in a row is not noticed; type it in if you want it.
- The measurements in this app are private, the sensors are not: others may be able to see them in Home Assistant.

## Screens

- **Today** shows your steps, last night's sleep, your exercises and your runs. Log an exercise as sets or as one total, and use the timer for holds such as a plank. **Yesterday** and **Other day** change earlier days. With weekly goals, each one has a ring that fills from Monday to Sunday; choose it to log that exercise.
- **Progress** shows your goal, streaks, graphs, records and badges. A day is active when you reach the daily step target, or log an exercise or a run. **Weight, body fat and waist** are here too once you turn them on: the dots are your entries, the line is the average of seven days.
- **Island**, a page of Progress, is a drawing that grows with what you do, see below.
- **Running**, a page of Progress, shows your pace, your records and a countdown to your race. Runs are typed in, because Home Assistant does not receive workouts from the phone.
- **Together** shows everyone who takes part side by side, and lets them start challenges. It appears once you turn on the comparison in Settings.
- **Journey** moves you along a real route by the distance you walk or cycle. It appears once you turn on virtual journeys in Settings, see below.
- **Wrapped**, a page of Progress, shows your year as cards that you can save as images. Today tells you when a new one is ready. It appears on 15 December 2027 and opens on 15 December of each later year.
- **Days**, a page of Progress, lists past days, to correct steps, distance and sleep.

## Rest, sick and holiday days

Choose **Rest, sick or holiday?** under your streak, on Today or Progress, or in an opened day under Days. Mark one day or a period, also afterwards or up to a year ahead.

- A marked day pauses all your streaks: it does not end them and does not add to them. If you reach the step target or log an exercise anyway, the day counts as usual, so marking a day never makes a streak shorter.
- Badges, the streak sensor, the weekly summary and Wrapped follow the same rule. Reminders about steps and streaks are not sent on a marked day.
- Goals, challenges and the number of active days do not change.
- The household can see that a day was off. The reason is only for the Home Assistant login that is linked to you. Without a linked login, everyone who opens the app can see it.

## Use your day in Home Assistant

Turn on **Sensors in Home Assistant** in Settings, under **Reminders**. The app then adds these sensors and updates them every minute. `anna` stands for the name you had when you first turned them on.

| Sensor | Value |
| --- | --- |
| `sensor.fitness_tracker_anna_steps_left` | Steps left to today's target |
| `sensor.fitness_tracker_anna_step_target_progress` | Per cent of today's target, for a gauge |
| `binary_sensor.fitness_tracker_anna_step_target_met` | On once today's target is reached |
| `binary_sensor.fitness_tracker_anna_active_today` | On once today counts for your streak |
| `sensor.fitness_tracker_anna_streak` | Active days in a row, paused by days off |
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

Choose your phone in Settings, under **Reminders**. It appears there once you are signed in to the Home Assistant app on it and allowed notifications. Then choose what you want and when:

- **Steps left:** how many steps are missing to today's target. Not sent when the target is reached, or when no steps have arrived today.
- **Streak at risk:** when a streak of two days or more would end today.
- **Weekly summary:** when your week is ready on Sunday.

A reminder disappears from the phone once it is done. If Home Assistant or the app is off at the chosen time, it is sent up to an hour later and otherwise left out.

Reminders use the notifications of the Home Assistant app. Their text, such as the steps that are left, can pass through [Google's notification service](https://companion.home-assistant.io/docs/notifications/notification-details), also on an iPhone.

## Your island

The island is a page of Progress, with a small view on Today. It starts on 1 January 2027, and every year after that brings a new one. Earlier islands stay: choose the year at the top. Everything on it is worked out from your records, so correcting a past day corrects the island too.

- **Each day** adds a piece of coast and one plant. The plants of a week stand together. A day counts for whatever you did most: 8,000 steps, a run of 4 km and 100 repetitions weigh the same, and so do two seconds of a hold and one repetition, or 20 kg lifted once. Steps of a run are not counted as walking again.
- **Land, beaches and mountains:** more activity makes more land. Runs widen the beaches and build a coastal road, which closes around the island at 300 km. Exercises raise the mountains.
- **Buildings:** every exercise has one, in five sizes. For repetitions the sizes come at 1, 250, 1,000, 3,000 and 8,000. Tap a building and choose **Change the building** for another look.
- **Lighthouse:** each seven active days of a streak add a floor. Only days from 1 January count for it, and days off pause it. A streak of a week or more leaves its lighthouse behind.
- **Rare finds:** the page shows what there is to discover and how. Records are compared with everything you have saved, also from before the first island. A find collects stars and grows with them: common with 1, rare with 3, epic with 6 and legendary with 10. Earning it again gives a star, though for finds that come often, such as the sea turtle, later stars take several times. Tap a find to see what the next star takes.
- **Treasure hunt:** every full week from Monday to Sunday has one, on a map of your island. It asks for steps, one big day, active days, days with exercise, days with one type of exercise, or running, whichever fits you, and for about as much as your usual week in the four weeks before. When it is done, open the chest: it holds a star for one of your finds, or a find you do not have yet. A hunt for running counts only the runs you log, and a hunt for a type of exercise names the exercises that count. Treasures wait until you open them, and what you took out stays also when you correct a day later. Only the golden statue gets no stars from treasures, because it stands for your step goal.
- **Names:** each finished month gives the island a name that fits that month.
- **Household:** with **Compare with the household** you see the islands of the others who take part under yours. As everywhere in the app, anyone who opens a person can see their pages. An island never shows weight, body fat, waist or the reason for a day off.

## Virtual journeys

Turn on **Virtual journeys** in Settings, open **Journey** and choose one of eleven routes, from 116 km (Kraków to Zakopane) to about 23,000 km around the world, or make your own.

- **How the distance is counted:** each day counts with its distance from your distance sensor. On a day without one, your steps count, multiplied by the length of your step. The app works that length out from your own days that have both, or you can type it in Settings. A length it works out later never changes older days. Runs are already part of both, so they are not added again; a typed run counts only when it is longer than the whole day, for example because the phone stayed at home.
- **How long a route is:** it follows real roads and paths of OpenStreetMap, and all their short pieces are added up. It is one good way on foot, also for a journey by bike on a prepared route, and not an official trail, so the length can differ from what a guidebook says.
- **Corrections count too:** when you correct a past day, the marker moves.
- **By bike:** choose **Cycling** when you start a journey. It counts the rides you log on Today, indoors and outdoors, and never your steps. A journey on foot never counts rides. Every exercise that is measured by distance and has **Counts for journeys by bike** turned on is a ride. **Add Indoor cycling** and **Add Outdoor cycling** make them for you. A ride logged only by time has no distance, so it does not count.
- **Alone, together or as a race:** you can be on one journey of each kind at the same time on foot, and on one of each by bike. The same steps move all that are on foot, and the same rides all that are by bike. Together, everyone’s distance is added up and there is one marker. In a race, each person walks the whole way and has their own marker. For both, everyone turns on **Compare with the household** and accepts the invitation. The others see how far you walked for it until you leave. Together counts from the day you join. A race counts from the same first day for everyone, also for someone who answers later.
- **The expected arrival** follows from the usual pace: the average of the last four weeks, for a journey together of everyone who takes part. Today counts as a usual day until you have walked more than that.
- **At the end** a summary shows how many days it took, the distance and percentage of each person, and facts such as the best day. It stays under **Earlier journeys**.
- **The passport** is the second page of Journey. Every place you reach gets a stamp with its name, the day and the distance, and a postcard. Tap a stamp to see its postcard, turn it over to read about the place, or save it as a picture. The pictures show the kind of place, such as a harbour or a castle, not the place itself. A journey together shows everyone’s names, but not who walked how much. In a race, each person has their own stamps. Stamps follow from the days, so correcting a day can move them, and deleting a journey removes them. Someone who leaves a journey keeps the stamps from before.
- **Around the world:** from Lisbon to Lisbon on foot through Europe, Asia and North America. The Bosphorus, the Caspian Sea, the Pacific and the Atlantic are crossed by ship. A crossing adds no distance: when you reach the port, you continue on the other side. At 8 km a day the whole way takes about eight years, so it is a good one to walk together.

### Your own routes

Press **Make your own route** when you choose the route of a new journey.

- **Two places:** type where to start and where to end, and the app finds a way on foot, or by bike for a journey by bike. For this it asks two public servers of the OpenStreetMap community, `nominatim.openstreetmap.org` for places and `routing.openstreetmap.de` for the way. They get what you type, the two places you choose and the internet address of your home, but no names and none of your records. This happens only when you press those buttons. Ferries on the way add no distance.
- **GPX file:** a file with a track or a route, up to 15 MB. Nothing leaves your home. Gaps of more than a kilometre in the file add no distance.
- **Milestones** fill your passport: each one becomes a stamp and a postcard. They are optional, but without them a route has only three of each: start, halfway and finish. The app writes a question with your start, end, length and way for you to paste into an AI assistant of your choice, and reads the answer you paste back. It leaves out places that are not on the way. It cannot check whether the texts are true. The answer also names a picture for each postcard, which you can change in the list. You can add or replace milestones later, also during a journey.
- **Who sees it:** only you, until you invite someone to a journey on it. The finished route is saved in the app.

To switch the search off, or to use your own Nominatim and OSRM servers, open the app’s **Configuration** in Home Assistant. Ways by bike then come from the same OSRM server, whatever it was set up for. The public servers are run by volunteers and allow one request a second, which the app keeps to.

The routes are for fun and not checked for walking them in real life.

## Settings for each person

The gear at the top opens Settings. **Features** holds what you can switch on and off, **Exercises** your list and weekly goals, **Reminders** what is sent to your phone and to Home Assistant, **People** the profiles, and **App** units, records and your own look.

- **Running** can be switched off. Saved runs are kept and still count for streaks.
- **Rest, sick and holiday days** can be switched off. Marked days are kept and still pause your streaks.
- **Weekly goals** are off until you turn them on. Then enter a goal for the exercises you choose: minutes for time, and kilograms or pounds lifted (repetitions times weight) for weights.
- **Weight, body fat and waist** are off until you turn them on. Only the Home Assistant login that is linked to you can do that and see them, so they do not work for a profile without a login. Weight and body fat can come from [sensors](#weight-and-body-fat).
- **Compare with the household** is off until each person turns it on. A profile linked to a login can only be joined from that login.
- **Weekly summary** is off until you turn it on. It waits on Today from Sunday at the time you choose. **Weekly summary** on Progress opens it again, with all earlier weeks.
- **Exercises:** choose which ones you see, and in which order. Your own can be measured by count, time, distance, or weight with repetitions. Each one has a type, which is strength, core, cardio, or stretching and balance. The app suggests it from the name, and the [treasure hunts](#your-island) go by it. **+ Your own exercise** on Today adds one too.
- **Units:** choose kilometres or miles for distances, and kilograms or pounds for weights. With pounds, the waist is in inches. The choice follows your login to every profile you look at, and changes nothing for others. Records stay saved in metric units, so switching never changes them, and downloads always use km and kg. Exercises measured in metres, such as swimming, stay in metres.
- **Look:** change the app for yourself with your own CSS. New CSS is tried for 30 seconds and goes back by itself if it is not kept. It cannot load anything from other servers. [Names and colours to use](https://github.com/YuryFilipovich/ha-fitness-tracker/blob/main/docs/custom-css.md).
- **Your records:** download everything saved for you as CSV files, or import past days, see below.

If someone's CSS makes the app unusable, turn off **Allow own CSS** on this app's **Configuration** tab in Home Assistant and restart the app.

## Import past days

Settings, **App**, **Import past days** reads steps, distance and sleep from the export of Apple Health, Samsung Health, Garmin, Fitbit or Google Fit, or from a CSV file. The window explains how to get each file.

- The file stays on the device you choose it on. Only the totals of each day go to Home Assistant.
- Only empty days are filled, unless you allow more. Values corrected by hand have a question of their own.
- An import can be undone at any later time. Corrections and sensor values that came after it stay.
- Apple Health often holds a walk twice, from the iPhone and from the watch. The app counts it once, so totals can differ a little from Health.
- A backup of Health Connect cannot be read.

## Your data

- Everyone with a login to the same Home Assistant who can open the app sees and can edit every profile: names, sensors, step goals and past days. Weight, body fat and waist are the exception: only the login they belong to sees them, also in the download. The same goes for the reason of a day off. Anyone who uses that same login, or can open a Home Assistant backup, can read them too.
- All data stays in the app's own storage and is part of Home Assistant backups. The app stops for a moment during a backup so that the file is copied cleanly.
- Two optional features send something out of your home: reminders, and the search for your own routes. Both are described above. Apart from what a reminder says, your records stay at home.
- Uninstalling the app deletes its data.

The journey maps use data © [OpenStreetMap contributors](https://www.openstreetmap.org/copyright), available under the Open Database License, and [Natural Earth](https://www.naturalearthdata.com). [Details](https://github.com/YuryFilipovich/ha-fitness-tracker/blob/main/backend/internal/journey/routes/LICENSE.md).

The screens use the Onest typeface, licensed under the [SIL Open Font License 1.1](https://openfontlicense.org).
