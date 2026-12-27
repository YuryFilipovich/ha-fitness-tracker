import { expect, test } from 'vitest'
import { suggestRide, suggestTag, type Tag, type Unit } from './log'

test('a new exercise gets a type that fits its name and measure', () => {
  // The same examples are in store_test.go, for the exercises from before there were types.
  const examples: [string, Unit, string, Tag][] = [
    ['Bench press', 'weight', '', 'strength'], ['Barbell row', 'weight', '', 'strength'], ['Weighted plank', 'weight', '', 'strength'],
    ['Pull-ups', 'reps', '', 'strength'], ['Dead hang', 'seconds', '', 'strength'], ['Sit-ups', 'reps', '', 'core'],
    ['Reverse crunch', 'reps', '', 'core'], ['Mountain climbers', 'reps', '', 'core'], ['Cycling', 'kilometres', '', 'cardio'],
    ['Pool', 'reps', 'laps', 'cardio'], ['Sledge', 'metres', '', 'cardio'], ['Jump rope', 'seconds', '', 'cardio'],
    ['Morning YOGA', 'seconds', '', 'stretch'], ['Balance board', 'reps', '', 'stretch'], ['Przysiady', 'reps', '', 'strength'],
  ]
  for (const [name, unit, count_name, tag] of examples) expect([name, suggestTag(name, { unit, count_name })]).toEqual([name, tag])
})

test('cycling is recognised by its name', () => {
  // The same examples are in store_test.go.
  for (const name of ['Cycling', 'Indoor cycling', 'E-bike']) expect([name, suggestRide(name)]).toEqual([name, true])
  for (const name of ['Motorbike', 'Hiking', 'Rowing', '']) expect([name, suggestRide(name)]).toEqual([name, false])
})
