# Fitness Tracker

Saves steps, distance, sleep, exercises and runs on your own Home Assistant, with goals, streaks, badges, graphs and a year-end Wrapped.

1. Start the app, turn on **Show in sidebar** and open **Fitness**.
2. Add yourself. Your Home Assistant login is linked to your profile, so the app opens on you.
3. Choose your sensors. Each field lists the sensors of your Home Assistant and shows the current value.

All sensors are optional. Steps and distance can also be typed in for past days. Without a watch or band, leave the sleep sensor empty: the app then leaves sleep out everywhere.

- **Steps** and **distance** must count from midnight. A sensor that counts from the last restart of the phone gives wrong totals. Distance can be in km, m, mi, ft or yd and is shown in km.
- **Sleep** is the length of the last night, in h, min or s.

Runs are typed in, because Home Assistant does not receive workouts from the phone. They count as active days, and the **Running** tab shows your pace, your records and a countdown to your race. Whoever does not run can turn running off in Settings; saved runs are kept.

**Compare with the household** in Settings is off until each person turns it on. Then the **Together** tab shows everyone who takes part side by side, and lets them start challenges. A profile linked to a login can only be joined from that login.

Exercises can be measured by count, time, distance, or weight with repetitions. **+ Your own exercise** on Today adds one. Each person chooses in Settings which exercises they see.

Each person can change the look for themselves with **their own CSS** in Settings. New CSS is tried for 30 seconds first and goes back by itself if it is not kept. It cannot load anything from other servers. If something still goes wrong, turn off **Allow own CSS** on this app's **Configuration** tab in Home Assistant and restart the app. [Names and colours to use](https://github.com/YuryFilipovich/ha-fitness-tracker/blob/main/docs/custom-css.md).

Each person can download all of their records as CSV files in Settings.

Everyone who can open the app sees and can edit every profile.

All data stays in the app's own storage and is part of Home Assistant backups. The app stops for a moment during a backup so that the file is copied cleanly. Uninstalling the app deletes its data.

The screens use the Onest typeface, licensed under the [SIL Open Font License 1.1](https://openfontlicense.org).
