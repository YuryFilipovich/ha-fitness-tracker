import { expect, test } from 'vitest'
import { between, duration, latitude, mercator, metresPerUnit, nearby, percent, place, pieceAt, unpack, unpackWay } from './journey'

test('the projection goes there and back', () => {
  for (const lat of [-40, 0, 38.7, 52.2, 60]) expect(latitude(mercator(lat))).toBeCloseTo(lat, 9)
  // One degree of longitude is about 68 km in Warsaw.
  expect(metresPerUnit(mercator(52.23)) / 1000).toBeCloseTo(68.1, 1)
})

test('packed points are added up', () => {
  const p = unpack([21000, 52000, -10, 20], 1000)
  expect([p[0], p[2]]).toEqual([21, 20.99])
  expect(latitude(p[3])).toBeCloseTo(52.02, 9)
})

test('the marker stands at its distance, between two points too', () => {
  // The metres follow the real road, which is longer than the straight line drawn.
  const way = unpackWay([2_100_000, 5_200_000, 0, 1000, 0, 800, 0, 1000, 1200])
  expect([...way.at]).toEqual([0, 800, 2000])
  expect(place(way, 400).x).toBeCloseTo(21.005, 9)
  expect(place(way, 800)).toEqual({ x: way.x[1], y: way.y[1] })
  expect(place(way, 1400).y).toBeCloseTo((way.y[1] + way.y[2]) / 2, 9)
  expect(place(way, 0)).toEqual({ x: way.x[0], y: way.y[0] })
  expect(place(way, 9999)).toEqual({ x: way.x[2], y: way.y[2] })
})

test('stops around a distance', () => {
  const stops = [0, 100, 300].map((at) => ({ name: String(at), at, about: '' }))
  expect(between(stops, 0)).toMatchObject({ last: stops[0], next: stops[1] })
  expect(between(stops, 100)).toMatchObject({ last: stops[1], next: stops[2] })
  expect(between(stops, 300)).toMatchObject({ last: stops[2], next: null, index: 2 })
})

test('100% only at the end', () => {
  expect([percent(0, 1000), percent(999.9, 1000), percent(1000, 1000)]).toEqual([0, 99, 100])
})

test('durations read well', () => {
  expect([1, 13, 20, 75, 365, 548, 730].map(duration)).toEqual(['1 day', '13 days', '3 weeks', '2 months', '12 months', '1½ years', '2 years'])
})

test('the piece of map and the place around a point', () => {
  expect(pieceAt({ cell: [0.5, 0.35] }, 19.94, mercator(50.06))).toBe('39_143')
  expect(pieceAt({ cell: [0.5, 0.35] }, -8.55, mercator(42.88))).toBe('-18_122')
  const at = { x: 20, y: mercator(50) }
  const label = (name: string, east: number, rank: number) => ({ name, x: 20 + east / 71_700, y: at.y, rank })
  expect(nearby([label('Village', 1000, 200), label('Town', 1500, 100)], at)).toBe('Town')
  expect(nearby([label('Village', 5000, 200)], at)).toBeNull()
})
