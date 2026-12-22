import { expect, test, type Page } from '@playwright/test'

// Weekly goals, private measurements and the import, each for a person of its own.
const button = (page: Page, name: string | RegExp) => page.getByRole('button', { name, exact: typeof name === 'string' })
const tab = (page: Page, name: string) => page.getByRole('navigation').getByRole('button', { name })

async function person(page: Page, name: string, more = {}) {
  const answer = await page.request.post('api/people', { data: { name, colour: '#338ced', ...more } })
  expect(answer.ok(), await answer.text()).toBe(true)
  return (await answer.json()).id as number
}

const openAs = async (page: Page, id: number) => {
  await page.addInitScript((id) => localStorage.setItem('fitness-person', String(id)), id)
  await page.goto('')
}

/** Logs in to Home Assistant as someone, as the real Supervisor passes it on. */
const login = (page: Page, id: string, baseURL: string) =>
  page.context().addCookies([{ name: 'login', value: encodeURIComponent(`${id}:${id}`), url: new URL(baseURL).origin }])

test('a weekly goal shows a ring that fills with the log', async ({ page }) => {
  await openAs(page, await person(page, 'Gwen'))
  await expect(page.getByRole('region', { name: 'Exercises' })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Weekly goals' })).toHaveCount(0)

  await tab(page, 'Settings').tap()
  await page.getByRole('switch', { name: /Weekly goals/ }).tap()
  const goal = (name: string) => page.getByRole('list', { name: 'Weekly goals' }).getByLabel(name, { exact: true })
  await goal('Push-ups').fill('40')
  await goal('Plank').fill('2.5')
  await goal('Squats').fill('ten')
  await goal('Crunches').focus()
  await expect(page.getByText('Enter a whole number above 0.')).toBeVisible()

  await tab(page, 'Today').tap()
  const rings = page.getByRole('region', { name: 'Weekly goals' })
  await expect(rings.getByRole('listitem')).toHaveCount(2)
  await expect(rings).toContainText('0:00 of 2:30')
  await rings.getByRole('button', { name: /Push-ups/ }).tap()
  await page.getByLabel('Set 1').fill('25')
  await button(page, 'Save 25 reps').tap()
  await expect(rings.getByRole('button', { name: 'Push-ups: 62%, 25 of 40' })).toContainText('15 to go')

  // Switched off, the rings go and the goals wait.
  await tab(page, 'Settings').tap()
  await page.getByRole('switch', { name: /Weekly goals/ }).tap()
  await expect(goal('Push-ups')).toHaveCount(0)
  await page.getByRole('switch', { name: /Weekly goals/ }).tap()
  await expect(goal('Push-ups')).toHaveValue('40')
  await expect(goal('Plank')).toHaveValue('2.5')
})

test('measurements are only for the login of their owner', async ({ page, browser, baseURL }) => {
  const id = await person(page, 'Nell')
  await login(page, 'nell', baseURL!)
  expect((await page.request.put('api/me', { data: { person_id: id } })).ok()).toBe(true)
  await page.goto('')
  await tab(page, 'Progress').tap()
  await expect(page.getByRole('region', { name: 'Records' })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Measurements' })).toHaveCount(0)

  await tab(page, 'Settings').tap()
  await page.getByRole('switch', { name: /Weight and waist/ }).tap()
  await expect(page.getByRole('switch', { name: /Weight and waist/ })).toBeChecked()
  await tab(page, 'Progress').tap()
  const card = page.getByRole('region', { name: 'Measurements' })
  await card.getByRole('button', { name: 'Add measurements' }).tap()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Weight, kg').fill('8')
  await dialog.getByRole('button', { name: 'Save' }).tap()
  await expect(dialog.getByRole('alert')).toContainText('from 20 to 400')
  await dialog.getByLabel('Weight, kg').fill('71,4')
  await dialog.getByLabel('Waist, cm').fill('80')
  await dialog.getByRole('button', { name: 'Save' }).tap()
  await expect(card).toContainText('71.4 kg')
  await expect(card).toContainText('80.0 cm')
  await button(page, 'Undo').tap()
  await expect(card).toContainText('Your trend starts with the first entry')

  // Someone else, in their own browser.
  const other = await (await browser.newContext({ baseURL, hasTouch: true, viewport: { width: 390, height: 844 } })).newPage()
  await login(other, 'noah', baseURL!)
  const noah = await person(other, 'Noah')
  expect((await other.request.put('api/me', { data: { person_id: noah } })).ok()).toBe(true)
  expect((await other.request.get(`api/people/${id}/body`)).status()).toBe(403)
  await other.goto('')
  await button(other, 'Nell').tap()
  await tab(other, 'Settings').tap()
  await expect(other.getByRole('switch', { name: /Weight and waist/ })).toBeDisabled()
  await expect(other.getByText('only Nell can turn this on')).toBeVisible()
  await tab(other, 'Progress').tap()
  await expect(other.getByRole('region', { name: 'Records' })).toBeVisible()
  await expect(other.getByRole('region', { name: 'Measurements' })).toHaveCount(0)
  await other.context().close()
})

test('an import shows what it would change and can be undone', async ({ page }) => {
  const id = await person(page, 'Ivy', { step_sensor: 'sensor.example_imported' })
  expect((await page.request.put(`api/people/${id}/days/2026-11-02`, { data: { steps: 4000 } })).ok()).toBe(true)
  await openAs(page, id)
  await tab(page, 'Settings').tap()
  await button(page, 'Import past days for Ivy').tap()
  const dialog = page.getByRole('dialog')
  const choose = (name: string, text: string) =>
    dialog.getByLabel('Choose the exported file').setInputFiles({ name, mimeType: 'text/csv', buffer: Buffer.from(text) })
  await choose('wrong.csv', 'a,b\n1,2\n')
  await expect(dialog.getByRole('alert')).toContainText('The first line must name the columns')
  await choose('mine.csv', 'date,steps,distance_km,sleep_minutes\n2026-11-01,8000,6,400\n2026-11-02,9000,6.5,410\n2026-11-03,10000,7,420\n')
  await expect(dialog).toContainText('3 days')
  await expect(dialog).toContainText('5 empty values will be filled')
  await expect(dialog.getByLabel(/you corrected by hand/)).not.toBeChecked()
  // Sleep is off without a sensor for it.
  await expect(dialog.getByRole('checkbox', { name: /Sleep/ })).not.toBeChecked()
  await dialog.getByRole('button', { name: 'Import 5 values' }).tap()
  await expect(dialog).toHaveCount(0)
  await expect(page.getByRole('list', { name: 'Imports' })).toContainText('CSV file')
  const days = async () =>
    (await (await page.request.get(`api/people/${id}/days?from=2026-11-01&to=2026-11-03`)).json()).days.map((d: { steps: number }) => d.steps)
  expect(await days()).toEqual([10000, 4000, 8000])

  await button(page, 'Undo the import from CSV file').tap()
  await button(page, 'Undo import').tap()
  await expect(page.getByText('is undone')).toBeVisible()
  expect(await days()).toEqual([null, 4000, null])
})
