/**
 * How distances and weights are shown and typed. Everything is saved in metres, grams
 * and millimetres, whatever is chosen here, so switching changes no record.
 *
 * The choice belongs to the person who uses this login or phone, whoever's profile is
 * shown. App.svelte sets it. Text made with these functions follows a switch at once.
 */
export type Units = { distance: 'km' | 'mi'; weight: 'kg' | 'lb' }
export const units = $state<Units>({ distance: 'km', weight: 'kg' })

/** What one shown unit is in saved units: metres, grams, millimetres or tenths of a per cent. */
const factors = { km: 1000, mi: 1609.344, kg: 1000, lb: 453.59237, cm: 10, in: 25.4, '%': 10 }
export type ShownUnit = keyof typeof factors

/** Whoever weighs in pounds measures the waist in inches. */
export const lengthUnit = () => (units.weight === 'lb' ? 'in' : 'cm')
/** For headings: "Kilometres" becomes "Miles". */
export const distanceWord = () => (units.distance === 'mi' ? 'miles' : 'kilometres')
export const factorOf = (unit: ShownUnit) => factors[unit]

type Digits = 0 | 1 | 2 | 3
/** One for each number of decimals, made once because building them is slow. */
const formats = [0, 1, 2, 3].map((digits) => new Intl.NumberFormat('en-GB', { maximumFractionDigits: digits }))
export const decimals = (n: number, digits: Digits) => formats[digits].format(n)

/** Metres as a number in the chosen unit, for graphs. */
export const inDistance = (metres: number) => metres / factors[units.distance]
/** Metres without the unit, such as "12.5". */
export const distanceNumber = (metres: number, digits: Digits = 1) => decimals(inDistance(metres), digits)
/** Metres as "12.5 km" or "7.8 mi". */
export const distance = (metres: number, digits: Digits = 1) => `${distanceNumber(metres, digits)} ${units.distance}`

/** Grams as "62.5 kg" or "137.79 lb". Large amounts have no decimals. */
export function weight(grams: number): string {
  const n = grams / factors[units.weight]
  return `${decimals(n, n < 1000 ? 2 : 0)} ${units.weight}`
}

/**
 * A typed number as whole metres, grams or millimetres.
 *
 * Miles and pounds never come out even. Amounts that are added up are rounded up and
 * targets down, so that ten times 1 mile reaches a goal of 10 miles.
 */
export function toSaved(n: number, unit: ShownUnit, use: 'amount' | 'target' | 'single' = 'amount'): number {
  const exact = n * factors[unit]
  if (use === 'single' || Number.isInteger(factors[unit])) return Math.round(exact)
  return use === 'amount' ? Math.ceil(exact - 1e-6) : Math.floor(exact + 1e-6)
}

/**
 * A saved value for a field: the shortest number that is saved as the same value, so
 * what was typed reads back the same. A value typed in the other unit has none and is
 * rounded, so a form must not save a field that nobody changed.
 */
export function toField(saved: number, unit: ShownUnit, use: 'amount' | 'target' | 'single' = 'amount', digits = 2): string {
  const n = saved / factors[unit]
  const candidates = [0, 1, 2, 3].map((d) => Number(n.toFixed(d)))
  // Tape measures have quarter inches, and a millimetre is too coarse to tell 34.25 from 34.24.
  if (unit === 'in') candidates.splice(2, 0, Math.round(n * 4) / 4)
  const short = candidates.find((c) => toSaved(c, unit, use) === saved)
  if (short !== undefined) return String(short)
  return String(Number(n.toFixed(digits)))
}
