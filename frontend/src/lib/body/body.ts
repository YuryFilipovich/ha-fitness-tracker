import { addDays } from '../exercises/log'
import { factorOf, lengthUnit, toSaved, units, type ShownUnit } from '../units.svelte'
import { typedNumber } from '../key'

export type Entry = { date: string; weight_g: number | null; waist_mm: number | null }
export type Body = { on: boolean; today: string; saved: number; entries: Entry[] }

export type Measure = 'weight_g' | 'waist_mm'
/** What can be measured, in the chosen units. The limits lie within those of the server. */
export const kinds = (): { id: Measure; name: string; unit: ShownUnit; factor: number; from: number; to: number }[] => [
  { id: 'weight_g', name: 'Weight', unit: units.weight, factor: factorOf(units.weight), ...(units.weight === 'lb' ? { from: 45, to: 880 } : { from: 20, to: 400 }) },
  { id: 'waist_mm', name: 'Waist', unit: lengthUnit(), factor: factorOf(lengthUnit()), ...(lengthUnit() === 'in' ? { from: 12, to: 98 } : { from: 30, to: 250 }) },
]
export type Kind = ReturnType<typeof kinds>[number]

const oneDecimal = new Intl.NumberFormat('en-GB', { minimumFractionDigits: 1, maximumFractionDigits: 1 })
export const format = (stored: number, kind: Kind) => `${oneDecimal.format(stored / kind.factor)} ${kind.unit}`

/** The stored value of a field, null if it is empty, or a sentence about what is wrong. */
export function fromField(text: string, kind: Kind): number | null | string {
  const n = typedNumber(text)
  if (n === null) return null
  return n >= kind.from && n <= kind.to ? toSaved(n, kind.unit, 'single') : `${kind.name} must be from ${kind.from} to ${kind.to} ${kind.unit}.`
}

export type Point = { date: string; value: number; trend: number }

/**
 * The values with their trend: the average of the seven days up to each one. A single
 * morning can be a kilogram off, so the trend is what tells a change.
 */
export function points(entries: Entry[], kind: Measure): Point[] {
  const own = entries.flatMap((e) => (e[kind] === null ? [] : [{ date: e.date, value: e[kind] }]))
  let first = 0
  let sum = 0
  return own.map((p, i) => {
    sum += p.value
    const from = addDays(p.date, -6)
    while (own[first].date < from) sum -= own[first++].value
    return { ...p, trend: sum / (i - first + 1) }
  })
}

/** How far the trend moved over about so many days, or null without an entry that old. */
export function change(list: Point[], days: number): { by: number; since: string } | null {
  const last = list.at(-1)
  if (!last) return null
  const before = list.findLast((p) => p.date <= addDays(last.date, -days))
  return before ? { by: last.trend - before.trend, since: before.date } : null
}

/** Three to five round lines that enclose the values. Unlike bars, a line need not start at 0. */
export function levels(low: number, high: number, unit: number): number[] {
  const room = Math.max(high - low, unit)
  const step = [0.5, 1, 2, 5, 10, 20, 50, 100, 200, 500].map((n) => n * unit).find((s) => room / s <= 3)!
  const from = Math.floor(low / step)
  const to = Math.max(Math.ceil(high / step), from + 1)
  return Array.from({ length: to - from + 1 }, (_, i) => (from + i) * step)
}
