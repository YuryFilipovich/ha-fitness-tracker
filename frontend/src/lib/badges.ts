import { compact, plural, whole } from './progress'
import { distance, distanceNumber, units } from './units.svelte'

export type Badge = { id: string; value: number; steps: { at: number; date: string | null }[] }

const time = (s: number) => {
  const minutes = Math.floor(s / 60)
  if (minutes < 60) return `${minutes} min`
  return minutes % 60 ? `${Math.floor(minutes / 60)} h ${minutes % 60} min` : plural(minutes / 60, 'hour')
}
const steps = (n: number) => (n >= 1_000_000 ? `${+(n / 1_000_000).toFixed(2)} million` : whole(n))
const run = (m: number) => (m === 21097 ? 'Half marathon' : m === 42195 ? 'Marathon' : distance(m))

type Look = {
  name: string
  icon: 'steps' | 'up' | 'flame' | 'dumbbell' | 'repeat' | 'timer' | 'running' | 'flag'
  colour: string
  /** A milestone in words. */
  long: (n: number) => string
  /** The short text inside the medal. */
  short: (n: number) => string
}

const hour = (s: number) => (s < 3600 ? `${s / 60}m` : `${s / 3600}h`)

export const looks: Record<string, Look> = {
  steps_total: { name: 'Steps in total', icon: 'steps', colour: 'var(--steps)', long: steps, short: compact },
  steps_day: { name: 'Steps in one day', icon: 'up', colour: 'var(--steps)', long: whole, short: compact },
  streak: { name: 'Active days in a row', icon: 'flame', colour: 'var(--steps)', long: (n) => plural(n, 'day'), short: String },
  exercise_days: { name: 'Exercise days', icon: 'dumbbell', colour: 'var(--exercise)', long: (n) => plural(n, 'day'), short: String },
  reps_total: { name: 'Repetitions', icon: 'repeat', colour: 'var(--exercise)', long: whole, short: compact },
  hold_total: { name: 'Time held', icon: 'timer', colour: 'var(--exercise)', long: time, short: hour },
  run_total: {
    // Read each time, so that it follows the units.
    get name() {
      return units.distance === 'mi' ? 'Miles run' : 'Kilometres run'
    },
    icon: 'running', colour: 'var(--run)', long: run, short: (m) => distanceNumber(m, 0),
  },
  run_longest: { name: 'Longest run', icon: 'flag', colour: 'var(--run)', long: run, short: (m) => distanceNumber(m) },
}

/** The highest milestone reached, the one after it, and how far along the person is to that one. */
export function standing(b: Badge) {
  const next = b.steps.findIndex((s) => s.date === null)
  const reached = next < 0 ? b.steps.length : next
  return {
    reached,
    last: b.steps[reached - 1] ?? null,
    next: next < 0 ? null : b.steps[next],
    share: next < 0 ? 1 : Math.min(1, b.value / b.steps[next].at),
  }
}
