import type { Page } from '@playwright/test'
import { open } from './open'
import { expect, test } from './test'

// Moves the clock of the demo, so no other test may use that demo at the same time.
test.describe.configure({ mode: 'serial' })
const clock = async (page: Page, at: string) => expect((await page.request.post('clock', { form: { at } })).ok()).toBe(true)

test('a page that stays open over midnight goes on with the new day', async ({ page }) => {
  await clock(page, '2027-09-02T23:58')
  await page.clock.install({ time: new Date('2027-09-02T23:58:00+02:00') })
  await page.goto('./')
  await page.getByRole('button', { name: 'Ben', exact: true }).click()
  const squats = page.getByRole('button', { name: /^Squats/ })
  await squats.click()
  await page.getByLabel('Set 1', { exact: true }).fill('41')

  // Midnight passes while the numbers are typed. They belong to the evening.
  await clock(page, '2027-09-03T00:01')
  await page.clock.runFor(180_000)
  await expect(page.getByLabel('Set 1', { exact: true })).toHaveValue('41')
  await page.getByRole('button', { name: 'Save 41 reps' }).click()
  await expect(page.getByText('Squats saved: 41')).toBeVisible()
  const sets = async (date: string) =>
    (await (await page.request.get(`api/people/2/exercise-days/${date}`)).json()).exercises.find((x: { slug: string }) => x.slug === 'squats').log.sets
  expect(await sets('2027-09-02')).toEqual([41])
  expect(await sets('2027-09-03')).toEqual([])

  // Afterwards the list shows the new day, without a reload.
  await page.clock.runFor(61_000)
  await expect(page.locator('input[type=date]').first()).toHaveValue('2027-09-03')
  await expect(squats).toContainText('+ Add')
  await expect(page.getByRole('heading', { name: 'Friday 3 September', level: 1 })).toBeVisible()
})

test('yesterday appears in the list of days once it is over', async ({ page }) => {
  await clock(page, '2027-09-03T23:59')
  await page.clock.install({ time: new Date('2027-09-03T23:59:00+02:00') })
  await page.goto('./')
  await page.getByRole('button', { name: 'Anna', exact: true }).click()
  await open(page, 'Days')
  const first = page.locator('li[data-date]').first()
  await expect(first).toHaveAttribute('data-date', '2027-09-02')
  await clock(page, '2027-09-04T00:00')
  await page.clock.runFor(61_000)
  await expect(first).toHaveAttribute('data-date', '2027-09-03')
})
