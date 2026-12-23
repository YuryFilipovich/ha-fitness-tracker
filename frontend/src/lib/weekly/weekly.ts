import type { Best } from '../progress'
import type { Measure } from '../exercises/log'

/** The settings of the weekly summary and which weeks there are. */
export type Weekly = {
  on: boolean
  /** Time on Sunday, HH:MM. */
  ready_at: string
  /** Monday of the newest summary, or '' while there is none. */
  ready: string
  /** Monday of the oldest summary. */
  first: string
  /** The newest one was opened. */
  seen: boolean
}

export type Week = {
  from: string
  to: string
  /** Up to today. */
  days: { date: string; steps: number | null; target_met: boolean; active: boolean; off: boolean }[]
  steps: number | null
  /** Per cent, against the same days of the week before. */
  steps_change: number | null
  distance_km: number | null
  sleep_min: number | null
  best_day: Best | null
  active_days: number
  target_days: number | null
  exercise_days: number
  exercises: (Measure & { name: string; total: number; days: number })[]
  goals: (Measure & { slug: string; name: string; target: number; done: number })[]
  runs: number
  run_m: number
  streak: number
}

export const isEmpty = (w: Week) =>
  w.steps === null && w.distance_km === null && w.sleep_min === null && w.exercise_days === 0

/** One sentence about the week, the best thing first. */
export function headline(w: Week): string {
  if (isEmpty(w)) return 'Nothing was recorded this week.'
  if (w.active_days === 7) return 'Every day was active. A full week!'
  if (w.goals.length && w.goals.every((g) => g.done >= g.target)) return 'You reached all your weekly goals.'
  if (w.steps_change !== null && w.steps_change >= 10) return 'You moved clearly more than the week before.'
  if (w.active_days >= 4) return `You were active on ${w.active_days} days.`
  if (w.streak >= 2) return `Your streak stands at ${w.streak} days.`
  return 'A quiet week. The next one starts on Monday.'
}
