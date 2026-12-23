import { expect, test } from 'vitest'
import guide from '../../../../docs/custom-css.md?raw'
import css from '../../app.css?raw'
import { example } from './example'

// People's own CSS breaks without a word if one of these names changes.
const sources = Object.values(import.meta.glob<string>('../../**/*.svelte', { query: '?raw', import: 'default', eager: true })).join('\n')

const find = (text: string, pattern: RegExp) => [...new Set([...text.matchAll(pattern)].map((m) => m[1]))].sort()
const section = (title: string) => guide.split(`\n## ${title}\n`)[1].split('\n## ')[0]
/** The names in the first column of a table. */
const names = (title: string) =>
  section(title)
    .split('\n')
    .filter((line) => line.startsWith('| `'))
    .flatMap((line) => find(line.split('|')[1], /`([^`]+)`/g))
    .sort()

test('the guide lists the variables of the app', () => {
  expect(names('Variables')).toEqual(find(css, /^\s*(--[\w-]+):/gm))
})

test('the guide lists the parts of the app', () => {
  expect(names('Parts')).toEqual(find(sources, / (?:data-)?part="([^"]+)"/g))
})

test('the classes in the guide exist', () => {
  for (const name of names('Classes')) expect(css).toContain(`${name} {`)
})

test('the example uses names from the guide', () => {
  const known = [...names('Variables'), ...names('Parts')]
  expect(known).toEqual(expect.arrayContaining(find(example, /^\s*(--[\w-]+):/gm)))
  expect(known).toEqual(expect.arrayContaining(find(example, /data-part='([^']+)'/g)))
})
