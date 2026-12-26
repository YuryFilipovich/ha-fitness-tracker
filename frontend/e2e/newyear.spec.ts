import type { Page } from '@playwright/test'
import { open, tab } from './open'
import { expect, test } from './test'

// Moves the clock of its demo, a home in Los Angeles. The browser is in Warsaw, where the
// year begins nine hours earlier.
const clock = async (page: Page, at: string) => expect((await page.request.post('clock', { form: { at } })).ok()).toBe(true)
const part = (page: Page, name: string) => page.locator(`[data-part='${name}']`)

test('the island opens at midnight at home, on a page that stays open', async ({ page }) => {
  await clock(page, '2026-12-31T23:58')
  await page.clock.install({ time: new Date('2026-12-31T23:58:00-08:00') })
  await page.goto('./')
  await page.getByRole('button', { name: 'Wanda', exact: true }).click()
  const card = part(page, 'island-card')
  await expect(card).toContainText('It rises from the sea on 1 January')
  await expect(card).toContainText('1 day to go')
  await open(page, 'Island')
  await expect(part(page, 'island')).toContainText('1 day to go')

  // Nobody touches the page. It is the new year within a minute.
  await clock(page, '2027-01-01T00:00')
  await page.clock.runFor(61_000)
  await expect(page.getByText('Wanda’s island on day 1 of 2027')).toBeVisible()
  await expect(part(page, 'island')).not.toContainText('to go')
  await expect(part(page, 'island-today')).toContainText('Nothing planted yet today')
  await expect(part(page, 'island-buildings')).toBeVisible()
  await expect(part(page, 'island-finds')).toContainText(/0 of \d+ discovered/)
  await expect(page.getByText('The first hunt begins on Monday 4 January')).toBeVisible()
  await expect(tab(page, 'Wrapped')).toBeHidden()

  // The first exercise of the year builds something.
  await tab(page, 'Today').first().click()
  await expect(page.getByRole('heading', { name: 'Friday 1 January', level: 1 })).toBeVisible()
  await page.getByRole('button', { name: /^Squats/ }).click()
  await page.getByLabel('Set 1', { exact: true }).fill('30')
  await page.getByRole('button', { name: 'Save 30 reps' }).click()
  await expect(card).not.toContainText('Nothing planted yet')
  await card.click()
  await expect(part(page, 'island-buildings')).toContainText('Squats')

  // The first treasure hunt starts on the first Monday.
  await clock(page, '2027-01-03T23:59')
  await page.clock.runFor(61_000)
  await expect(page.getByText('The first hunt begins on Monday 4 January')).toBeVisible()
  await clock(page, '2027-01-04T00:00')
  await page.clock.runFor(61_000)
  await expect(page.getByText('Wanda’s island on day 4 of 2027')).toBeVisible()
  await expect(page.getByText('The first hunt begins on Monday 4 January')).toBeHidden()
  await expect(part(page, 'island-hunt')).toContainText('so far')
})
