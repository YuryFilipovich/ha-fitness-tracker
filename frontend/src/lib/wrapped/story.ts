import { formatTotal, type Measure } from '../exercises/log'
import { distance as distanceText, distanceNumber, distanceWord, inDistance, units } from '../units.svelte'
import { clockTime, paceOf } from '../running/running'

export type Best = { date: string; value: number }
export type Item = Measure & {
  slug: string
  name: string
  total: number
  days: number
  best_day: Best
  best_set: Best | null
}

/** The answer of backend/internal/wrapped. A null part has no records and no card. */
export type Summary = {
  year: number
  from: string
  to: string
  complete: boolean
  days: number
  steps: {
    total: number
    days: number
    average: number
    best: Best
    goal: number | null
    goal_met: string | null
    months: (number | null)[]
    weekdays: number[] | null
    daily: (number | null)[]
  } | null
  distance: { total_km: number; best: Best } | null
  sleep: { nights: number; average_min: number; longest: Best; months: (number | null)[] } | null
  exercises: { reps: number; seconds: number; days: number; items: Item[] } | null
  runs: {
    count: number
    days: number
    metres: number
    seconds: number
    longest: { date: string; metres: number }
    daily: number[]
    race: { name: string; date: string; metres: number; seconds: number } | null
  } | null
  active: { days: number; calendar: string; longest: { from: string; to: string; days: number } } | null
  missing: string[]
}

export type CardId =
  | 'cover'
  | 'steps'
  | 'months'
  | 'distance'
  | 'best-day'
  | 'weekdays'
  | 'runs'
  | 'race'
  | 'exercises'
  | 'favourite'
  | 'active'
  | 'streak'
  | 'sleep'
  | 'finale'

export type Card = {
  id: CardId
  ground: 'dark' | 'light' | 'steps' | 'run' | 'exercise' | 'sleep'
  title: string
  value: string
  /** Lines of text below the picture. */
  notes: string[]
}

const MARATHON_KM = 42.195

export const count = (n: number) => Math.round(n).toLocaleString('en-GB')

/** 5400 seconds are "1 h 30 min"; below a minute it stays "45 s". */
export function duration(seconds: number): string {
  if (seconds < 60) return `${seconds} s`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 10 && seconds % 60) return `${minutes} min ${seconds % 60} s`
  if (minutes < 60) return `${minutes} min`
  return minutes % 60 ? `${count(Math.floor(minutes / 60))} h ${minutes % 60} min` : `${count(minutes / 60)} h`
}

export const amount = (n: number, x: Measure) =>
  x.unit === 'seconds' ? duration(n) : x.unit === 'reps' && !x.count_name ? plural(n, 'rep') : formatTotal(n, x)

export function day(date: string, options: Intl.DateTimeFormatOptions = { day: 'numeric', month: 'long' }): string {
  return new Date(date + 'T00:00:00Z').toLocaleDateString('en-GB', { timeZone: 'UTC', ...options })
}

export const monthNames = Array.from({ length: 12 }, (_, i) =>
  day(`2027-${String(i + 1).padStart(2, '0')}-01`, { month: 'long' }),
)
export const weekdayNames = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday']

export const plural = (n: number, one: string, many = one + 's') => `${count(n)} ${n === 1 ? one : many}`

/** The position of the highest value. */
export const top = (values: (number | null)[]) => values.reduce<number>((b, v, i) => ((v ?? 0) > (values[b] ?? 0) ? i : b), 0)

export const marathons = (km: number) => Math.floor(km / MARATHON_KM)

export const daysInYear = (year: number) => (Date.UTC(year + 1, 0, 1) - Date.UTC(year, 0, 1)) / 86_400_000

