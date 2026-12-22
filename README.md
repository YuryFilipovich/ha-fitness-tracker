# Fitness Tracker

A self-hosted Home Assistant app for steps, exercises and runs. One small container holds a Go server, a SQLite file and Svelte screens. It opens inside Home Assistant through Ingress, so there is no second login.

## Install

The code is private. The packaged app is public, and Home Assistant finds it through a small public repository that holds only the store listing: [home-assistant-apps](https://github.com/YuryFilipovich/home-assistant-apps).

**From the app store.** Add the listing's link in Home Assistant, as its README explains. New versions then show an Update button.

**From a local folder, for testing.** Run `scripts/local-app.sh`, then copy `build/fitness_tracker` into Home Assistant's `local_apps` share. Choose **Check for updates** in the app store menu and install it from **Local apps**.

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
2. Push both to `main`. GitHub Actions runs the tests and publishes the container. A version that is already published is never replaced.
3. When that has finished, run `scripts/update-listing.sh <checkout of home-assistant-apps>`, then commit and push there. Doing this last means that Home Assistant never offers a version it cannot download.

## Privacy

The container and the listing are public, so nothing private may end up in them. This repository holds only code. Sensor names are entered in the app and stored in its database. Do not commit real sensor names, addresses or health data; tests use `sensor.example_*`.
