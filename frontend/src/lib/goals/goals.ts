import { formatTotal, type Measure } from '../exercises/log'
import { typedNumber, typedWhole } from '../key'

/** A weekly goal of one exercise. Amounts are in the stored unit, as in a log. */
export type WeeklyGoal = Measure & { exercise_id: number; slug: string; name: string; target: number; done: number }
export type WeeklyGoals = { on: boolean; from: string; date: string; goals: WeeklyGoal[] }

/** How a goal is typed: minutes for time, kilometres for long distances, kilograms lifted for weights. */
export const typed: Record<Measure['unit'], { factor: number; name: string }> = {
  reps: { factor: 1, name: 'reps' },
  seconds: { factor: 60, name: 'minutes' },
  metres: { factor: 1, name: 'metres' },
  kilometres: { factor: 1000, name: 'km' },
  weight: { factor: 1000, name: 'kg lifted' },
}

export const unitName = (x: Measure) => (x.unit === 'reps' && x.count_name ? x.count_name : typed[x.unit].name)

export const toField = (target: number, x: Measure) => String(+(target / typed[x.unit].factor).toFixed(3))

/** The stored amount, null for an empty field, or NaN. */
export function fromField(text: string, x: Measure): number | null {
  const n = x.unit === 'kilometres' || x.unit === 'seconds' ? typedNumber(text) : typedWhole(text)
  if (n === null) return null
  const amount = Math.round(n * typed[x.unit].factor)
  return amount > 0 ? amount : NaN
}

/** What a ring says below its name, such as "80 to go". */
export function remaining(g: WeeklyGoal): string {
  const left = g.target - g.done
  if (left > 0) return `${formatTotal(left, g)} to go`
  return left < 0 ? `${formatTotal(-left, g)} more than planned` : 'Reached'
}
