import { afterEach, expect, test } from 'vitest'
import { distance, toField, toSaved, units, weight, type ShownUnit } from './units.svelte'

afterEach(() => Object.assign(units, { distance: 'km', weight: 'kg' }))

test('shows saved values in the chosen unit', () => {
  expect([distance(21_097), distance(5000, 2), weight(62_500), weight(1_240_500)]).toEqual(['21.1 km', '5 km', '62.5 kg', '1,241 kg'])
  Object.assign(units, { distance: 'mi', weight: 'lb' })
  expect([distance(21_097), distance(5000, 2), weight(62_500), weight(1_240_500)]).toEqual(['13.1 mi', '3.11 mi', '137.79 lb', '2,735 lb'])
})

test('every typed number reads back the same', () => {
  const typed: [ShownUnit, number, number][] = [
    ['km', 0.001, 42], ['mi', 0.01, 300], ['kg', 0.01, 400], ['lb', 0.01, 1000], ['cm', 0.1, 250], ['in', 0.1, 99], ['in', 0.25, 99],
  ]
  for (const [unit, step, to] of typed) {
    // Waists are never added up.
    for (const use of unit === 'in' || unit === 'cm' ? (['single'] as const) : (['amount', 'target', 'single'] as const)) {
      for (let i = Math.ceil((unit === 'in' ? 12 : step) / step); i * step <= to; i++) {
        const n = Number((i * step).toFixed(3))
        if (toField(toSaved(n, unit, use), unit, use) !== String(n)) throw new Error(`${n} ${unit}, ${use}`)
      }
    }
  }
})

test('amounts in miles and pounds add up to a goal', () => {
  for (const unit of ['mi', 'lb'] as const) {
    for (const [n, times] of [[1, 10], [0.25, 40], [3.1, 5], [135, 8]]) {
      expect(toSaved(n, unit) * times).toBeGreaterThanOrEqual(toSaved(n * times, unit, 'target'))
    }
  }
})
