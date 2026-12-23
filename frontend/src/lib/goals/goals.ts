import { formatTotal, shownUnit, type Measure } from '../exercises/log'
import { toField as shownField, toSaved, units } from '../units.svelte'
import { typedNumber, typedWhole } from '../key'

/** A weekly goal of one exercise. Amounts are in the stored unit, as in a log. */
export type WeeklyGoal = Measure & { exercise_id: number; slug: string; name: string; target: number; done: number }
export type WeeklyGoals = { on: boolean; from: string; date: string; goals: WeeklyGoal[] }

/** How a goal is typed: minutes for time, km or miles for long distances, kg or lb lifted for weights. */
export function unitName(x: Measure): string {
  switch (x.unit) {
    case 'reps':
      return x.count_name || 'reps'
    case 'seconds':
      return 'minutes'
    case 'metres':
      return 'metres'
    case 'kilometres':
      return units.distance
    case 'weight':
      return `${units.weight} lifted`
  }
}

export function toField(target: number, x: Measure): string {
  const shown = shownUnit(x.unit)
  if (shown) return shownField(target, shown, 'target', x.unit === 'weight' ? 0 : 2)
  return String(+(x.unit === 'seconds' ? target / 60 : target).toFixed(3))
}

/** The stored amount, null for an empty field, or NaN. */
export function fromField(text: string, x: Measure): number | null {
  const n = x.unit === 'kilometres' || x.unit === 'seconds' ? typedNumber(text) : typedWhole(text)
  if (n === null) return null
  const shown = shownUnit(x.unit)
  const amount = shown ? toSaved(n, shown, 'target') : Math.round(x.unit === 'seconds' ? n * 60 : n)
  return amount > 0 ? amount : NaN
}

/** What a ring says below its name, such as "80 to go". */
export function remaining(g: WeeklyGoal): string {
  const left = g.target - g.done
  if (left > 0) return `${formatTotal(left, g)} to go`
  return left < 0 ? `${formatTotal(-left, g)} more than planned` : 'Reached'
}
