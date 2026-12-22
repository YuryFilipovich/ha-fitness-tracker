import { expect, test } from 'vitest'
import { fromField, remaining, toField, type WeeklyGoal } from './goals'

const x = (unit: WeeklyGoal['unit'], count_name = '') => ({ unit, count_name })

test('goals are typed in everyday units', () => {
  expect(fromField('1,200', x('reps'))).toBe(1200)
  expect(fromField('7.5', x('seconds'))).toBe(450)
  expect(fromField('42,5', x('kilometres'))).toBe(42_500)
  expect(fromField('2 000', x('weight'))).toBe(2_000_000)
  expect(fromField('', x('reps'))).toBeNull()
  for (const bad of ['0', 'many', '-5', '1.5']) expect(fromField(bad, x('reps'))).toBeNaN()
  for (const [n, m] of [[450, x('seconds')], [42_500, x('kilometres')], [2_000_000, x('weight')]] as const) {
    expect(fromField(toField(n, m), m)).toBe(n)
  }
})

test('what is left', () => {
  const g = { ...x('reps', 'laps'), exercise_id: 1, slug: '', name: '', target: 40, done: 10 }
  expect(remaining(g)).toBe('30 laps to go')
  expect(remaining({ ...g, done: 40 })).toBe('Reached')
  expect(remaining({ ...g, done: 45 })).toBe('5 laps more than planned')
})
