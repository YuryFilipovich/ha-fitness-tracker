# Changelog

## 0.17.2

- When a weight or body fat sensor gives a value that is not saved, Progress now shows the value and says why. An iPhone does not tell when you measured, so the first value waits there until you choose its day. In 0.17.0 it was skipped without a word.

## 0.17.1

- Lists to choose from, such as the year, the phone for reminders or what a challenge counts, are now drawn by the app itself. An Android tablet could show them without a background, like the list of sensors before 0.16.2.

## 0.17.0

Weight and body fat can come from sensors. What you saved until now stays as it is.

- Turn on **Weight, body fat and waist** under **Settings > Features** and choose a weight sensor, a body fat sensor or both. They usually come from the Home Assistant app on your phone, with Health Connect on Android or Apple Health on an iPhone. You can still type everything in, and what you typed is never replaced.
- Body fat is new, with its own trend line on Progress and a column in your download.
- As before, only your own login sees the measurements in this app. The sensors themselves may be visible to others in Home Assistant.
- An iPhone does not tell when you stepped on the scale. The app therefore starts with the next new value, and saves it for the day it arrives.

## 0.16.2

- The list of sensors under **Settings > People** is readable in the Home Assistant app on Android. The phone could show it without a background, on top of the text behind it. The app now draws the list itself, and finds sensors by any words from their name.

## 0.16.1

- "Add Indoor cycling" in a journey by bike no longer adds a second exercise when there is one with that name that did not count for journeys by bike. It makes that one count instead.
- In a race, the pin of someone just behind or ahead of you is no longer hidden behind your own.

## 0.16.0

Virtual journeys by bike, indoors and outdoors. No saved record changes, and journeys on foot count exactly as before.

- When you start a journey, choose **Walking** or **Cycling**. A journey by bike counts only the rides you log, a journey on foot only what you walk and run. You can have both at the same time.
- Alone, together or as a race, on every prepared route and on your own ones. The search for an own route finds a way by bike.
- **Add Indoor cycling** and **Add Outdoor cycling** put the exercises on Today with one tap. Rides are typed in by distance.
- Do you already log cycling by distance? An exercise whose name begins a word with cycl, bik or spinning counts at once. For any other name, edit it under **Settings > Exercises** and turn on **Counts for journeys by bike**.
- Stamps, postcards and the summary at the end say that you came by bike.

## 0.15.1

Only for Home Assistant in Docker. Nothing changes on Home Assistant Operating System.

- After a restart of the computer, the app now waits for Home Assistant and its time zone. Until now it could use the time in Warsaw for up to five minutes, so what you logged then could land on the wrong day.
- If the app cannot reach Home Assistant or the token is wrong, the log now says so.

## 0.15.0

Fitness Tracker can now also run next to Home Assistant in Docker. No saved record changes.

