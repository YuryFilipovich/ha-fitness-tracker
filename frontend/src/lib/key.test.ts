import { expect, test } from 'vitest'
import { typedWhole } from './key'

test('whole numbers may be typed in groups of three', () => {
  for (const [text, number] of [
    ['', null],
    ['5000', 5000],
    [' 5,000,000 ', 5_000_000],
    ['5 000 000', 5_000_000],
    ['5.000', 5000],
    ['10.5', NaN],
    ['1,00', NaN],
    ['-3', NaN],
  ] as const) {
    expect(typedWhole(text), text).toBe(number)
  }
})
