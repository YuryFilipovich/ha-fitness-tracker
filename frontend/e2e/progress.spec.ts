import { expect, test } from '@playwright/test'
import { open } from './open'

const tab = (page: import('@playwright/test').Page, name: string) =>
  page.getByRole('navigation').getByRole('button', { name })

test('steps and exercises add up to streaks, graphs and records', async ({ page, request }) => {
  const people = await (await request.get('api/people')).json()
  const id = people.find((p: { name: string }) => p.name === 'Pia').id
  const { today } = await (await request.get(`api/people/${id}/progress`)).json()
  const ago = (n: number) => new Date(Date.parse(today) - n * 86_400_000).toISOString().slice(0, 10)
  // Target 10,000 a day. Yesterday met, the day before missed but with push-ups.
  for (const [n, steps] of [[1, 12_345], [2, 9_999], [4, 11_000]]) {
    expect((await request.put(`api/people/${id}/days/${ago(n)}`, { data: { steps } })).ok()).toBe(true)
  }

  await page.goto('')
  await page.getByRole('button', { name: 'Pia' }).tap()
  const streaks = page.getByRole('region', { name: 'Streaks' })
  await expect(streaks).toContainText('1 day')

  // Saving an exercise updates the streak at once.
  await page.getByLabel('Other day').fill(ago(2))
  await expect(page.locator('label.active')).toBeVisible()
  await page.locator('li button').filter({ hasText: 'Push-ups' }).tap()
  await expect(streaks).toBeHidden()
  await page.getByLabel('Set 1').fill('21')
  await page.getByRole('button', { name: 'Save 21 reps' }).tap()
  await expect(streaks).toContainText('2 days')
  await expect(streaks).toContainText('Log an exercise or reach your step target today to make it 3.')

  await open(page, 'Progress')
  await expect(page.getByRole('region', { name: 'Records' })).toContainText('12,345')
  const steps = page.getByRole('region', { name: 'Steps', exact: true })
  await expect(steps).toContainText('11,115') // the average of the three recorded days
  await steps.getByRole('button', { name: 'Table' }).tap()
  await expect(steps.getByRole('row').nth(1)).toContainText('12,345')
  await expect(steps.getByRole('row').nth(3)).toContainText('No data')
  await expect(page.getByRole('region', { name: 'Push-ups' })).toContainText('21 reps')
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
})

test('without any records every graph says what to do', async ({ page }) => {
  await page.goto('')
  await page.getByRole('button', { name: 'Paul' }).tap()
  await expect(page.getByRole('region', { name: 'Streaks' })).toContainText('Log an exercise to start a streak.')
  await open(page, 'Progress')
  await expect(page.getByText('Your steps appear here after the first sync')).toBeVisible()
  await expect(page.getByText('Your best days and sets are collected here')).toBeVisible()
  await expect(page.getByText('No step goal for this year')).toBeVisible()
})
