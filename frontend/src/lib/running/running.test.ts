import { expect, test } from 'vitest'
import { typedNumber } from '../key'
import {
  biggestWeek, clockTime, daysBetween, estimate, fastest, longest, longestYet, mainRace, paceOf, paceTrend, resultOf, type Run,
} from './running'

let id = 0
const run = (date: string, km: number, minutes: number): Run => ({
  id: ++id, date, distance_m: km * 1000, seconds: minutes * 60, pulse: null, note: '',
})

test('times are written as on a watch', () => {
  expect(clockTime(59)).toBe('0:59')
  expect(clockTime(2885)).toBe('48:05')
  expect(clockTime(3600)).toBe('1:00:00')
  expect(clockTime(7391)).toBe('2:03:11')
  expect(clockTime(3599.7)).toBe('1:00:00')
})

test('a comma is a decimal point', () => {
  expect(typedNumber('7,5')).toBe(7.5)
  expect(typedNumber('7.')).toBe(7)
  expect(typedNumber(' ')).toBeNull()
  expect(typedNumber('7:5')).toBeNaN()
  expect(typedNumber('.')).toBeNaN()
})

test('the countdown counts calendar days, also across the clock change', () => {
  expect(daysBetween('2027-03-02', '2027-09-26')).toBe(208) // the example in the specification
  expect(daysBetween('2027-03-27', '2027-03-29')).toBe(2)
})

test('records', () => {
  const a = run('2027-03-01', 5, 30)
  const b = run('2027-03-07', 7, 42)
  const c = run('2027-03-08', 7, 35)
  const d = run('2027-03-10', 3, 12)
  const runs = [d, c, b, a]
  expect(longest(runs)).toBe(b)
  expect(longest([])).toBeNull()
  expect(fastest(runs, 5000)).toBe(c)
  expect(paceOf(c)).toBe(300)
  expect([...longestYet(runs)]).toEqual([b.id])
  expect(biggestWeek(runs)).toEqual({ monday: '2027-03-01', metres: 12000 })
  expect(biggestWeek([])).toBeNull()
})

test('the estimate uses recent runs that are long enough', () => {
  const today = '2027-08-01'
  const ten = run('2027-07-20', 10, 50)
  expect(estimate([ten], 21098, today)!.seconds).toBeCloseTo(3000 * 2.1098 ** 1.06, 5)
  expect(estimate([ten], 10000, today)!.seconds).toBe(3000)
  expect(estimate([run('2027-07-20', 5, 20)], 21098, today)).toBeNull() // under a quarter
  expect(estimate([run('2027-04-01', 10, 40)], 21098, today)).toBeNull() // too long ago
})

test('races', () => {
  const half = { id: 1, name: 'Half', date: '2027-09-26', distance_m: 21098 }
  const next = { id: 2, name: 'Marathon', date: '2028-04-09', distance_m: 42195 }
  expect(mainRace([half, next], '2027-09-26')).toBe(half)
  expect(mainRace([half, next], '2027-09-27')).toBe(next)
  expect(mainRace([half, next], '2029-01-01')).toBe(next)
  expect(mainRace([], '2029-01-01')).toBeNull()
  const warmUp = run('2027-09-26', 2, 14)
  const race = run('2027-09-26', 21, 120)
  expect(resultOf(half, [race, warmUp])).toBe(race)
  expect(resultOf(half, [warmUp])).toBeNull()
})

test('the pace trend weights five runs by distance', () => {
  const runs = [run('2027-03-03', 10, 50), run('2027-03-01', 5, 30)]
  const trend = paceTrend(runs)
  expect(trend.map((t) => t.run.date)).toEqual(['2027-03-01', '2027-03-03'])
  expect(trend[1].average).toBe(320) // 80 min for 15 km
})
