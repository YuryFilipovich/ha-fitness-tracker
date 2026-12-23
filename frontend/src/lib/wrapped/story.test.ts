import { expect, test } from 'vitest'
import { duration, inWords, story, trained, type Summary } from './story'

const empty: Summary = {
  year: 2027,
  from: '2027-01-01',
  to: '2027-01-20',
  complete: false,
  days: 20,
  steps: null,
  distance: null,
  sleep: null,
  exercises: null,
  runs: null,
  active: null,
  missing: [],
}

test('durations', () => {
  expect([45, 60, 90, 725, 3600, 5400, 3_723_600].map(duration)).toEqual([
    '45 s',
    '1 min',
    '1 min 30 s',
    '12 min',
    '1 h',
    '1 h 30 min',
    '1,034 h 20 min',
  ])
})

test('nothing recorded makes no story', () => {
  expect(story(empty, 'Anna')).toEqual([])
})

test('only recorded parts get a card', () => {
  const s: Summary = {
    ...empty,
    exercises: {
      reps: 1,
      seconds: 0,
      days: 1,
      items: [
        {
          slug: 'squats',
          name: 'Squats',
          unit: 'reps',
          count_name: '',
          total: 1,
          days: 1,
          best_day: { date: '2027-01-05', value: 1 },
          best_set: null,
        },
      ],
    },
    active: { days: 1, calendar: '00002000000000000000', longest: { from: '2027-01-05', to: '2027-01-05', days: 1 } },
  }
  const cards = story(s, 'Anna')
  expect(cards.map((c) => c.id)).toEqual(['cover', 'exercises', 'favourite', 'active', 'finale'])
  expect(inWords(cards[1], s)).toBe('You trained on 1 day. 1 rep. Squats: 1')
})

test('days off within the longest streak are named, because they do not count', () => {
  const longest = { from: '2027-01-02', to: '2027-01-06', days: 3 }
  const steps = {
    total: 30_000, days: 3, average: 10_000, best: { date: '2027-01-02', value: 12_000 }, goal: null, goal_met: null,
    months: [30_000], weekdays: null, daily: [],
  }
  const notes = (more: object) =>
    story({ ...empty, steps, active: { days: 3, calendar: '01001200000000000000', longest: { ...longest, ...more } } }, 'Anna').find((c) => c.id === 'streak')!.notes
  expect(notes({})).toEqual(['2 January to 6 January, 2 days paused'])
  expect(notes({ days: 5 })).toEqual(['2 January to 6 January'])
})

test('the goal and its date', () => {
  const steps = {
    total: 5_049_999,
    days: 365,
    average: 13_836,
    best: { date: '2027-05-02', value: 30_000 },
    goal: 5_000_000 as number | null,
    goal_met: '2027-12-28' as string | null,
    months: [5_049_999, null, null, null, null, null, null, null, null, null, null, null],
    weekdays: null,
    daily: [],
  }
  const s = { ...empty, complete: true, to: '2027-12-31', days: 365, steps }
  const notes = (x: Summary) => story(x, 'Anna').find((c) => c.id === 'steps')!.notes
  expect(notes(s)).toEqual(['100% of your 5,000,000 goal', 'Goal reached on 28 December', '13,836 on an average day'])
  // Almost there is not there: 99.99% must not read as 100%.
  expect(notes({ ...s, steps: { ...steps, total: 4_999_900, goal_met: null } })[0]).toBe('99% of your 5,000,000 goal')
  expect(notes({ ...s, steps: { ...steps, goal: null, goal_met: null } })).toEqual(['13,836 on an average day'])
})

test('the first weeks show a part of a percent', () => {
  const steps = {
    total: 41_537,
    days: 3,
    average: 13_846,
    best: { date: '2027-01-01', value: 16_292 },
    goal: 5_000_000,
    goal_met: null,
    months: [41_537],
    weekdays: null,
    daily: [],
  }
  expect(story({ ...empty, steps }, 'Anna')[1].notes[0]).toBe('0.8% of your 5,000,000 goal')
})

const runs: Summary['runs'] = {
  count: 2,
  days: 2,
  metres: 31_100,
  seconds: 11_100,
  longest: { date: '2027-09-26', metres: 21_100 },
  daily: [],
  race: { name: 'City Half', date: '2027-09-26', metres: 21_100, seconds: 7200 },
}

test('runs alone make a story, with a card for a finished race', () => {
  const cards = story({ ...empty, runs }, 'Anna')
  expect(cards.map((c) => c.id)).toEqual(['cover', 'runs', 'race', 'finale'])
  expect(cards[1]).toMatchObject({
    value: '31 km',
    notes: ['2 runs, 3 h 5 min in all', 'Longest: 21.1 km on 26 September'],
  })
  expect(inWords(cards[2], { ...empty, runs })).toBe(
    'City Half 2:00:00. You finished the race. Day: 26 September. Distance: 21.1 km. Pace: 5:41 per km',
  )
  expect(story({ ...empty, runs: { ...runs!, race: null } }, 'Anna').map((c) => c.id)).not.toContain('race')
})

test('a long exercise list says how many are left out', () => {
  const item = (i: number) => ({
    slug: `x${i}`,
    name: `Exercise ${i}`,
    unit: 'reps' as const,
    count_name: '',
    total: 10,
    days: 1,
    best_day: { date: '2027-01-05', value: 10 },
    best_set: null,
  })
  const s = (n: number) => ({
    ...empty,
    runs,
    exercises: { reps: 10 * n, seconds: 0, days: 1, items: Array.from({ length: n }, (_, i) => item(i)) },
  })
  expect(trained(s(8))).toHaveLength(9)
  expect(trained(s(8))[0]).toEqual({ name: 'Running', value: '31 km' })
  expect(trained(s(11))).toHaveLength(9)
  expect(trained(s(11))[8]).toEqual({ name: 'and 4 more', value: '' })
})
