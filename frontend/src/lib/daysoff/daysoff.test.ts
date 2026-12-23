import { expect, test } from 'vitest'
import { datesBetween, mostDays, periods } from './daysoff'

test('days in a row for one reason are one period, newest first', () => {
  expect(
    periods([
      { date: '2027-02-27', reason: 'sick' },
      { date: '2027-02-28', reason: 'sick' },
      { date: '2027-03-01', reason: 'sick' },
      { date: '2027-03-02', reason: 'rest' },
      { date: '2027-03-04', reason: 'rest' },
    ]),
  ).toEqual([
    { from: '2027-03-04', to: '2027-03-04', days: 1, reason: 'rest' },
    { from: '2027-03-02', to: '2027-03-02', days: 1, reason: 'rest' },
    { from: '2027-02-27', to: '2027-03-01', days: 3, reason: 'sick' },
  ])
})

test('dates across a clock change and a new year', () => {
  expect(datesBetween('2027-03-27', '2027-03-29')).toEqual(['2027-03-27', '2027-03-28', '2027-03-29'])
  expect(datesBetween('2027-12-31', '2028-01-01')).toHaveLength(2)
  expect(datesBetween('2027-03-02', '2027-03-01')).toEqual([])
  expect(datesBetween('2000-01-01', '2027-01-01')).toHaveLength(mostDays + 1)
})
