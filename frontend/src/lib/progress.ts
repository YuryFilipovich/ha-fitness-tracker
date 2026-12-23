import { addDays, dateFormat, formatTotal, type Measure } from './exercises/log'

export type Best = { date: string; value: number }
export type Streak = { current: number; today: boolean; best: number; best_from: string; best_to: string }
export type ProgressDay = {
  date: string
  steps: number | null
  distance_km: number | null
  sleep_min: number | null
  /** 0 without a step goal in that year. */
  step_target: number
  target_met: boolean
  exercised: boolean
  /** A rest, sick or holiday day, which pauses the streaks. */
  off: boolean
}
export type ExerciseHistory = Measure & {
  id: number
  slug: string
  name: string
  days: Record<string, number>
  best_day: Best | null
  best_set: Best | null
}
export type Goal = {
  year: number
  target: number
  daily_target: number
  started: boolean
  done: number
  expected: number
  days_ahead: number
  status: 'on_track' | 'ahead' | 'behind'
  left: number
  needed_per_day: number
  /** Projected date, until the target is reached. */
  finish: string | null
  /** The day the target was reached. */
  reached: string | null
}
export type Progress = {
  today: string
  first: string
  days: ProgressDay[]
  exercises: ExerciseHistory[]
  streaks: { active: Streak; exercise: Streak; steps: Streak | null }
  records: { steps: Best | null; distance: Best | null }
  goal: Goal | null
  last_sync: string | null
}

/** What became of the latest reading of a sensor. */
export type SensorStatus = {
  condition: 'unread' | 'saved' | 'waiting_restart' | 'waiting_night' | 'no_value' | 'too_high' | 'unreachable'
  value: number | null
  day: string
}

export type Range = 'days' | 'weeks' | 'months'

/** The dates that one bar stands for. */
export type Bucket = { from: string; to: string; label: string; title: string }

export const shortDate = dateFormat({ day: 'numeric', month: 'short' })
export const dayName = dateFormat({ weekday: 'long', day: 'numeric', month: 'long' })
export const longDate = dateFormat({ day: 'numeric', month: 'short', year: 'numeric' })
const dayTitle = dateFormat({ weekday: 'short', day: 'numeric', month: 'short' })
/** With the year unless it is the one of today, for dates that can be long ago. */
export const dateIn = (date: string, today: string) => (date.slice(0, 4) === today.slice(0, 4) ? shortDate(date) : longDate(date))
export const monthName = dateFormat({ month: 'short' })
export const monthTitle = dateFormat({ month: 'long', year: 'numeric' })

/** 0 for Monday to 6 for Sunday. */
export const weekday = (date: string) => (new Date(`${date}T12:00:00Z`).getUTCDay() + 6) % 7

/** The last 30 days, the last 12 weeks from Monday to Sunday, or the months of this year so far. */
export function buckets(range: Range, today: string): Bucket[] {
  if (range === 'days') {
    return Array.from({ length: 30 }, (_, i) => {
      const date = addDays(today, i - 29)
      return { from: date, to: date, label: shortDate(date), title: dayTitle(date) }
    })
  }
  if (range === 'weeks') {
    const monday = addDays(today, -weekday(today))
    return Array.from({ length: 12 }, (_, i) => {
      const from = addDays(monday, (i - 11) * 7)
      const to = addDays(from, 6)
      return { from, to, label: shortDate(from), title: `${shortDate(from)} – ${shortDate(to)}` }
    })
  }
  const year = today.slice(0, 4)
  return Array.from({ length: Number(today.slice(5, 7)) }, (_, i) => {
    const month = `${year}-${String(i + 1).padStart(2, '0')}`
    return {
      from: `${month}-01`,
      to: `${month}-31`, // compared as text, so it also ends shorter months
      label: monthName(`${month}-01`),
      title: monthTitle(`${month}-01`),
    }
  })
}

export type How = 'sum' | 'average' | 'nights'
export type Total = { value: number | null; count: number }

/**
 * Adds up or averages the recorded days of a bucket; null without any. An average of
 * days leaves out the unfinished today, unless there is nothing else. An average of
 * nights keeps it, because the night to today is over.
 */
export function summarise(
  bucket: Bucket,
  days: ProgressDay[],
  value: (day: ProgressDay) => number | null,
  how: How,
  today: string,
): Total {
  let recorded = days.filter((d) => d.date >= bucket.from && d.date <= bucket.to && value(d) !== null)
  if (how === 'average' && recorded.length > 1) recorded = recorded.filter((d) => d.date !== today)
  if (recorded.length === 0) return { value: null, count: 0 }
  const sum = recorded.reduce((a, d) => a + value(d)!, 0)
  return { value: how === 'sum' ? sum : sum / recorded.length, count: recorded.length }
}

/** Round axis values from 0 to at least max. `whole` is for what cannot be halved, such as repetitions. */
export function ticks(max: number, kind: 'number' | 'whole' | 'seconds' | 'minutes' = 'number'): number[] {
  if (!(max > 0)) return [0]
  const steps =
    kind === 'number' || kind === 'whole'
      ? [1, 2, 5].map((n) => n * 10 ** Math.floor(Math.log10(max / 3))).concat(10 ** Math.ceil(Math.log10(max / 3)))
      : [15, 30, 60, 120, 180, 300, 600, 900, 1200, 1800, 3600, 7200, 14400, 36000]
  const step = steps.find((s) => max / s <= 4 && (kind !== 'whole' || s >= 1)) ?? Math.ceil(max / 4)
  return Array.from({ length: Math.ceil(max / step) + 1 }, (_, i) => i * step)
}

/** Whole per cent, rounded down, so that 100 is only shown once it is reached. */
export const percent = (done: number, target: number) =>
  done >= target ? 100 : Math.min(99, Math.floor((done * 100) / target)) // 29 / 100 * 100 is less than 29

/** "today", "yesterday" or "on 18 Dec". */
export const when = (date: string, today: string) =>
  date === today ? 'today' : date === addDays(today, -1) ? 'yesterday' : `on ${shortDate(date)}`

export const whole = (n: number) => Math.round(n).toLocaleString('en-GB')
export const compact = (n: number) =>
  n >= 1_000_000 ? `${+(n / 1_000_000).toFixed(1)}M` : n >= 10_000 ? `${+(n / 1000).toFixed(1)}K` : n.toLocaleString('en-GB')
export const hours = (min: number) => `${Math.floor(Math.round(min) / 60)} h ${Math.round(min) % 60} min`
export const amount = (n: number, x: Measure) => formatTotal(Math.round(n), x)
export const plural = (n: number, word: string) => `${n.toLocaleString('en-GB')} ${word}${n === 1 ? '' : 's'}`
