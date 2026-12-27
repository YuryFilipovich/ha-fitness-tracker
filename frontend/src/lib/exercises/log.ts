import { distance, distanceWord, factorOf, units, weight } from '../units.svelte'

/**
 * Distances are stored in metres, weights in grams. 'metres' stays in metres for everyone,
 * because a pool or a track is; 'kilometres' and 'weight' follow the chosen units.
 */
export type Unit = 'reps' | 'seconds' | 'metres' | 'kilometres' | 'weight'

/** How an exercise is measured. `count_name` says what is counted if not repetitions. */
export interface Measure {
  unit: Unit
  count_name: string
}

/** What was done of one exercise on one day: sets or one total, never both. */
export interface Log {
  sets: number[]
  total: number | null
  /** The grams of each set, only for exercises with weights. */
  weights?: number[]
}

export interface DayExercise extends Measure {
  id: number
  slug: string
  name: string
  hint: string
  log: Log
  last: { date: string; log: Log } | null
}

export interface Day {
  date: string
  today: string
  exercises: DayExercise[]
}

export const emptyLog = (): Log => ({ sets: [], total: null })

export const isEmpty = (log: Log) => log.sets.length === 0 && log.total === null

const same = (a: number[], b: number[]) => a.length === b.length && a.every((n, i) => n === b[i])

export const sameLog = (a: Log, b: Log) =>
  a.total === b.total && same(a.sets, b.sets) && same(a.weights ?? [], b.weights ?? [])

/** The amount of the whole day. With weights these are the grams lifted: 8 times 60 kg are 480 kg. */
export const sum = (log: Log) => log.total ?? log.sets.reduce((a, n, i) => a + n * (log.weights?.[i] ?? 1), 0)

const integer = new Intl.NumberFormat('en-GB', { maximumFractionDigits: 0 })

/** One set, or a total: 34, 1:30, 400 m, 12.5 km or 480 kg. */
export function formatAmount(amount: number, unit: Unit): string {
  switch (unit) {
    case 'reps':
      return integer.format(amount)
    case 'seconds':
      return `${Math.floor(amount / 60)}:${String(amount % 60).padStart(2, '0')}`
    case 'metres':
      return `${integer.format(amount)} m`
    case 'kilometres':
      return distance(amount, 2)
    case 'weight':
      return weight(amount)
  }
}

/** The unit a field or a graph uses for amounts, or null if they are shown as stored. */
export const shownUnit = (unit: Unit) => (unit === 'kilometres' ? units.distance : unit === 'weight' ? units.weight : null)
/** What one step on a graph's axis is in the stored unit. */
export const barUnit = (unit: Unit) => {
  const shown = shownUnit(unit)
  return shown ? factorOf(shown) : 1
}

/** 5400 seconds are "1 h 30 min"; below a minute it stays "45 s". */
export function duration(seconds: number): string {
  if (seconds < 60) return `${seconds} s`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 10 && seconds % 60) return `${minutes} min ${seconds % 60} s`
  if (minutes < 60) return `${minutes} min`
  return minutes % 60 ? `${integer.format(Math.floor(minutes / 60))} h ${minutes % 60} min` : `${integer.format(minutes / 60)} h`
}

/** The same for reading by itself: own counts are named, such as 30 laps, and 127:02 is 2 h 7 min. */
export const formatTotal = (amount: number, x: Measure) =>
  x.unit === 'seconds' && amount >= 3600 ? duration(amount) : x.unit === 'reps' && x.count_name ? `${formatAmount(amount, x.unit)} ${x.count_name}` : formatAmount(amount, x.unit)

/** The sets one by one, such as "12 · 12 · 10" or "8 × 60 kg · 5 × 65 kg", or the total. */
export function describe(log: Log, unit: Unit): string {
  if (log.total !== null) return formatAmount(log.total, unit)
  return log.sets
    .map((n, i) => (log.weights ? `${n} × ${weight(log.weights[i])}` : formatAmount(n, unit)))
    .join(' · ')
}

