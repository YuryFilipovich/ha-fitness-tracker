# Fitness Tracker for Home Assistant

Steps, sleep, exercises and runs for everyone in your home, on your own Home Assistant. Set a step goal for the year, keep a streak, challenge each other, walk a real route on a map, and see your year as a story in December.

There is no account to create and no cloud: the app runs next to Home Assistant, opens in its sidebar with the login you already have, and keeps all records in its own storage on your device.

![Today on a PC: a ring with the steps so far, last night's sleep and the exercises of the day](docs/images/pc-today.png)

<p align="center">
  <img src="docs/images/phone-today.png" width="31%" alt="Today on a phone, with steps, exercises and the current streak">
  <img src="docs/images/phone-running.png" width="31%" alt="Running on a phone, with the days left until a race and an estimated finish time">
  <img src="docs/images/phone-wrapped.png" width="31%" alt="The first Wrapped card, with one line for every day of the year">
</p>

The people and numbers in the pictures are invented.

## What it does

- **Steps, distance and sleep** come from sensors that Home Assistant already has, such as those of its phone app. Past days can be corrected or typed in by hand.
- **Exercises** are logged as sets or as one total, with a timer for holds such as a plank. Eight are included. Add your own, measured by count, time, distance, or weight with repetitions.
- **Weekly goals** give an exercise a target for the week, such as 200 push-ups or 30 km or 20 miles of cycling, with a ring that fills on Today.
- **Running** shows your distance per week and month, pace and records, and counts down to your race with an estimated finish time. Runs are typed in.
- **Progress** compares your steps with an even pace to your goal, and adds graphs, a calendar of active days, streaks, records and badges.
- **Rest, sick and holiday days** pause your streaks instead of ending them. Mark one day or a whole week, afterwards or up to a year ahead. The household sees that a day was off, but not why.
- **Weight, body fat and waist** get a trend line, visible only to the Home Assistant login they belong to. Type them in, or let weight and body fat come from sensors, such as those of the phone app with Health Connect or Apple Health.
- **Together** puts the household side by side. Challenge each other, or work towards one shared target. A fair measure compares everyone with their own usual steps, so different goals do not matter.
- **Virtual journeys** turn the distance you walk or cycle, outdoors or on an indoor bike, into progress along a real route on a map, such as Warsaw to Lisbon, the Camino de Santiago or Route 66, alone or added up as a household. Race the others in your household, walk around the world, or make your own route between any two places or from a GPX file. Milestones wait on the way. The maps are part of the app.
- **The journey passport** collects a stamp and an illustrated postcard for each place you reach, on prepared routes and on your own. Turn a postcard over to read about the place, or save it as a picture. A journey together shows your names and the way, not who walked more.
- **Your island** grows out of the sea from 1 January, drawn from what you do. Walking plants forests, runs make beaches and a coastal road, exercises raise mountains and buildings of their own, and each week of a streak adds a floor to a lighthouse. Rare finds such as a whale or a volcano mark records and other special days, and grow from common to legendary. A treasure hunt every week, matched to how you move and exercise, has more of them. No two islands are alike, the household can visit each other's, and a new one starts every year. The first year is 2027.
- **Import** brings in past steps, distance and sleep from Apple Health, Samsung Health, Garmin, Fitbit, Google Fit or a CSV file. It shows what would change first, and can be undone.
- **Weekly summary** shows your week at a glance every Sunday evening, compared with the week before.
- **Home Assistant** gets sensors for your day, such as steps left and your streak, for dashboards and automations. Reminders go to your own phone, and only when there is something left to do.
- **Wrapped** turns the year into cards that you can save as images. It opens every year on 15 December, for the first time in 2027.

It works on a phone and on a PC, in a dark and a light look that follows your device.

![A virtual journey: a marker on the map near Kraków, the distance walked together and the next milestone](docs/images/pc-journey.png)

![The journey passport: an illustrated postcard on the left page and the stamps of the places reached on the right](docs/images/pc-passport.png)

| Progress | Together |
| --- | --- |
| ![Progress: the step goal against an even pace, the streak and a calendar of active days](docs/images/pc-progress.png) | ![Together: an invitation, a shared target and a challenge between two people](docs/images/pc-together.png) |

![An island in March: a snowy mountain, forests, a fortress, a temple and other buildings, with a volcano and a whale in the sea](docs/images/pc-island.png)

### Make it yours

Each person decides what the app shows them, in **Settings**, behind the gear at the top:

- **Sensors and step goal:** all optional. Without a sleep sensor, sleep is left out everywhere.
- **Exercises:** choose which ones you see, and in which order.
- **Weekly goals:** off until you turn them on, and only for the exercises you choose.
- **Weight, body fat and waist:** off until you turn them on, with or without sensors. Needs a Home Assistant login linked to you.
- **Running:** can be switched off. Saved runs are kept.
- **Rest, sick and holiday days:** can be switched off. Marked days are kept.
- **Comparison and challenges:** off until you turn them on. Each challenge has to be accepted.
- **Virtual journeys:** off until you turn them on. A journey together counts your distance only from the day you join until you leave, and a race from its first day. The search for own routes asks two public OpenStreetMap servers, only when you press its buttons, and can be switched off in the app’s configuration.
- **Island:** on from the start, and can be switched off. It is worked out from your records, so nothing is lost.
- **Weekly summary, sensors and reminders:** off until you turn them on. Choose your own phone, the times and which reminders you want. Reminders use the notifications of the Home Assistant app, which can reach the phone through Google's servers.
- **Units:** kilometres or miles, and kilograms or pounds. Switching changes no record.
- **Look:** change it with [your own CSS](docs/custom-css.md), just for you.
- **Your records:** download everything as CSV files.

## Install

You need Home Assistant Operating System on a 64-bit PC or a 64-bit ARM device such as a Raspberry Pi 4 or 5. For Home Assistant in Docker, see [below](#home-assistant-in-docker).

1. Add this repository to Home Assistant:

   [![Add this app repository to your Home Assistant](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2FYuryFilipovich%2Fha-fitness-tracker)

   Or open **Settings > Apps > Install app**, choose **Repositories** in the top-right menu and add `https://github.com/YuryFilipovich/ha-fitness-tracker`.
2. Install **Fitness Tracker** and start it.
3. Turn on **Show in sidebar**, open **Fitness**, add yourself and choose your sensors.

New versions show an **Update** button in Home Assistant. See the [guide](fitness_tracker/README.md) for sensors that work and everyday use, and the [changelog](fitness_tracker/CHANGELOG.md) for what is new.

### Home Assistant in Docker

Home Assistant Container has no app store, but Fitness Tracker can run next to it as a second container. **This is experimental.** You get the same app in the sidebar, with the same logins. You need:

- Home Assistant 2026.11 or newer, or an older one with HACS
- [hass_ingress](https://github.com/lovelylain/hass_ingress), a free integration from the Marketplace that shows the app in the sidebar
- an access token of an administrator

**[Follow the Docker guide](docker/README.md)** for the steps and a ready `compose.yaml`. Updates and backups are up to you there: Home Assistant has no Update button for the app, and its backups do not contain your records.

### Sensors to choose on an iPhone

On an iPhone, Apple Health sensors are off until you turn them on in the Home Assistant app, under **Settings > Companion app > Sensors > Apple Health Sensors**. Turn on these three and choose them for yourself in Fitness Tracker:

| For | Name in the Home Assistant app | Sensor in Home Assistant |
| --- | --- | --- |
| Steps | Health Steps | `sensor.<your_phone>_health_steps` |
| Distance | Walking + Running Distance | `sensor.<your_phone>_walking_running_distance` |
| Sleep | Sleep Duration | `sensor.<your_phone>_sleep_duration` |

`<your_phone>` stands for the name of your phone in Home Assistant. Some installations leave that part out, and a sensor you renamed keeps your name. Start typing `health_steps` in the field to find yours. The sensor called only **Steps** counts what the iPhone itself measured, without a watch. The [Home Assistant documentation](https://companion.home-assistant.io/docs/core/sensors) describes all of them.

## Your data

- Records are part of Home Assistant backups. Uninstalling the app deletes them. With Docker you [back them up yourself](docker/README.md#back-up).
- Everyone with a login to the same Home Assistant who can open the app sees and can edit every profile: names, sensors, step goals and past days. A parent can look after the profiles of the children that way. It is made for people who trust each other. The exceptions are weight, body fat and waist, and why a day was off, which only the login they belong to can see. They are still part of the backups, so whoever can open a backup can read them.
- Two optional features send something out of your home: reminders, and the search for your own routes. Both are described above. Apart from what a reminder says, such as the steps left, your records stay at home.
- This repository holds only code. Never put real sensor names, addresses or health data in an issue, a commit or a test; tests use `sensor.example_*`.

## Develop

A Go server, a SQLite file and Svelte screens, in one small container. You need Go 1.27 and Node 22.

```sh
cd frontend && npm ci && npm run build     # screens, embedded into the Go program
cd ../backend && go test ./...             # server tests
cd ../frontend && npm run check && npm test
npx playwright install chromium && npm run test:e2e   # browser tests with a stand-in for Home Assistant
cd .. && docker build -f fitness_tracker/Dockerfile -t fitness-tracker .
```

To look at the screens with invented data, build them, run `go run ./cmd/demo -date 2027-09-02` in `backend` and open <http://127.0.0.1:8090>. The demo uses its own temporary database and is not part of the released app. The pictures above come from it.

To try a change on a real Home Assistant, run `scripts/local-app.sh` and copy `build/fitness_tracker` into the `local_apps` share. Home Assistant treats it as a separate app with its own data.

- Database changes go into a new numbered file in `backend/internal/store/migrations/`. Never edit a file that has been released.
- Links in the frontend are always relative (`api/people`), because the address under Ingress changes.
- People's own CSS relies on the variables in `frontend/src/app.css` and on the `data-part` names. Do not rename them; describe new ones in [docs/custom-css.md](docs/custom-css.md).
- The server accepts requests only from `172.30.32.2`, the Home Assistant Supervisor, and takes the login from its `X-Remote-User-*` headers. With `FITNESS_SECRET` set, for Home Assistant in Docker, it goes by that secret instead of the address.

Pull requests are welcome. Please open an issue first for anything larger than a fix.

### Release

Home Assistant offers an update as soon as `main` has a new version number, so publish the container first:

1. On the branch `dev`, set `version` in `fitness_tracker/config.yaml` and describe the change in `fitness_tracker/CHANGELOG.md`.
2. On GitHub, open **Actions > Release > Run workflow** and choose `dev`. It runs the tests and publishes the container for both processor types.
3. When it has succeeded, push the same commit to `main`.

A version that is already published is never replaced. A push to `main` runs the same workflow and publishes a version that is still missing.

## Licence

[MIT](LICENSE)
