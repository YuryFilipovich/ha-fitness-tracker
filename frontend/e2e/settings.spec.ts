import { expect, test, type Page } from '@playwright/test'

const button = (page: Page, name: string | RegExp) => page.getByRole('button', { name, exact: typeof name === 'string' })
const tab = (page: Page, name: string) => page.getByRole('navigation').getByRole('button', { name })

test('own exercises can be added, moved and hidden', async ({ page }) => {
  await page.goto('')
  await button(page, 'Tom').tap()
  await tab(page, 'Settings').tap()
  await button(page, 'Add an exercise').tap()
  await page.getByLabel('Name').fill('Pull-ups')
  await button(page, 'Save exercise').tap()
  const list = page.getByRole('list', { name: 'Exercise list' })
  await expect(list.getByRole('listitem').last()).toContainText('Pull-ups')
  await button(page, 'Move Pull-ups up').tap()
  await expect(list.getByRole('listitem').last()).toContainText('Wall sit')
  await button(page, 'Hide Wall sit').tap()
  await expect(list).toContainText('hidden')

  await tab(page, 'Today').tap()
  await expect(button(page, /Wall sit/)).toBeHidden()
  await button(page, /Pull-ups/).tap()
  await page.getByLabel('Set 1').fill('8')
  await button(page, 'Save 8 reps').tap()
  await expect(button(page, /Pull-ups/)).toContainText('8')
  await tab(page, 'Progress').tap()
  await expect(page.getByRole('region', { name: 'Badges' })).toContainText('Exercise days')
})

test('all records download as one file', async ({ page }) => {
  await page.goto('')
  await button(page, 'Anna').tap()
  await tab(page, 'Settings').tap()
  const [file] = await Promise.all([page.waitForEvent('download'), page.getByRole('link', { name: 'Download Anna’s records' }).click()])
  expect(file.suggestedFilename()).toMatch(/^Fitness Anna \d{4}-\d\d-\d\d\.zip$/)
})
