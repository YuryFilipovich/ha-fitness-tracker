import { expect, test } from '@playwright/test'
import { open, openSettings } from './open'

test('on a PC the form opens beside the list and works with the keyboard', async ({ page }) => {
  await page.goto('')
  await page.getByRole('button', { name: 'Ben' }).click()
  await page.getByLabel('Other day').fill('2026-02-03')
  await expect(page.locator('label.active')).toBeVisible()
  const card = (name: string) => page.locator('li button').filter({ has: page.getByText(name, { exact: true }) })
  await card('Squats').click()
  await expect(card('Crunches')).toBeVisible()
  await expect(page.getByLabel('Set 1')).toBeFocused()
  await page.keyboard.type('30')

  // Another exercise can be opened directly. The typed number is kept.
  await card('Dead bugs').click()
  await expect(page.getByLabel('Set 1')).toHaveValue('')
  await card('Squats').click()
  await expect(page.getByLabel('Set 1')).toHaveValue('30')
  await page.keyboard.press('Enter')
  await expect(card('Squats')).toContainText('30')
  await expect(page.getByRole('button', { name: 'Close' })).toBeHidden()
})

test('the screens use the width, at several window sizes', async ({ page }) => {
  await page.goto('')
  await page.getByRole('button', { name: 'Anna' }).click()
  for (const width of [720, 900, 1100, 1293, 1440, 1920]) {
    await page.setViewportSize({ width, height: 900 })
    for (const name of ['Today', 'Progress', 'Island', 'Running', 'Days', 'Settings']) {
      if (name === 'Settings') await openSettings(page)
      else await open(page, name)
      expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0)
      const main = (await page.locator('main').boundingBox())!
      expect(Math.abs(main.x - (width - main.x - main.width))).toBeLessThanOrEqual(1) // equal margins
    }
  }
  await page.getByRole('navigation').getByRole('button', { name: 'Progress' }).click()
  const box = await page.getByRole('region', { name: 'Records' }).boundingBox()
  expect(box!.width).toBeGreaterThan(1200)
})

test('a day in the calendar opens for editing', async ({ page }) => {
  await page.goto('')
  await page.getByRole('button', { name: 'Anna' }).click()
  await page.getByRole('navigation').getByRole('button', { name: 'Progress' }).click()
  const cells = page.getByRole('region', { name: 'Active days' }).getByRole('button')
  const first = (await cells.first().getAttribute('aria-label'))!
  expect(first).toContain('1 Jan')
  // On 1 January itself the first cell is today, which opens Today instead.
  test.skip((await cells.count()) === 1)
  await cells.first().click()
  await expect(page.getByLabel('Steps')).toBeVisible()
})