- Experimental support for Home Assistant in Docker, with a [guide](https://github.com/YuryFilipovich/ha-fitness-tracker/blob/main/docker/README.md).
- After a restart of Home Assistant, Today now says when and how your steps arrive.
- The choice of sensors now says which steps sensor to take on an iPhone.
- Nothing changes on Home Assistant Operating System: installing, updating, backups and logging in work as before.

## 0.14.5

Ready for the new year. No saved record changes.

- If you change the time zone in Home Assistant, the app now follows within five minutes. Until now it kept the old one until you restarted the app, so a new day, and the island on 1 January, could begin at the wrong hour.

## 0.14.4

Less memory and less work for the processor. No saved record changes.

- The app holds on to much less memory once you have records of several years.
- The moving island keeps the browser half as busy after a minute without a touch, and rests after ten minutes. It goes on as soon as you move the mouse or touch the page.
- Together is worked out faster.

## 0.14.3

A tidier Progress page on a wide screen. No saved record changes.

- The graph of an exercise is now as tall as the list beside it, and no longer slides down a little while you scroll.
- With more than eight exercises, the list has three columns, so it stays short. Only with more than fifteen does the graph still move along, so that you see it for the exercises further down.

## 0.14.2

Many more tests, now also in the engine of Safari, and what they found. No saved record changes.

- Orange text such as "+ Add" is darker on a light background, so it is easier to read. Your own CSS can change it with `--accent-text`.
- After closing a window with the keyboard, you go on where you were instead of at the top of the page.
- Screen readers now read the days of a streak, race facts, running records and passport stamps correctly.

## 0.14.1

A check of everything new since 0.11.5: island levels, treasure hunts, types of exercise and the passport. No saved record changes.

- A postcard that you turned over no longer turns back by itself when new steps arrive.
- The passport shows which journey has new stamps. Back on the map, the marker no longer walks the same way again.
- Today loads less: the drawings of the postcards are fetched only with the Journey page.
- Milestones of your own routes without a chosen picture get a better one. A text such as "you can see the peaks" no longer leads to a lake.
- A hunt no longer mentions running to someone who has switched Running off.
- On very narrow phones, words in the passport are no longer cut in two.
- The download of your records now has the treasures you opened, and the type of each exercise.

## 0.14.0

Your journeys have a passport. No saved record changes.

- **Passport:** a new page under Journey. Every place you reach gives you a stamp with the day and the distance, and an illustrated postcard. Turn the postcard over to read about the place, or save it as a picture. Journeys you have already walked have their stamps from the start.
- **Together:** a journey together shows your names, the stamps and the way, and nothing about who walked more. In a race, each person has their own stamps.
- **Your own routes** work the same way: each milestone becomes a stamp and a postcard. While you make a route, the app says that the passport needs milestones. A route without them has stamps for the start, halfway and the finish, and you can add milestones at any time.
- The question for the AI assistant now also asks for the kind of picture on each postcard. You can change it for every milestone. Older routes get a picture that fits what is written about the place.

## 0.13.0

Treasure hunts can ask for a type of exercise. No saved record changes.

- **Types of exercise:** every exercise now is strength, core, cardio, or stretching and balance. The included exercises have theirs. Your own ones got one from their name and measure, so please check them: Settings, Exercises, **Edit**.
- **Hunts that fit:** a hunt can ask for days with one of these types, such as "Do strength exercises on 3 days", and names the exercises that count. It only asks for types you have done in the four weeks before.
- A hunt for running still counts only the runs you log, never walking.
- If you change the type of an exercise that has records, hunts go by it from the next Monday, so no hunt changes halfway.

## 0.12.0

Rare finds have levels, every week brings a treasure hunt, and the island is bigger. No saved record changes.

- **Levels:** a rare find now collects stars and grows from common to rare, epic and legendary, each with a drawing of its own. A star comes from earning the find again or from a treasure. Tap a find to see all its sizes and what the next star takes.
- **Treasure hunt:** each full week from Monday to Sunday asks for something else that fits your usual week, such as a number of steps, days with exercise or one big day. Finish it and open the chest: it holds a star for one of your finds, or a find you do not have yet. A week without a treasure costs nothing.
- **A bigger island:** there is more land, and things on it are smaller next to it. Every building and find has a place that is kept free for it from the first day, and none covers another, however big they get. Your island in January therefore looks different from earlier previews.
- The golden statue now rises with your step goal: a block of stone at 10%, bronze at 25%, silver at 50% and gold when you reach the goal. No treasure helps it.
- Some finds come earlier, because they have more to grow: the deer after 25 days with exercise, the stone circle after 30 active days, and the balloon after 300,000 steps.
- The treasure chest for a 30-day streak is now called Dragon's gold, so that it is not mistaken for the chest of the week.

## 0.11.5

A check with the times at which real iPhones send their data. Steps, distance and sleep were saved under the right days. No saved record changes.

- The words inside the ring of steps no longer touch it, also with long words, high numbers and larger text.
- "Last sync" under the steps is now the time when the phone last sent its steps. A phone can send its sleep again without them, which made old steps look fresh.
- When the phone sends no sleep, Today says that it may have none recorded instead of pointing to Settings.

## 0.11.4

A check of Progress, Journey and Island as they are shown, from the last days of 2026 to January 2028, against a separate calculation. The results of the server were right. No saved record changes.

- Long times are written as hours and minutes, such as 2 h 7 min instead of 127:02.
- Fixed: the graph of an exercise with only one or two repetitions a day had the same number twice on its axis.
- Records from another year say which year.
- The island keeps places free for rare finds that come in later versions, so that a new one moves nothing you already have. Some trees therefore stand elsewhere than on a preview of the island.
- An open page no longer stops working when an update brings finds or buildings that it does not know yet.
- On someone else's island, the descriptions no longer say that you did it.
- Fixed: the hot-air balloon was cut off at the top in the list of rare finds.

## 0.11.3

A check of the whole server and its database for logic, speed and security. No saved record changes.

- While the app is open and nothing new was saved, the server no longer goes through all your records every minute.
- Fixed: a sensor that reports an impossible number, such as millions of steps in a day, could leave a record that no real day can beat, or stop the pages from loading. Steps above 200,000, distances above 300 km and nights above 24 hours are now left out, and Today says so when the value is missing for that reason.
- A website on another port of the same machine can no longer change anything in the app through your browser.
- Closing a page while it loads no longer leaves an error in the log.

## 0.11.2

A check of every screen for speed, memory, unused code and requests. No saved record changes.

- The app opens faster: Today loads first and needs less than half of the code it needed before. The other pages follow a moment later.
- Switching a setting on or off no longer loads everything twice and no longer empties the screens for a moment.
- If one part cannot be read, the others are still shown and kept up to date.
- The runs of a day are sent again only when they changed.
- The detailed map of a journey no longer keeps every piece you looked at in memory.
- Fixed: during a timer, the phone could go to sleep after you had switched to another app and back.
- Fixed: a slow answer for a day, unit or list you had already left could replace the newer one.
- Fixed: a day before the graphs begin flickered whenever the app read new values.
- Fixed: your own CSS for `message` did not reach the message after saving an exercise.
- The README says more clearly that everyone with a login to the same Home Assistant can edit every profile.

## 0.11.1

A check of everything added since 0.9.2. Separate programs calculated the islands, journeys, streaks, goals and challenges of invented people again and agree with the app. No saved record changes.

- Fixed: the island page used more and more of the browser's memory while it was open.
- The moving picture of the island needs less than half as much computing power.
- Fixed: a month of long walks below the step goal, or without one, could be called a quiet month.
- Fixed: on the first day of a streak, the lighthouse could hide what a run left on the beach, and the first pine could stand out of sight behind the mountains.
- Fixed: with several finds, ships or buildings on one day, the description of the one you tapped could change to another.
- Each island has its own order of names, so two people with a similar month seldom get the same one, and there are twice as many names.
- Without a step goal, the island now says that walks do not count for the lighthouse.

## 0.11.0

- A finished journey now has its own summary: how many days it took, the distance and percentage of each person, and facts such as the best day, the slowest stretch and who walked the most on more days. In a race it shows the places and when each person arrived. You can open it again at any time under Earlier journeys. Journeys you finished before have it too.
- Today shows a finished journey for three days. The Journey tab opens with the summary the first time after you arrive.
- A journey together shows the percentage of each person while you walk.
- After a usual day is walked, a journey says how far ahead of it you are, and how much further today brings the arrival a day closer. The expected date itself has not changed: it always counted today as a usual day.
- The list of milestones has a slim scrollbar.

## 0.10.0

New: your island. From 1 January 2027, every day adds something to an island that nobody else has. Until then you can see how many days are left and what there will be to discover.

- It is a page of Progress, with a small view on Today.
- Walking grows meadows and forests, running makes beaches and a coastal road, and exercises raise mountains. A day counts for whatever you did most.
- Every exercise builds something of its own, in five sizes. Tap a building to choose another look for it.
- Every week of a streak adds a floor to your lighthouse. A day off pauses it. A streak of a week or more leaves its lighthouse standing when it ends, and nothing else is taken away on quiet days.
- Rare finds such as a rainbow, a whale or a volcano mark records, comebacks and other special days, and each finished month gives the island a new name.
- Watch the island grow day by day, zoom in, tap things to see how they came about, and save a picture.
- It follows the seasons and the time of day at home. A new island starts every year, and the old ones stay.
- If you take part in **Compare with the household**, you can visit each other's islands. They show no weight or waist and no reasons for days off.
- Don't want it? Switch it off in **Settings > Features**. No record is changed.

## 0.9.5

A check of Today, Progress and Together. A separate program calculated the streaks, goals, records, badges, weeks and challenges of invented people again. Nothing you saved changes.

- Fixed: a shared running challenge could stay at "0 km to go" although the target was reached.
- Fixed: some percentages of weekly goals and shared challenges were one too low, such as 28% for 29 of 100.
- Fixed: once the yearly step goal is reached, Progress shows the day it happened. Before, "Finish at this pace" went on showing a calculated date.
- Fixed: "Finish at this pace" could be a day late for someone exactly on pace.
- Fixed: the average sleep under Progress left out last night, although that night is over.
- Fixed: a day of an earlier year was compared with this year's step target on Today, and its mark as a day off was missing.
- Fixed: a challenge in steps compared with usual announced scores for tomorrow, even if nobody had enough earlier days for one.
- Fixed: Together said "No steps saved" under Running for someone who turned running off.

## 0.9.4

The distances, milestones and arrivals of all three kinds of journeys were calculated again by a separate program and agree. These parts around them were wrong:

- Fixed: the expected arrival of a journey that has not started yet was one day too late.
- Fixed: the usual pace was too high for someone who had not walked for the first days of the last four weeks.
- Fixed: someone who had finished a shared journey and then turned journeys off could not accept the next invitation.
- Fixed: on days without a distance, a newly worked out length of your step also changed old days. That could move a marker back and even undo an arrival. Now each day keeps the length that was known then. A length you type still counts for all days.

## 0.9.3

- Fixed: finding places and ways for your own route failed for everyone with a message about an unknown certificate. The published app had no list of trusted certificates.
- When something outside the app fails, the message now says so, instead of "The app is not running".
- The windows for a new journey and for your own route are easier to use: routes in two columns on a PC, the title and the main button always in view, and a place is taken at once when it is the only one found.

## 0.9.2

A check of the whole app. Nothing you saved changes.

- Fixed: with miles, a half marathon typed as 13.1 mi and a marathon typed as 26.2 mi did not earn their badges.
- Fixed: the length of a step you were typing in Settings was lost when new steps arrived.
- Fixed: a page left open past midnight did not let you add the new day's weight or waist.
- Fixed: a damaged answer from the route server showed a general error instead of saying what to do.
- Fixed: a damaged milestone text or a very winding GPX file could keep the server busy for a long time.
- Clearer texts in the weekly summary, on Journey and next to the switch for weight and waist.

## 0.9.1

- Fewer tabs: Today, Progress, Together and Journey. Running, Days and Wrapped are now pages of Progress, and a gear at the top opens Settings.
- Settings has five short pages instead of one long one: Features, Exercises, Reminders, People and App. Every setting is still there and keeps its value.
- Today tells you when a new Wrapped is ready.

## 0.9.0

Everything here is part of virtual journeys, which stay off until you turn them on in Settings.

- Your own routes: choose where to start and where to end, and the app finds the way on foot. For this it asks two public OpenStreetMap servers, only when you press the buttons for it. It tells you what is sent, and you can switch it off or use your own servers in the app's configuration. A GPX file works too, without the internet.
- Milestones for your own route, if you want them: copy a ready question with your start, end and way into an AI assistant and paste its answer back. The app leaves out places that are not on the way and shows you the rest before you save.
- Races: invite your household to walk the same route, each with their own marker, and see who arrives first.
- Around the world: a new route of about 23,000 km from Lisbon to Lisbon through Europe, Asia and North America. The seas are crossed by ship and count no distance.
- Fixed: on some routes, parts of the coast were missing on the detailed map.

## 0.8.0

- Virtual journeys, off until you turn them on in Settings: what you walk each day moves you along a real route, such as Warsaw to Lisbon (3,463 km), alone or together with your household. Ten routes with a map, milestones and an estimated arrival. The maps are part of the app, so nothing is loaded from other servers, and the download is about 5 MB larger. Map data: © OpenStreetMap contributors and Natural Earth.
- Rest, sick and holiday days: mark one day or a period, also afterwards or up to a year ahead, and your streaks pause instead of ending. The household sees that a day was off, but not why. Can be switched off in Settings.
- Miles and pounds: choose the units for distance and weight in Settings, each person for themselves. Inches for the waist come with pounds. Saved records do not change, so you can switch back at any time.
- The guide names the iPhone sensors to choose for steps, distance and sleep.

## 0.7.0

Everything new here is off until you turn it on in Settings, and each person decides for themselves. Settings has a new order: what you track comes first.

- Sensors in Home Assistant: steps left, step target, streak, active day and goal status, for dashboards and automations.
- Reminders on your own phone: steps left, a streak that would end today, and the weekly summary, at the times you choose. Nothing is sent when the day is already done.
- Weekly summary: your week at a glance every Sunday evening, compared with the week before.
- Weekly goals: set a target for any exercise and watch its ring fill on Today, from Monday to Sunday.
- Weight and waist with a trend line on Progress, visible only to your own Home Assistant login.
- Import past steps, distance and sleep from Apple Health, Samsung Health, Garmin, Fitbit, Google Fit or a CSV file. You see what would change first, and can undo it later.

## 0.6.1

- On an iPhone, Today should no longer scroll sideways: the hidden date field behind Other day was a little wider than the screen. Very long names no longer make a screen too wide either.
- Fixed: on Days, 7.000 typed for steps was saved as 7. Steps can now be typed as 7000, 7,000, 7.000 or 7 000.
- Fixed: on Days, a day opened by its date disappeared after Earlier days, and its change could no longer be undone.
- Days adds yesterday to the list when the page stays open past midnight.
- People who chose white, black or a similar colour can now see their bars and lines in Together.
- Wrapped: the first card always explains its exercise dots, and Try again loads the year that was chosen.
- Clearer texts, tidier totals and graph legend on Running.

## 0.6.0

- Running is optional: each person can switch it off in Settings. Saved runs and races are kept.
- The button for your own exercise is now at the end of the list on Today.
- Fixed: own CSS could be lost when the page was closed right after Keep.
- Fixed: a mistyped year, such as 0202, was saved and then made every screen slow. Dates before 2000 are refused.
- Fixed: hiding an exercise could undo a new name that someone else had just given it.
- Fixed: a shared target of 10.5 was read as 105. Targets and step goals are whole numbers.
- After a lost connection, the runs on Today stay in view and can be loaded again.
- Settings open faster with years of records, and the log no longer repeats every minute that Home Assistant is away.

## 0.5.0

- Your own exercises can be measured by count, time, distance in kilometres or metres, or weight with repetitions. A count can have its own word, such as laps. Add one straight from Today.
- Each person chooses which exercises they see, and in which order. What one person adds stays hidden for the others until they turn it on.
- Own CSS: each person can change the look in Settings, with a trial that undoes itself. The Allow own CSS option in the app's configuration switches it off for everyone.
- Wrapped: cards for your runs and a finished race.

## 0.4.1

- Faster screens, above all Progress.
- Less work for Home Assistant: a page in the background no longer refreshes, and data that has not changed is not sent again.

## 0.4.0

- Running: log runs with distance, time, pulse and a note. See kilometres per week and month, your pace, records, and a countdown to your race with an estimated finish time. A run counts as an active day.
- Together: compare yourself with others in the household and challenge them, against each other or towards one shared target. It is off until each person turns it on in Settings, and every challenge has to be accepted. A fair measure compares everyone with their own usual steps.
- Badges on the Progress screen, for steps, streaks, exercises and runs.
- Exercises can be added, renamed, hidden and put in another order in Settings.
- All records of a person can be downloaded as CSV files in Settings.

## 0.3.1

- Today, Yesterday and Other day now change steps, distance and sleep too. Before, only the exercises changed and the steps stayed on today.
- Today shows last night's sleep. If a reading cannot be saved yet, the app says why, and last night can be confirmed by hand.
- Sleep is optional: without a sleep sensor it is left out everywhere.

## 0.3.0

- First public version, also for 64-bit Raspberry Pi and other aarch64 devices.
- Days follow the time zone set in Home Assistant.
- When you choose a sensor, the app says if it cannot read its unit. Distance also accepts feet and yards.
- Wrapped opens on 15 December 2027, and on 15 December of each later year.

## 0.2.0

- New look with a layout for PC screens, in a dark and a light version.
- Progress: step goal against an even pace, graphs for 30 days, 12 weeks and the year, a calendar of active days, and records.
- Streaks for active days, exercises and the daily step target.
- Wrapped: the year as cards that can be saved as images.

## 0.1.0

- First version: people, step goals, sensor choice and login through Home Assistant.
- Exercise logging by sets or as a total, with edit, undo and a timer.
- Automatic steps, distance and sleep, with hand correction of past days.
