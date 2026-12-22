import { expect, test, type Page } from '@playwright/test'

// One after another, because they add to the same list.
test.describe.configure({ mode: 'default' })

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

test('every way to measure can be logged and is shown in its own unit', async ({ page }) => {
  await page.goto('')
  await button(page, 'Rita').tap()
  const add = async (name: string, measure: string, counted = '') => {
    await button(page, '+ Your own exercise').tap()
    await page.getByLabel('Name').fill(name)
    await page.getByRole('radio', { name: measure }).check()
    if (counted) await page.getByLabel('What do you count?').fill(counted)
    await button(page, 'Save exercise').tap()
    await expect(page.getByRole('dialog')).toHaveCount(0)
    await button(page, new RegExp(name)).tap()
  }
  await add('Swimming', 'Count', 'laps')
  await button(page, 'Total').tap()
  await page.getByLabel('Total').fill('30')
  await button(page, 'Save 30 laps').tap()

  await add('Cycling', 'Distance in kilometres')
  await page.getByLabel('Set 1').pressSequentially('12,4')
  await button(page, '+0.5').tap()
  await button(page, 'Save 12.9 km').tap()

  await add('Sprints', 'Distance in metres')
  await page.getByLabel('Set 1').fill('100')
  await button(page, 'Save 100 m').tap()

  await add('Bench press', 'Weight and repetitions')
  await page.getByLabel('Set 1, repetitions').fill('8')
  await expect(button(page, 'Save 1 set')).toBeDisabled()
  await page.getByLabel('Set 1, weight').fill('60')
  await button(page, '+ Set').tap()
  await expect(page.getByLabel('Set 2, weight')).toHaveValue('60')
  await page.getByLabel('Set 2, repetitions').fill('5')
  await button(page, '+2.5 kg').tap()
  await button(page, 'Save 2 sets').tap()
  const bench = button(page, /Bench press/)
  await expect(bench).toContainText('792.5 kg')
  await expect(bench).toContainText('8 × 60 kg · 5 × 62.5 kg')
  // Saved numbers open again as they were.
  await bench.tap()
  await expect(page.getByLabel('Set 2, weight')).toHaveValue('62.5')
  await button(page, 'Back').tap()

  await tab(page, 'Progress').tap()
  const records = page.getByRole('region', { name: 'Records' })
  await expect(records).toContainText(/Bench press, heaviest set\s*62.5 kg/)
  await expect(records).toContainText(/Cycling, best day\s*12.9 km/)
  await expect(records).toContainText(/Swimming, best day\s*30 laps/)

  // Someone else is not bothered, but can turn it on.
  await page.goto('')
  const uma = button(page, 'Uma')
  await uma.tap()
  await expect(button(page, /Push-ups/)).toBeVisible()
  await expect(bench).toHaveCount(0)
  await tab(page, 'Settings').tap()
  await button(page, 'Show Bench press').tap()
  await expect(button(page, 'Hide Bench press')).toBeVisible()
  await tab(page, 'Today').tap()
  await expect(bench).toBeVisible()
})

test('all records download as one file', async ({ page }) => {
  await page.goto('')
  await button(page, 'Anna').tap()
  await tab(page, 'Settings').tap()
  const [file] = await Promise.all([page.waitForEvent('download'), page.getByRole('link', { name: 'Download Anna’s records' }).click()])
  expect(file.suggestedFilename()).toMatch(/^Fitness Anna \d{4}-\d\d-\d\d\.zip$/)
})
