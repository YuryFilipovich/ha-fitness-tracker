import { expect, test } from 'vitest'
import { change, fromField, kinds, levels, points, type Entry } from './body'

const entry = (date: string, weight_g: number | null): Entry => ({ date, weight_g, waist_mm: null, fat_permille: null, weight_auto: false, fat_auto: false })

test('the trend averages the seven days up to each value', () => {
  const list = points([entry('2027-03-01', 80_000), entry('2027-03-02', null), entry('2027-03-07', 82_000), entry('2027-03-08', 81_000), entry('2027-04-08', 70_000)], 'weight_g')
  expect(list.map((p) => p.trend)).toEqual([80_000, 81_000, 81_500, 70_000])
  expect(change(list, 30)).toEqual({ by: -11_500, since: '2027-03-08' })
  expect(change(list, 60)).toBeNull()
  expect(change([], 30)).toBeNull()
})

test('typed values are checked before they are sent', () => {
  const [weight, fat, waist] = kinds()
  expect(fromField('80,4', weight)).toBe(80_400)
  expect(fromField('91.3', waist)).toBe(913)
  expect(fromField('18,5', fat)).toBe(185)
  expect(fromField('99', fat)).toBe('Body fat must be from 2 to 75%.')
  expect(fromField(' ', weight)).toBeNull()
  expect(fromField('8', weight)).toBe('Weight must be from 20 to 400 kg.')
  expect(fromField('x', waist)).toBe('Waist must be from 30 to 250 cm.')
})

test('levels enclose the values', () => {
  for (const [low, high] of [[80_000, 80_000], [79_900, 81_300], [70_100, 95_000], [20_000, 400_000]]) {
    const l = levels(low, high, 1000)
    expect(l[0]).toBeLessThanOrEqual(low)
    expect(l.at(-1)).toBeGreaterThanOrEqual(high)
    expect(l.length).toBeGreaterThan(1)
    expect(l.length).toBeLessThan(7)
  }
})

test('levels in pounds enclose the widest range', () => {
  const l = levels(20_000, 400_000, 453.59237)
  expect(l[0]).toBeLessThanOrEqual(20_000)
  expect(l.at(-1)).toBeGreaterThanOrEqual(400_000)
})
