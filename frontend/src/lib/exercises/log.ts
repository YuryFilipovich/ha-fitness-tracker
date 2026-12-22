export type Unit = 'reps' | 'seconds'

/** What was done of one exercise on one day: sets or one total, never both. */
export interface Log {
  sets: number[]
  total: number | null
}

export interface DayExercise {
  id: number
  slug: string
  name: string
  unit: Unit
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

export const sameLog = (a: Log, b: Log) =>
  a.total === b.total && a.sets.length === b.sets.length && a.sets.every((n, i) => n === b.sets[i])

export const sum = (log: Log) => log.total ?? log.sets.reduce((a, b) => a + b, 0)

/** 34, or 1:30 for seconds. */
export function formatAmount(amount: number, unit: Unit): string {
  if (unit === 'reps') return String(amount)
  return `${Math.floor(amount / 60)}:${String(amount % 60).padStart(2, '0')}`
}

/** The sets one by one, such as "12 · 12 · 10", or the total. */
export function describe(log: Log, unit: Unit): string {
  const amounts = log.total === null ? log.sets : [log.total]
  return amounts.map((n) => formatAmount(n, unit)).join(' · ')
}

/** Moves a calendar date. Noon UTC keeps clock changes out of it. */
export function addDays(date: string, days: number): string {
  const d = new Date(`${date}T12:00:00Z`)
  d.setUTCDate(d.getUTCDate() + days)
  return d.toISOString().slice(0, 10)
}

export function formatDate(date: string): string {
  return new Date(`${date}T12:00:00Z`).toLocaleDateString('en-GB', {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    timeZone: 'UTC',
  })
}
