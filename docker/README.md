# Home Assistant in Docker

Home Assistant Container has no app store, so this takes a few more steps than on Home Assistant Operating System. The app itself is the same. Support for Docker is **experimental**: please [open an issue](https://github.com/YuryFilipovich/ha-fitness-tracker/issues) if something does not work.

You run Fitness Tracker as a second container. [hass_ingress](https://github.com/lovelylain/hass_ingress), a separate project, shows it in the sidebar and tells it who is logged in.

You need a 64-bit PC or ARM device, hass_ingress 1.3.0 or newer, and Home Assistant 2026.11 or newer or [HACS](https://hacs.xyz).

## Install

1. **Create a token.** Log in to Home Assistant as an administrator, open your profile, then **Security > Long-lived access tokens > Create token**. The app needs an administrator's token to read when a sensor last changed and to add its own sensors.

2. **Start the app.** Put [compose.yaml](compose.yaml) in a new folder. In the same folder, create the file `.env`:

   ```sh
   (umask 077; echo "FITNESS_SECRET=$(openssl rand -hex 32)" > .env)
   echo "FITNESS_HA_TOKEN=paste-your-token-here" >> .env
   ```

   Then start it and look at the log. It should say that Home Assistant answers, with your time zone.

   ```sh
   docker compose up -d
   docker compose logs
   ```

   If Docker says "permission denied", put `sudo` before every `docker`.

3. **Add the page.** In Home Assistant, open **Settings > Marketplace** (HACS before Home Assistant 2026.11), search for **Ingress** by lovelylain and install it. Then add this to `configuration.yaml`, with the secret from `.env`, and restart Home Assistant:

   ```yaml
   ingress:
     fitness:
       work_mode: ingress
       title: Fitness
       icon: mdi:run
       url: http://127.0.0.1:8099
       headers:
         X-Remote-User-Id: $user_id
         X-Remote-User-Name: $username
         X-Remote-User-Display-Name: $user_name
         X-Fitness-Secret: "the-secret-from-the-env-file"
   ```

   Keep the name `fitness`: a tap on a reminder opens that page. If you change it, change `FITNESS_PAGE` in `compose.yaml` too.

4. Open **Fitness** in the sidebar, add yourself and choose your sensors. The [guide](../fitness_tracker/README.md) describes the rest.

### If Home Assistant does not use the host network

The steps above fit `network_mode: host`, which Home Assistant recommends. If your Home Assistant uses a Docker network and publishes port 8123 instead, put both containers into the same network. In `compose.yaml`, remove `network_mode` and `FITNESS_LISTEN`. Then use the names of the containers as addresses, here `homeassistant` and `fitness-tracker`:

- in `compose.yaml`: `FITNESS_HA_URL: http://homeassistant:8123/api/`
- in `configuration.yaml`: `url: http://fitness-tracker:8099`

Do not publish port 8099.

## Keep it safe

- **The token can control your whole Home Assistant.** Let nobody read `.env`, and never post it. If it leaks, delete the token in your profile.
- **The secret protects your records.** Whoever knows it and reaches the port can use the app as any person. The app refuses to start with fewer than 32 characters.
- Keep port 8099 closed to your network and the internet: hass_ingress makes the app available wherever your Home Assistant is.
- Do not use the `static_token` option of hass_ingress for this page. It lets people in without a login.

## Update

Read the [changelog](../fitness_tracker/CHANGELOG.md), make a backup, then run:

```sh
docker compose pull && docker compose up -d
```

## Back up

Your records are in the folder `fitness-data`. Backups made by Home Assistant do **not** contain it. Stop the app while you copy it, so that the copy is complete:

```sh
docker compose stop
sudo cp -a fitness-data "fitness-data-$(date +%F)"
docker compose start
```

To restore, stop the app, put the copy back in place of `fitness-data` and start it again.

## If something does not work

- **"Open this app from Home Assistant."** The secret in `configuration.yaml` is not the one in `.env`, or you opened port 8099 directly.
- **No steps yet:** what the phone sends in the first 10 minutes after a restart of Home Assistant is not saved, because it may be from another day. Open the Home Assistant app on your phone after that.
- **The database cannot be opened:** let Docker create the folder `fitness-data`. A folder that you made yourself has the wrong owner.
- **502 Bad Gateway:** Home Assistant cannot reach the app. The app opens only after it has reached Home Assistant, so look at the log first (`docker compose logs`). If it says that it is listening, check `url`.
- **"waiting for Home Assistant" stays in the log:** "401 Unauthorized" means that the token is wrong. Anything else means that `FITNESS_HA_URL` is wrong or Home Assistant is not running. After a change in `.env`, run `docker compose up -d`.
- **Sensors or steps are missing although the app opens:** the token may not be an administrator's.
- **Your login is not recognised:** check the three `X-Remote-User` lines and the version of hass_ingress.

## Settings

The options that Home Assistant Operating System shows for the app are read from `fitness-data/options.json`. The file is optional. For example, `{"route_search": false}` turns the search for own routes off, and `{"custom_css": false}` turns everyone's own CSS off. Restart the app after a change.
