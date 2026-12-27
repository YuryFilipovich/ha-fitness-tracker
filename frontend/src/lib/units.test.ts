import { afterEach, expect, test } from 'vitest'
import { format as formatBody, fromField as bodyFrom, kinds } from './body/body'
import { describe, formatAmount } from './exercises/log'
import { fromField as goalFrom, toField as goalField, unitName as goalName } from './goals/goals'
import { formatScore } from './household/household'
import { clockTime, paceOf, type Run } from './running/running'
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

test('every screen follows the units', () => {
  const run: Run = { id: 1, date: '2027-03-01', distance_m: 16_094, seconds: 4800, pulse: null, note: '' }
  const cycling = { unit: 'kilometres', count_name: '' } as const
  const lifting = { unit: 'weight', count_name: '' } as const
  const shown = () => [
    formatAmount(run.distance_m, 'kilometres'),
    formatAmount(400, 'metres'), // a track stays a track
    describe({ sets: [8, 5], total: null, weights: [61_235, 60_000] }, 'weight'),
    clockTime(paceOf(run)),
    formatScore(16.094, 'run_km'),
    goalField(goalFrom('10', cycling)!, cycling) + goalName(cycling),
    goalField(goalFrom('10,000', lifting)!, lifting) + goalName(lifting),
    formatBody(80_000, kinds()[0]),
    formatBody(870, kinds()[2]),
    formatBody(185, kinds()[1]),
  ]
  expect(shown()).toEqual(['16.09 km', '400 m', '8 × 61.24 kg · 5 × 60 kg', '4:58', '16.1 km', '10km', '10000kg lifted', '80.0 kg', '87.0 cm', '18.5%'])
  Object.assign(units, { distance: 'mi', weight: 'lb' })
  expect(shown()).toEqual(['10 mi', '400 m', '8 × 135 lb · 5 × 132.28 lb', '8:00', '10 mi', '10mi', '10000lb lifted', '176.4 lb', '34.3 in', '18.5%'])
  // Units can be mixed, as in Britain.
  units.weight = 'kg'
  expect(shown().slice(0, 3)).toEqual(['10 mi', '400 m', '8 × 61.24 kg · 5 × 60 kg'])
})

test('body limits lie within those of the server', () => {
  for (const weightUnit of ['kg', 'lb'] as const) {
    units.weight = weightUnit
    const [weight, fat, waist] = kinds()
    expect(bodyFrom(String(weight.from), weight)).toBeGreaterThanOrEqual(20_000)
    expect(bodyFrom(String(weight.to), weight)).toBeLessThanOrEqual(400_000)
    expect(bodyFrom(String(waist.from), waist)).toBeGreaterThanOrEqual(300)
    expect(bodyFrom(String(waist.to), waist)).toBeLessThanOrEqual(2500)
    expect(bodyFrom(String(fat.from), fat)).toBeGreaterThanOrEqual(20)
    expect(bodyFrom(String(fat.to), fat)).toBeLessThanOrEqual(750)
  }
  expect(bodyFrom('900', kinds()[0])).toBe('Weight must be from 45 to 880 lb.')
})