/** The type of an exercise. A treasure hunt can ask for one. Runs have a log of their own and need none. */
export type Tag = 'strength' | 'core' | 'cardio' | 'stretch'
export const tags: { id: Tag; name: string }[] = [
  { id: 'strength', name: 'Strength' },
  { id: 'core', name: 'Core' },
  { id: 'cardio', name: 'Cardio' },
  { id: 'stretch', name: 'Stretching and balance' },
]
export const tagName = (tag: Tag) => tags.find((t) => t.id === tag)?.name.toLowerCase() ?? ''

const stretching = / (stretch|yoga|balanc|mobility|flexib|tai chi)/
const core = / (plank|crunch|sit ?up|dead bug|abs|core|leg raise|russian twist|hollow|pilates|mountain climb)/
const cardio = / (cardio|cycl|bik|swim|rowing|run|jog|walk|hik|sprint|skip|jump|burpee|stair|elliptical|treadmill|danc|skat|ski|boxing)/
/**
 * The type that fits a new exercise best, by the words in its name and otherwise by its
 * measure. The migration 0090 did the same for the exercises that were already there.
 */
export function suggestTag(name: string, { unit, count_name }: Measure): Tag {
  const text = ` ${name.toLowerCase().replaceAll('-', ' ')}`
  if (stretching.test(text)) return 'stretch'
  if (unit === 'weight') return 'strength'
  if (core.test(text)) return 'core'
  return cardio.test(text) || unit === 'metres' || unit === 'kilometres' || (unit === 'reps' && count_name.trim()) ? 'cardio' : 'strength'
}

/** Whether a new exercise is probably cycling. The migration 0100 did the same for those that were already there. */
export const suggestRide = (name: string) => / (cycl|bik|spinning)/.test(` ${name.toLowerCase().replaceAll('-', ' ')}`)

/** An exercise in the list that a person chooses from. */
export interface ListItem extends Measure {
  id: number
  name: string
  hint: string
  tag: Tag
  /** Its distances count for journeys by bike. */
  ride: boolean
  shown: boolean
  /** Someone has records of it. */
  used: boolean
}

/** The choices when adding an exercise. */
export const measures = (): { unit: Unit; name: string; example: string }[] => [
  { unit: 'reps', name: 'Count', example: 'Repetitions, or anything else you count' },
  { unit: 'seconds', name: 'Time', example: 'With a timer, such as holding a plank' },
  { unit: 'kilometres', name: `Distance in ${distanceWord()}`, example: 'Such as cycling or hiking' },
  { unit: 'metres', name: 'Distance in metres', example: 'Such as swimming or sprints' },
  { unit: 'weight', name: 'Weight and repetitions', example: `Sets such as 8 × ${units.weight === 'lb' ? '135 lb' : '60 kg'}` },
]

/** Units with the same stored amounts. Others cannot replace each other once there are records. */
export const sameStorage = (a: Unit, b: Unit) =>
  a === b || (a === 'metres' && b === 'kilometres') || (a === 'kilometres' && b === 'metres')

/** The server takes no earlier dates. */
export const firstDate = '2000-01-01'

/** Moves a calendar date. Noon UTC keeps clock changes out of it. */
export function addDays(date: string, days: number): string {
  const d = new Date(`${date}T12:00:00Z`)
  d.setUTCDate(d.getUTCDate() + days)
  return d.toISOString().slice(0, 10)
}

/** Building a formatter is slow and the calendar needs hundreds of dates, so each one is made once. */
export function dateFormat(options: Intl.DateTimeFormatOptions) {
  const formatter = new Intl.DateTimeFormat('en-GB', { timeZone: 'UTC', ...options })
  return (date: string) => formatter.format(new Date(`${date}T12:00:00Z`))
}

export const formatDate = dateFormat({ weekday: 'short', day: 'numeric', month: 'short' })
