import { expect, test } from 'vitest'
import { addSet, changeMode, draftFrom, isDirty, lacksWeight, loadDraft, moveDraft, removeSelectedSet, saveDraft, startTimer, stopTimer, toLog } from './draft'
import { addDays, describe as inWords, emptyLog, formatAmount, formatTotal, sum } from './log'

const sets = (...n: number[]) => ({ sets: n, total: null })

test('empty sets are left out when saving', () => {
  const d = draftFrom(sets(12, 10))
  addSet(d, null)
  expect(toLog(d)).toEqual(sets(12, 10))
  expect(isDirty(d)).toBe(false)
})

test('looking at the total does not lose the sets, changing it does', () => {
  const d = draftFrom(sets(12, 12, 10))
  changeMode(d, 'total')
  expect(d.total).toBe(34)
  changeMode(d, 'sets')
  expect(toLog(d)).toEqual(sets(12, 12, 10))
  changeMode(d, 'total')
  d.total = 40
  changeMode(d, 'sets')
  expect(toLog(d)).toEqual(sets(40))
})

test('the timer adds to what the set already holds', () => {
  const d = draftFrom(sets(30))
  startTimer(d, 1_000)
  stopTimer(d, 46_900)
  expect(toLog(d)).toEqual(sets(75))
})

test('the timer never counts backwards when the phone clock is changed', () => {
  const d = draftFrom(emptyLog())
  startTimer(d, 50_000)
  stopTimer(d, 10_000)
  expect(toLog(d)).toEqual(emptyLog())
})

test('removing sets always leaves a field to type in', () => {
  const d = draftFrom(sets(5))
  removeSelectedSet(d)
  expect(d.sets).toEqual([null])
  expect(d.selected).toBe(0)
})

test('a draft only moves between days with nothing saved', () => {
  const typed = (base = emptyLog()) => draftFrom(sets(15), base)
  saveDraft(1, '2027-01-01', 'squats', typed())
  expect(moveDraft(1, 'squats', '2027-01-01', '2027-01-02', sets(20))).toBe('kept')
  expect(moveDraft(1, 'squats', '2027-01-01', '2027-01-02', emptyLog())).toBe('moved')
  expect(loadDraft(1, '2027-01-01', 'squats')).toBeNull()
  expect(loadDraft(1, '2027-01-02', 'squats')?.sets).toEqual([15])
  saveDraft(1, '2027-01-03', 'squats', typed(sets(9)))
  expect(moveDraft(1, 'squats', '2027-01-03', '2027-01-04', emptyLog())).toBe('kept')
})

test('dates and times', () => {
  expect(addDays('2027-01-01', -1)).toBe('2026-12-31')
  expect(addDays('2027-03-28', 1)).toBe('2027-03-29') // clocks go forward
  expect(addDays('2027-11-01', -1)).toBe('2027-10-31') // clocks went back
  expect(formatAmount(90, 'seconds')).toBe('1:30')
})

test('each set keeps its own weight', () => {
  const d = draftFrom(emptyLog(), undefined, true)
  d.sets[0] = 8
  expect(lacksWeight(d)).toBe(true)
  d.weights![0] = 60_000
  addSet(d, 5)
  expect(d.weights).toEqual([60_000, 60_000]) // the next set starts with the same weight
  d.weights![1] = 62_500
  addSet(d, null) // left empty, so it is not saved
  expect(lacksWeight(d)).toBe(false)
  const log = { sets: [8, 5], weights: [60_000, 62_500], total: null }
  expect(toLog(d)).toEqual(log)
  expect(sum(log)).toBe(792_500)
  expect(inWords(log, 'weight')).toBe('8 × 60 kg · 5 × 62.5 kg')
  expect(isDirty(draftFrom(log, log, true))).toBe(false)
  expect(isDirty(draftFrom({ ...log, weights: [60_000, 65_000] }, log, true))).toBe(true)
  expect(isDirty(draftFrom(emptyLog(), undefined, true))).toBe(false)
})

test('every measure is written with its unit', () => {
  expect(formatAmount(1250, 'metres')).toBe('1,250 m')
  expect(formatAmount(12_400, 'kilometres')).toBe('12.4 km')
  expect(formatAmount(1_240_500, 'weight')).toBe('1,241 kg')
  expect(formatTotal(30, { unit: 'reps', count_name: 'laps' })).toBe('30 laps')
  expect(formatTotal(30, { unit: 'reps', count_name: '' })).toBe('30')
})
