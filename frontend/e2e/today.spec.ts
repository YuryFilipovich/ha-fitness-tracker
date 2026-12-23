import { expect, test, type APIRequestContext, type Page } from '@playwright/test'

async function idOf(request: APIRequestContext, name: string) {
  const people = await (await request.get('api/people')).json()
  const id = people.find((p: { name: string }) => p.name === name).id
  const { today } = await (await request.get(`api/people/${id}/progress`)).json()
  const ago = (n: number) => new Date(Date.parse(today) - n * 86_400_000).toISOString().slice(0, 10)
  return { id, today, ago }
}

const open = async (page: Page, name: string) => {
  await page.goto('')
  await page.getByRole('button', { name }).click()
}

test('steps follow the chosen day', async ({ page, request }) => {
  const { id, ago } = await idOf(request, 'Ben')
  await request.put(`api/people/${id}/days/${ago(1)}`, { data: { steps: 7_654 } })
  await request.put(`api/people/${id}/days/${ago(3)}`, { data: { steps: 4_321 } })
  await request.put(`api/people/${id}/days/2025-05-06`, { data: { steps: 1_234 } })

  await open(page, 'Ben')
  const steps = page.getByRole('region', { name: 'Steps', exact: true })
  await page.getByRole('button', { name: 'Yesterday' }).click()
  await expect(steps).toContainText('7,654')
  await expect(steps).toContainText('steps yesterday')
  await page.getByLabel('Other day').fill(ago(2))
  await expect(steps).toContainText('No steps saved for this day.')
  await page.getByLabel('Other day').fill(ago(3))
  await expect(steps).toContainText('4,321')
  // Older than the graphs reach.
  await page.getByLabel('Other day').fill('2025-05-06')
  await expect(steps).toContainText('1,234')
  await expect(page.getByRole('heading', { name: 'Tuesday 6 May' })).toBeVisible()
  await page.getByRole('button', { name: 'Today', exact: true }).first().click()
  await expect(steps).not.toContainText('1,234')
})

test('a sleep value from before a restart is explained and can be confirmed', async ({ page, request }) => {
  const { id, today } = await idOf(request, 'Sam')
  // The sensors are read once a minute.
  await expect
    .poll(async () => (await (await request.get(`api/people/${id}/sensor-status`)).json()).sleep.condition, { timeout: 75_000 })
    .toBe('waiting_restart')
  await open(page, 'Sam')
  const sleep = page.getByRole('region', { name: 'Sleep' })
  await expect(sleep).toContainText('The sensor shows 7 h 24 min')
  await sleep.getByRole('button', { name: 'It was last night, save it' }).click()
  await expect(sleep.locator('.figure')).toHaveText('7 h 24 min')
  const { days } = await (await request.get(`api/people/${id}/days?from=${today}&to=${today}`)).json()
  expect(days[0].sleep_min).toBe(444)
})

test('without a sleep sensor sleep appears nowhere', async ({ page }) => {
  await open(page, 'Paul')
  const nav = page.getByRole('navigation')
  await expect(page.getByRole('region', { name: 'Steps', exact: true })).toBeVisible()
  await expect(page.getByText(/sleep/i)).toHaveCount(0)
  await nav.getByRole('button', { name: 'Progress' }).click()
  await expect(page.getByRole('region', { name: 'Distance' })).toBeVisible()
  await expect(page.getByText(/sleep/i)).toHaveCount(0)
  await nav.getByRole('button', { name: 'Days' }).click()
  await page.getByRole('button', { name: /^Yesterday/ }).click()
  await expect(page.getByLabel('Distance, km')).toBeVisible()
  await expect(page.getByText(/sleep/i)).toHaveCount(0)
})

test('a past day takes "7,402" steps, and undo still works after loading more days', async ({ page, request }) => {
  const { id, ago } = await idOf(request, 'Paul')
  await open(page, 'Paul')
  await page.getByRole('navigation').getByRole('button', { name: 'Progress' }).click()
  await page.getByRole('navigation').getByRole('button', { name: 'Days' }).click()
  const card = page.locator('[data-part="past-day"]')
  await page.getByLabel('Or open a date').fill(ago(40))
  await page.getByLabel('Steps', { exact: true }).fill('10.5')
  await card.getByRole('button', { name: 'Save', exact: true }).click()
  await expect(page.getByRole('alert')).toHaveText('Steps must be a whole number.')
  await page.getByLabel('Steps', { exact: true }).fill('7,402')
  await card.getByRole('button', { name: 'Save', exact: true }).click()
  await expect(card.getByText('7,402')).toBeVisible()
  await page.getByRole('button', { name: 'Earlier days' }).click()
  await expect(card.locator('[data-date]')).toHaveCount(15)
  await expect(card.getByText('7,402')).toBeVisible()
  await page.getByRole('button', { name: 'Undo' }).click()
  await expect(card.getByText('7,402')).toHaveCount(0)
  const { days } = await (await request.get(`api/people/${id}/days?from=${ago(40)}&to=${ago(40)}`)).json()
  expect(days[0].steps).toBeNull()
})
