import { expect, test } from 'vitest'
import { headline, type Week } from './weekly'

const week = (more: Partial<Week>): Week => ({
  from: '2027-03-08', to: '2027-03-14', days: [], steps: 50_000, steps_change: null, distance_km: null, sleep_min: null,
  best_day: null, active_days: 2, target_days: null, exercise_days: 0, exercises: [], goals: [], runs: 0, run_m: 0, streak: 0, ...more,
})
const goal = { slug: 'a', name: 'A', unit: 'reps' as const, count_name: '', target: 10, done: 10 }

test('the headline picks what matters most', () => {
  expect(headline(week({ steps: null }))).toContain('Nothing')
  expect(headline(week({ active_days: 7, steps_change: 40 }))).toContain('full week')
  expect(headline(week({ goals: [goal] }))).toContain('all your weekly goals')
  expect(headline(week({ goals: [goal, { ...goal, done: 9 }], steps_change: 12 }))).toContain('more than the week before')
  expect(headline(week({ steps_change: -30, active_days: 5 }))).toBe('You were active on 5 days.')
  expect(headline(week({ streak: 2 }))).toContain('2 days')
  expect(headline(week({}))).toBe('A quiet week.')
})
