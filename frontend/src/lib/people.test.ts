import { expect, test } from 'vitest'
import { visible } from './people'

test('colours close to white or black are changed so that they can be seen', () => {
  expect(visible('#ff7a1a')).toBe('#ff7a1a')
  expect(visible('#338ced')).toBe('#338ced')
  expect(visible('#ffffff')).toBe('#c0c0c0')
  expect(visible('#000000')).toBe('#404040')
  expect(visible('#ffff00')).toBe('#c0c040')
})
