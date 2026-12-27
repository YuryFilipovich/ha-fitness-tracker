# Your own CSS

Open **Settings** in the app, choose **App** and find **Look**. What you write there changes the app for you, on every device on which you use it. Others in the household keep their own look. An empty field means the default look.

1. Write or paste your CSS, or choose **Start with an example**.
2. Choose **Try it**. The new look is shown for 30 seconds, also on the other tabs.
3. Choose **Keep** to save it. Otherwise the app goes back by itself.

Your rules always win over the app's own rules. You do not need `!important` or long selectors. The exceptions are the colours of people and the sizes of bars, which are set on the element itself and do need `!important`.

## Variables

Most changes need only these. Set them on `:root`. A value set there applies to the dark and the light look; put it inside `@media (prefers-color-scheme: dark)` or `light` to change one of them.

| Variable | Used for |
| --- | --- |
| `--bg` | Page background |
| `--surface` | Cards |
| `--surface-2` | Buttons and chosen items |
| `--text` | Text |
| `--muted` | Less important text |
| `--line` | Thin lines and borders |
| `--accent` | Main buttons and highlights |
| `--accent-text` | Text in the colour of `--accent`. Follows it, a little darker on a light background |
| `--on-accent` | Text on `--accent` |
| `--good` | Reached targets |
| `--danger` | Errors |
| `--steps` | Steps in graphs |
| `--exercise` | Exercises in graphs |
| `--sleep` | Sleep in graphs |
| `--run` | Runs in graphs |
| `--body` | Weight, body fat and waist in graphs |
| `--map-land` | Journey map: land |
| `--map-near` | Journey map: land along the way |
| `--map-water` | Journey map: sea, lakes and rivers |
| `--map-forest` | Journey map: forests |
| `--map-town` | Journey map: towns |
| `--map-road` | Journey map: roads |
| `--radius` | Rounded corners of cards |
| `--font` | Typeface, as a `font-family` list |

## Parts

Select a part with its name, for example `[data-part='streaks'] { … }`.

| Part | What it is |
| --- | --- |
| `header` | The people and the gear at the top |
| `nav` | The tabs |
| `tabs` | The pages inside Progress and Settings |
| `main` | Everything below or above the tabs |
| `dialog` | A window over the page |
| `message` | The short message with **Undo** |
| `steps`, `sleep`, `weekly-goals`, `exercises` | Today |
| `wrapped-ready` | The notice on Today about a new Wrapped |
| `week-ready`, `week` | The notice on Today and the weekly summary itself |
| `streaks`, `badges`, `goal`, `active-days`, `records` | Streaks, badges and progress |
| `chart` | A graph with bars |
| `body` | Weight, body fat and waist on Progress |
| `race`, `run-totals`, `pace`, `runs`, `run-records` | Running |
| `challenge`, `comparison` | Together |
| `journey`, `journey-finish`, `journey-map`, `journey-rides`, `journey-stops` | Journey |
| `passport`, `stamps`, `postcard` | The passport under Journey. Its paper, stamps and pictures keep their own colours |
| `journey-card` | The journey on Today |
| `island`, `island-scene`, `island-today`, `island-hunt`, `island-buildings`, `island-finds`, `island-names`, `island-neighbours` | Island. The drawing itself keeps its own colours |
| `island-card` | The island on Today |
| `past-day` | Days |
| `person`, `running-switch`, `days-off-switch`, `weekly-switch`, `home-sensors`, `reminders`, `household`, `goal-settings`, `body-switch`, `body-sensors`, `journey-switch`, `island-switch`, `exercise-list`, `own-css`, `export`, `import`, `login`, `units` | Settings |
| `wrapped` | Wrapped, around the cards |

The open tab is on the outermost element: `[data-tab='today'] [data-part='steps']` is the steps card on Today only. The names are `today`, `progress`, `together`, `journey` and `settings`, and `island`, `running`, `days` and `wrapped` for the pages of Progress.

## Classes

| Class | What it is |
| --- | --- |
| `.card` | Every card |
| `.btn` | A button |
| `.primary` | The main button, together with `.btn` |
| `.figure` | A card's large number |
| `.muted` | Less important text |
| `.error` | An error message |

Only the names on this page stay the same between versions. Others, above all those that start with `svelte-`, change without notice.

## Limits

- Nothing can be loaded from other servers: no `@import`, fonts or pictures from elsewhere. A font or picture can be written into the CSS as a `data:` address. Files in Home Assistant's `www` folder work too, as `url('/local/picture.jpg')`. The CSS can have up to 100 KB.
- The Wrapped cards keep their own colours, because they are also saved as pictures.

## If the app becomes unusable

- During a trial, wait 30 seconds.
- CSS that hides Today, the gear for Settings or the CSS field is not saved. If it hides them later, for example on a smaller screen, the app shows its default look there and says why.
- To switch own CSS off for everyone, open the app's **Configuration** tab in Home Assistant, turn off **Allow own CSS** and restart the app. What people wrote is kept.
