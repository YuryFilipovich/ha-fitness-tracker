import { expect, test } from 'vitest'
import { formatScore, soFar, standings, together, verdict, type Challenge, type Member } from './household'

const members: Member[] = [
  { id: 1, name: 'Anna', colour: '#fff' },
  { id: 2, name: 'Ben', colour: '#fff' },
  { id: 3, name: 'Cleo', colour: '#fff' },
]
const challenge = (scores: (number | null)[], more: Partial<Challenge> = {}): Challenge => ({
  id: 1, name: 'x', mode: 'versus', measure: 'steps', target: null, from: '2027-03-01', to: '2027-03-07',
  state: 'running', created_by: 1,
  people: scores.map((s, i) => ({ person_id: i + 1, status: 'accepted', course: s === null ? null : [0, s] })),
  ...more,
})

test('the leader is named with the lead', () => {
  expect(verdict(challenge([5000, 6200]), members)).toBe('Ben leads by 1,200 steps')
  expect(verdict(challenge([5000, 6200], { state: 'finished' }), members)).toBe('Ben won by 1,200 steps')
  expect(verdict(challenge([3, 4], { measure: 'exercise_days' }), members)).toBe('Ben leads by 1 day')
})

test('scores that look the same are level', () => {
  expect(verdict(challenge([104.4, 103.6, 90], { measure: 'usual' }), members)).toBe('Anna and Ben are level')
  expect(verdict(challenge([10.04, 10.01], { measure: 'run_km', state: 'finished' }), members)).toBe('A draw between Anna and Ben')
})

test('invited people and people without a score do not count', () => {
  const c = challenge([null, 6200, 9000])
  c.people[2].status = 'invited'
  expect(standings(c, members).map((s) => s.member.name)).toEqual(['Ben'])
  expect(verdict(c, members)).toBe('Waiting for a second score.')
})

test('a shared target adds everyone up', () => {
  const shared = { mode: 'together' as const, target: 10000 }
  expect(verdict(challenge([5000, 4000], shared), members)).toBe('1,000 steps to go')
  expect(verdict(challenge([5000, 5000], shared), members)).toBe('Target reached together!')
  expect(verdict(challenge([5000, 4000], { ...shared, state: 'finished' }), members)).toBe('Not reached this time, 1,000 steps short.')
})

test('shared running is exact to the metre', () => {
  const shared = { mode: 'together' as const, measure: 'run_km' as const, target: 0.8 }
  const c = challenge([0.4, 0.3, 0.1], shared) // 0.8 only without rounding errors
  expect(0.4 + 0.3 + 0.1).toBeLessThan(0.8)
  expect(together(standings(c, members), 'run_km')).toBe(0.8)
  expect(verdict(c, members)).toBe('Target reached together!')
  const nearly = challenge([99.96], { ...shared, target: 100 })
  expect(verdict(nearly, members)).toBe('0.1 km to go')
  expect(soFar(99.96, 100, 'run_km')).toBe('99.9 km')
  expect(soFar(100, 100, 'run_km')).toBe('100 km')
  expect(verdict(challenge([9.9], { ...shared, target: 10 }), members)).toBe('0.1 km to go')
})

test('scores are only announced if they can come', () => {
  const usual = (a: number[] | null, b: number[] | null) => {
    const c = challenge([1, 1], { measure: 'usual' })
    c.people[0].course = a
    c.people[1].course = b
    return verdict(c, members)
  }
  expect(usual([], [])).toBe('The first scores appear tomorrow.')
  expect(usual(null, null)).toBe('There are not enough scores to compare.')
  expect(usual([90], null)).toBe('There are not enough scores to compare.')
  const alone = challenge([5000, 6000])
  alone.people[1].status = 'invited'
  expect(verdict(alone, members)).toBe('Waiting for a second score.')
})

test('scores are written in their own unit', () => {
  expect(formatScore(108.4, 'usual')).toBe('108%')
  expect(formatScore(12.34, 'run_km')).toBe('12.3 km')
  expect(formatScore(1, 'active_days')).toBe('1 day')
})
