import { expect, test } from 'vitest'
import { buckets, compact, summarise, ticks, weekday, type ProgressDay } from './progress'

const day = (date: string, steps: number | null): ProgressDay => ({
  date, steps, distance_km: null, sleep_min: null, target_met: false, exercised: false, off: false,
})
const steps = (d: ProgressDay) => d.steps

test('weeks run from Monday to Sunday and end with this week', () => {
  const weeks = buckets('weeks', '2027-01-03') // a Sunday
  expect(weekday('2027-01-03')).toBe(6)
  expect(weeks).toHaveLength(12)
  expect(weeks[11]).toMatchObject({ from: '2026-12-28', to: '2027-01-03' })
  expect(weeks[0].from).toBe('2026-10-12')
  expect(buckets('weeks', '2027-01-04')[11].from).toBe('2027-01-04')
})

test('a week matches a hand count', () => {
  const week = buckets('weeks', '2027-03-04')[11] // Monday 1 March
  const days = [
    day('2027-02-28', 9_999), day('2027-03-01', 10_000), day('2027-03-02', null),
    day('2027-03-03', 13_000), day('2027-03-04', 100), // today
  ]
  expect(summarise(week, days, steps, 'sum', '2027-03-04')).toEqual({ value: 23_100, count: 3 })
  expect(summarise(week, days, steps, 'average', '2027-03-04')).toEqual({ value: 11_500, count: 2 })
  expect(summarise(week, days.slice(4), steps, 'average', '2027-03-04')).toEqual({ value: 100, count: 1 })
  expect(summarise(week, [], steps, 'sum', '2027-03-04')).toEqual({ value: null, count: 0 })
})

test('months stop at the current one and include their last day', () => {
  const months = buckets('months', '2027-02-10')
  expect(months.map((m) => m.label)).toEqual(['Jan', 'Feb'])
  expect(summarise(months[0], [day('2027-01-31', 5), day('2027-02-01', 7)], steps, 'sum', '2027-02-10').value).toBe(5)
})

test('axis values are round and reach the highest bar', () => {
  expect(ticks(17_300)).toEqual([0, 5_000, 10_000, 15_000, 20_000])
  expect(ticks(200, 'seconds')).toEqual([0, 60, 120, 180, 240])
  expect(ticks(0)).toEqual([0])
  for (const max of [1, 3, 7, 42, 99, 101, 999, 12_345, 5_000_000]) {
    const t = ticks(max)
    expect(t.at(-1)).toBeGreaterThanOrEqual(max)
    expect(t.length).toBeLessThanOrEqual(5)
  }
  expect(compact(9_500)).toBe('9,500')
  expect(compact(12_500)).toBe('12.5K')
})
