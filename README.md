# Fitness Tracker

A self-hosted Home Assistant app for steps, exercises and runs. One small container holds a Go server, a SQLite file and Svelte screens. It opens inside Home Assistant through Ingress, so there is no second login.

## Install

**From a local folder.** This is the way while the repository is private. Run `scripts/local-app.sh`, then copy `build/fitness_tracker` into Home Assistant's `local_apps` share. Choose **Check for updates** in the app store menu and install it from **Local apps**.

**From this repository.** In Home Assistant, open **Settings > Apps > Install app**, open the top-right menu, choose **Repositories** and add this repository's link. Then install Fitness Tracker, start it and turn on **Show in sidebar**. Home Assistant can only download the app if both the repository and its container package are public.

The two installs count as different apps, and each has its own data. Moving from one to the other does not move the records.

## Develop

Needs Go 1.27 and Node 22.

```sh
cd frontend && npm ci && npm run build     # screens, embedded into the Go program
cd ../backend && go test ./...             # server tests
cd ../frontend && npm run check && npm test
npx playwright install chromium && npm run test:e2e   # phone-sized tests with a stand-in for Home Assistant
docker build -f fitness_tracker/Dockerfile -t fitness-tracker .   # from the repository root
```

To look at the screens with invented data, build them and run `go run ./cmd/demo -date 2027-09-02` in `backend`. It uses its own temporary database and is not part of the released app.

- Database changes go into a new numbered file in `backend/internal/store/migrations/`. Never edit a file that has been released.
- Links in the frontend are always relative (`api/people`), because the address under Ingress changes.
- The server accepts requests only from `172.30.32.2`, the Home Assistant Supervisor, and takes the login from its `X-Remote-User-*` headers.

## Release

1. Set `version` in `fitness_tracker/config.yaml` and describe the change in `CHANGELOG.md`.
2. Commit, then push a tag with the same number, such as `v0.1.0`.
3. GitHub Actions runs the tests and publishes the container.

## Privacy

This repository holds only code. Sensor names are entered in the app and stored in its database. Do not commit real sensor names, addresses or health data; tests use `sensor.example_*`.