/** The cards that this person's records can fill, in the order they are shown. */
export function story(s: Summary, name: string): Card[] {
  const { steps, distance, sleep, exercises, runs, active } = s
  if (!steps && !distance && !sleep && !exercises && !runs) return []
  const cards: Card[] = [
    {
      id: 'cover',
      ground: 'dark',
      title: name,
      value: String(s.year),
      notes: [s.complete ? 'One line for every day' : `One line for every day until ${day(s.to)}`],
    },
  ]
  const add = (id: CardId, ground: Card['ground'], title: string, value: string, ...notes: string[]) =>
    cards.push({ id, ground, title, value, notes })

  if (steps) {
    const notes: string[] = []
    if (steps.goal) {
      const percent = (steps.total / steps.goal) * 100
      notes.push(`${percent < 10 ? Math.floor(percent * 10) / 10 : Math.floor(percent)}% of your ${count(steps.goal)} goal`)
      if (steps.goal_met) notes.push(`Goal reached on ${day(steps.goal_met)}`)
    }
    notes.push(`${count(steps.average)} on an average day`)
    add('steps', 'steps', 'Steps you took', count(steps.total), ...notes)

    if (steps.months.filter((m) => m !== null).length > 1) {
      const best = top(steps.months)
      add('months', 'dark', 'Your biggest month was', monthNames[best], `${count(steps.months[best] ?? 0)} steps`)
    }
  }
  if (distance) {
    const n = marathons(distance.total_km)
    add(
      'distance',
      'light',
      'You covered',
      `${count(inDistance(distance.total_km * 1000))} ${units.distance}`,
      n > 0
        ? (n === 1 ? 'As far as a marathon' : `As far as ${count(n)} marathons, one dot each`)
        : `${Math.floor((distance.total_km / MARATHON_KM) * 100)}% of a marathon`,
      `Longest day: ${inDistance(distance.best.value * 1000).toFixed(1)} ${units.distance} on ${day(distance.best.date)}`,
    )
  }
  if (steps && steps.days > 1) {
    add(
      'best-day',
      'steps',
      `On ${day(steps.best.date, { weekday: 'long', day: 'numeric', month: 'long' })} you took`,
      count(steps.best.value),
      'Your biggest day in steps',
    )
  }
  if (steps?.weekdays) {
    add('weekdays', 'dark', 'You walk most on', `${weekdayNames[top(steps.weekdays)]}s`, 'Average steps per weekday')
  }
  if (runs) {
    add(
      'runs',
      'run',
      'You ran',
      `${whole(runs.metres)} ${units.distance}`,
      `${plural(runs.count, 'run')}, ${duration(runs.seconds)} in all`,
      `Longest: ${distanceText(runs.longest.metres)} on ${day(runs.longest.date)}`,
    )
    if (runs.race) add('race', 'light', runs.race.name, clockTime(runs.race.seconds), 'You finished the race')
  }
  if (exercises) {
    const { reps, seconds } = exercises
    add(
      'exercises',
      'exercise',
      'You trained on',
      plural(exercises.days, 'day'),
      ...(reps ? [plural(reps, 'rep')] : []),
      ...(seconds ? [`${duration(seconds)} of holding still`] : []),
    )
    const x = exercises.items[0]
    add('favourite', 'light', 'You kept coming back to', x.name, `Done on ${plural(x.days, 'day')}`)
  }
  if (active) {
    add('active', 'dark', 'You were active on', `${count(active.days)} of ${plural(s.days, 'day')}`)
    if (active.longest.days > 1) {
      const { from, to, days } = active.longest
      // Days off lie between the dates but do not count.
      const paused = (Date.parse(to) - Date.parse(from)) / 86_400_000 + 1 - days
      add(
        'streak',
        'light',
        'Longest streak',
        String(days),
        `${day(from)} to ${day(to)}${paused > 0 ? `, ${plural(paused, 'day')} paused` : ''}`,
      )
    }
  }
  if (sleep) {
    add(
      'sleep',
      'sleep',
      'An average night was',
      duration(sleep.average_min * 60),
      `Longest: ${duration(sleep.longest.value * 60)}, ending on ${day(sleep.longest.date)}`,
      `From ${plural(sleep.nights, 'recorded night')}`,
    )
  }
  add('finale', 'dark', name, `${s.year}${s.complete ? '' : ' so far'}`)
  return cards
}

/** Whole kilometres or miles, but 0.8 does not become 1. */
const whole = (metres: number) => distanceNumber(metres, inDistance(metres) < 10 ? 1 : 0)

const ROWS = 8

/** What was trained, for the list on the exercise card. */
export function trained(s: Summary): { name: string; value: string }[] {
  const rows = [
    ...(s.runs ? [{ name: 'Running', value: `${whole(s.runs.metres)} ${units.distance}` }] : []),
    ...(s.exercises?.items ?? []).map((x) => ({
      name: x.name,
      value: x.unit === 'reps' && !x.count_name ? count(x.total) : amount(x.total, x),
    })),
  ]
  // People can add their own exercises, so the list can be longer than the card.
  return rows.length <= ROWS + 1 ? rows : [...rows.slice(0, ROWS), { name: `and ${rows.length - ROWS} more`, value: '' }]
}

/** The facts on the card of a finished race. */
export const raceFacts = (race: NonNullable<NonNullable<Summary['runs']>['race']>) => [
  { label: 'Day', value: day(race.date), note: '' },
  { label: 'Distance', value: distanceText(race.metres), note: '' },
  { label: 'Pace', value: `${clockTime(paceOf({ distance_m: race.metres, seconds: race.seconds }))} per ${units.distance}`, note: '' },
]

/** The figures on the last card: at most seven, only those that exist. */
export function finale(s: Summary): { label: string; value: string }[] {
  const { steps, distance, sleep, exercises, runs, active } = s
  return [
    steps && { label: 'steps', value: count(steps.total) },
    distance && { label: distanceWord(), value: count(inDistance(distance.total_km * 1000)) },
    runs && { label: `${distanceWord()} run`, value: whole(runs.metres) },
    exercises && exercises.reps > 0 && { label: 'reps', value: count(exercises.reps) },
    exercises && exercises.seconds > 0 && { label: 'of holding still', value: duration(exercises.seconds) },
    active && { label: active.longest.days === 1 ? 'day in a row' : 'days in a row', value: count(active.longest.days) },
    sleep && { label: 'average night', value: duration(sleep.average_min * 60) },
  ].filter((f) => !!f)
}

/** A card in words, for screen readers. */
export const inWords = (c: Card, s: Summary) =>
  [
    `${c.title} ${c.value}`,
    ...c.notes,
    ...(c.id === 'finale' ? finale(s).map((f) => `${f.value} ${f.label}`) : []),
    ...(c.id === 'exercises' ? trained(s).map((x) => (x.value ? `${x.name}: ${x.value}` : x.name)) : []),
    ...(c.id === 'race' && s.runs?.race ? raceFacts(s.runs.race).map((f) => `${f.label}: ${f.value}`) : []),
  ].join('. ')
