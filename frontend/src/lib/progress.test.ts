import { expect, test } from 'vitest'
import { buckets, compact, dateIn, percent, summarise, ticks, weekday, type ProgressDay } from './progress'

const day = (date: string, steps: number | null): ProgressDay => ({
  date, steps, distance_km: null, sleep_min: null, step_target: 0, target_met: false, exercised: false, off: false,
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

test('an average of nights includes the one that ended today', () => {
  const week = buckets('weeks', '2027-03-04')[11]
  const nights = [420, 440, 460, 480].map((n, i) => ({ ...day(`2027-03-0${i + 1}`, null), sleep_min: n }))
  expect(summarise(week, nights, (d) => d.sleep_min, 'nights', '2027-03-04')).toEqual({ value: 450, count: 4 })
})

test('per cent are exact and never 100 too early', () => {
  for (let target = 1; target <= 400; target++) {
    for (let done = 0; done < target; done++) {
      const p = percent(done, target)
      if (p * target > done * 100 || (p + 1) * target <= done * 100) throw new Error(`${done} of ${target} is not ${p}%`)
    }
  }
  expect([percent(29, 100), percent(999_999, 1_000_000), percent(5, 5), percent(9, 5)]).toEqual([29, 99, 100, 100])
})

test('months stop at the current one and include their last day', () => {
  const months = buckets('months', '2027-02-10')
  expect(months.map((m) => m.label)).toEqual(['Jan', 'Feb'])
  expect(summarise(months[0], [day('2027-01-31', 5), day('2027-02-01', 7)], steps, 'sum', '2027-02-10').value).toBe(5)
})

test('dates of another year say so', () => {
  expect(dateIn('2027-01-02', '2027-01-05')).toBe('2 Jan')
  expect(dateIn('2026-12-30', '2027-01-05')).toBe('30 Dec 2026')
})

test('axis values are round and reach the highest bar', () => {
  expect(ticks(17_300)).toEqual([0, 5_000, 10_000, 15_000, 20_000])
  expect(ticks(200, 'seconds')).toEqual([0, 60, 120, 180, 240])
  expect(ticks(0)).toEqual([0])
  // Half a repetition would be written as a second 1.
  expect([1, 2, 5].map((n) => ticks(n, 'whole'))).toEqual([[0, 1], [0, 1, 2], [0, 2, 4, 6]])
  for (const max of [1, 3, 7, 42, 99, 101, 999, 12_345, 5_000_000]) {
    const t = ticks(max)
    expect(t.at(-1)).toBeGreaterThanOrEqual(max)
    expect(t.length).toBeLessThanOrEqual(5)
  }
  expect(compact(9_500)).toBe('9,500')
  expect(compact(12_500)).toBe('12.5K')
})
