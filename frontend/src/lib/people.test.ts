import { expect, test } from 'vitest'
import { matching, visible } from './people'

test('colours close to white or black are changed so that they can be seen', () => {
  expect(visible('#ff7a1a')).toBe('#ff7a1a')
  expect(visible('#338ced')).toBe('#338ced')
  expect(visible('#ffffff')).toBe('#c0c0c0')
  expect(visible('#000000')).toBe('#404040')
  expect(visible('#ffff00')).toBe('#c0c040')
})

test('sensors are found by words from their name or entity id, in any order', () => {
  const sensor = (entity_id: string, name: string) => ({ entity_id, name, state: '1', unit: '', distance: false, sleep: false, weight: false, fat: false })
  const all = [sensor('sensor.example_sleep_start', 'Phone Sleep start'), sensor('sensor.example_steps', 'Daily steps')]
  const ids = (typed: string) => matching(all, typed).map((s) => s.entity_id)
  expect(ids('')).toHaveLength(2)
  expect(ids('start  PHONE')).toEqual(['sensor.example_sleep_start'])
  expect(ids('sensor.example_st')).toEqual(['sensor.example_steps'])
  expect(ids('sleep daily')).toEqual([])
})
