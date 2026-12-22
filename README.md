# Fitness Tracker

A self-hosted Home Assistant app for steps, sleep, exercises and runs, with goals, streaks, household challenges and a year-end Wrapped. One small container holds a Go server, a SQLite file and Svelte screens. It opens inside Home Assistant through Ingress, so there is no second login.

## Install

You need Home Assistant Operating System on a 64-bit PC or a 64-bit ARM device such as a Raspberry Pi 4 or 5.

1. Open **Settings > Apps > Install app**. In the top-right menu choose **Repositories** and add `https://github.com/YuryFilipovich/ha-fitness-tracker`.
2. Install **Fitness Tracker** and start it.
3. Turn on **Show in sidebar**, open **Fitness**, add yourself and choose your own sensors.

New versions show an **Update** button in Home Assistant. [The app's page](fitness_tracker/README.md) explains which sensors work.

## Develop

Needs Go 1.27 and Node 22.

```sh
cd frontend && npm ci && npm run build     # screens, embedded into the Go program
cd ../backend && go test ./...             # server tests
cd ../frontend && npm run check && npm test
npx playwright install chromium && npm run test:e2e   # phone-sized tests with a stand-in for Home Assistant
docker build -f fitness_tracker/Dockerfile -t fitness-tracker .   # from the repository root
```

To try a change on a real Home Assistant, run `scripts/local-app.sh` and copy `build/fitness_tracker` into the `local_apps` share. Home Assistant treats it as a separate app with its own data.

To look at the screens with invented data, build them and run `go run ./cmd/demo -date 2027-09-02` in `backend`. It uses its own temporary database and is not part of the released app.

- Database changes go into a new numbered file in `backend/internal/store/migrations/`. Never edit a file that has been released.
- Links in the frontend are always relative (`api/people`), because the address under Ingress changes.
- People's own CSS relies on the variables in `frontend/src/app.css` and on the `data-part` names. Do not rename them; describe new ones in [docs/custom-css.md](docs/custom-css.md).
- The server accepts requests only from `172.30.32.2`, the Home Assistant Supervisor, and takes the login from its `X-Remote-User-*` headers.

Pull requests are welcome. Please open an issue first for anything larger than a fix.

## Release

Set `version` in `fitness_tracker/config.yaml`, describe the change in `CHANGELOG.md` and push both to `main`. GitHub Actions runs the tests and publishes the container. A version that is already published is never replaced. For the few minutes until it is published, Home Assistant may offer an update it cannot download yet; trying again later works.

## Privacy

This repository holds only code. Sensor names are entered in the app and stored in its database. Do not commit real sensor names, addresses or health data; tests use `sensor.example_*`.

## Licence

[MIT](LICENSE)
