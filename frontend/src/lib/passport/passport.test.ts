import { expect, test } from 'vitest'
import type { Journey, Route } from '../journey/journey'
import { companions, guess, lines, sceneOf, stamps } from './passport'
import { scenes, type Scene } from './names'
import { paint } from './scenes'

const stop = (name: string, at: number, about = '') => ({ name, at, about })
const long = { name: 'A to D', length: 100, stops: [stop('A', 0), stop('B', 40), stop('C', 60), stop('D', 100)] }
const plain = { name: 'A to D', length: 100, stops: [stop('A', 0), stop('D', 100)] }
const journey = (more: Partial<Journey>) =>
  ({ state: 'walking', from: '2027-01-01', reached: [], halfway: null, left: null, kind: 'solo', people: [], ...more }) as unknown as Journey
const dates = (j: Journey, r: Pick<Route, 'name' | 'length' | 'stops'>) => stamps(j, r).map((s) => s.date)

test('each stop has a stamp with the day it was reached', () => {
  expect(dates(journey({ state: 'upcoming' }), long)).toEqual([null, null, null, null])
  expect(dates(journey({ reached: ['2027-01-03'], halfway: '2027-01-04' }), long)).toEqual(['2027-01-01', '2027-01-03', null, null])
  expect(stamps(journey({}), long).map((s) => s.kind)).toEqual(['start', 'stop', 'stop', 'end'])
})

test('a route without milestones has a stamp for half of the way', () => {
  const j = journey({ halfway: '2027-01-04' })
  expect(dates(j, plain)).toEqual(['2027-01-01', '2027-01-04', null])
  expect(stamps(j, plain)[1]).toMatchObject({ kind: 'halfway', at: 50 })
})

test('whoever left keeps the stamps until then', () => {
  const reached = ['2027-01-03', '2027-01-05', '2027-01-09']
  expect(dates(journey({ reached, left: '2027-01-05' }), long)).toEqual(['2027-01-01', '2027-01-03', '2027-01-05', null])
  // Left before the first day.
  expect(dates(journey({ reached, left: '' }), long)).toEqual([null, null, null, null])
})

test('names on a journey together say nothing about who walked more', () => {
  const people = [
    { person_id: 1, status: 'walking', metres: 1 },
    { person_id: 2, status: 'walking', metres: 9 },
    { person_id: 3, status: 'invited', metres: 0 },
  ] as Journey['people']
  const name = (id: number) => ['', 'Ola', 'Ada', 'Ned'][id]
  expect(companions(journey({ kind: 'household', people }), 1, name)).toEqual(['Ada', 'Ola'])
  expect(companions(journey({ kind: 'race', people }), 1, name)).toEqual(['Ola'])
})

test('a place without a chosen picture gets a fitting one, always the same', () => {
  expect(guess('Somewhere', 'A fishing port with a castle.')).toBe('castle')
  expect(guess('Mount Hood')).toBe('mountains')
  expect(guess('Giewont', 'From here you can see the Tatra peaks.')).toBe('mountains')
  expect(guess('Plauer See')).toBe('lake')
  expect(guess('Las Kabacki')).toBe('forest')
  expect(guess('Las Vegas', 'A city in the desert.')).toBe('desert')
  expect(guess('Kościół Mariacki')).toBe('church')
  expect(guess('Xyz')).toBe(guess('Xyz'))
  expect(sceneOf({ name: 'Xyz', about: '', scene: 'lake' })).toBe('lake')
  expect(Object.keys(scenes)).toContain(sceneOf({ name: 'Xyz', about: '', scene: 'toString' }))
})

test('every picture is drawn without a broken number, and always the same', () => {
  for (const scene of Object.keys(scenes) as Scene[])
    for (let i = 0; i < 40; i++) {
      const art = paint(scene, `${scene}${i}`, 'x')
      expect(art).not.toMatch(/NaN|undefined|Infinity/)
      if (!i) expect(paint(scene, `${scene}${i}`, 'x')).toBe(art)
    }
})

test('long names are broken in two and shortened', () => {
  expect(lines('KRAKÓW', 17)).toEqual(['KRAKÓW'])
  expect(lines('SAINT-JEAN-PIED-DE-PORT', 17)).toEqual(['SAINT-JEAN-', 'PIED-DE-PORT'])
  expect(lines('SANTO DOMINGO DE LA CALZADA', 17)).toEqual(['SANTO DOMINGO', 'DE LA CALZADA'])
  expect(lines('X'.repeat(80), 17)[0]).toHaveLength(17)
})
