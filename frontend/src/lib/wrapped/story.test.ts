import { expect, test } from 'vitest'
import { duration, inWords, story, type Summary } from './story'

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
      months: [1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0],
      items: [
        {
          slug: 'squats',
          name: 'Squats',
          unit: 'reps',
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
  expect(inWords(cards[1], s)).toBe('You trained on 1 day. 1 rep. Squats: 1 rep')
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
