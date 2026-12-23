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

test('the words inside the ring of steps never touch it', async ({ page, request }) => {
  const person = await request.post('api/people', { data: { name: 'Ringo', colour: '#338ced', step_goal: 5_000_000 } })
  const { id } = await person.json()
  const { ago } = await idOf(request, 'Ringo')
  await request.put(`api/people/${id}/days/${ago(1)}`, { data: { steps: 23_456 } })
  await request.put(`api/people/${id}/days/${ago(3)}`, { data: { steps: 200_000 } })
  await open(page, 'Ringo')
  const dial = page.getByRole('region', { name: 'Steps', exact: true }).locator('.dial')
  /** Pixels between the ring and the nearest corner of a line of text. */
  const room = () =>
    dial.evaluate((el) => {
      const ring = el.querySelector('svg')!.getBoundingClientRect()
      const [x, y] = [ring.left + ring.width / 2, ring.top + ring.height / 2]
      const range = document.createRange()
      const texts = [...el.querySelectorAll('.inside > *')].flatMap((part) => {
        range.selectNodeContents(part)
        return [...range.getClientRects()]
      })
      // The letters themselves are lower than their line.
      const far = Math.max(...texts.flatMap((r) => [r.left, r.right].map((cx) => Math.hypot(cx - x, Math.abs((r.top + r.bottom) / 2 - y) + r.height / 4))))
      return (ring.width / 200) * 79 - far
    })
  for (const [width, text] of [[320, 16], [390, 16], [390, 24], [390, 32], [700, 16], [1280, 16], [1280, 24]]) {
    await page.setViewportSize({ width, height: 844 })
    await page.evaluate((px) => (document.documentElement.style.fontSize = `${px}px`), text)
    for (const [date, words] of [[ago(1), 'steps yesterday'], [ago(3), 'steps on']]) {
      await page.getByLabel('Other day').fill(date)
      await expect(dial).toContainText(words)
      expect(await room(), `${words}, ${width} pixels wide, text of ${text}`).toBeGreaterThan(1)
    }
  }
})
