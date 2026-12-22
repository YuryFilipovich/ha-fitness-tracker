import { expect, test, type BrowserContext } from '@playwright/test'

// These steps build on each other, like a first evening with the app.
test.describe.configure({ mode: 'serial' })

async function logIn(context: BrowserContext, baseURL: string, login: string) {
  await context.addCookies([{ name: 'login', value: encodeURIComponent(login), url: new URL(baseURL).origin }])
}

test('the first login adds a person with goal and sensors', async ({ page, context, baseURL }) => {
  const problems: string[] = []
  page.on('pageerror', (e) => problems.push(e.message))
  page.on('response', (r) => r.status() >= 400 && problems.push(`${r.status()} ${r.url()}`))

  await logIn(context, baseURL!, 'user-1:Zoë')
  await page.goto('')
  await expect(page.getByLabel('Name')).toHaveValue('Zoë')
  await page.getByLabel(/Step goal/).fill('5 000 000')
  await page.getByLabel('Steps sensor').fill('sensor.example_steps')
  await expect(page.getByText('Now: 240 steps')).toBeVisible()
  await page.getByRole('button', { name: 'Save person' }).click()

  await expect(page.getByRole('navigation')).toBeVisible()
  await page.reload()
  await page.getByRole('button', { name: 'Settings' }).click()
  await expect(page.getByText('5,000,000 steps in')).toBeVisible()
  await expect(page.getByText('The app opens on Zoë.')).toBeVisible()
  expect(problems).toEqual([])
})

test('a second login gets its own person', async ({ page, context, baseURL }) => {
  await logIn(context, baseURL!, 'user-2:Bob')
  await page.goto('')
  await expect(page.getByText('Who is using this app?')).toBeVisible()
  // A profile that belongs to another login cannot be taken.
  await page.getByRole('button', { name: 'Zoë' }).click()
  await expect(page.getByRole('alert')).toContainText('belongs to another Home Assistant login')
  await page.getByRole('button', { name: 'I am someone else' }).click()
  await page.getByRole('button', { name: 'Save person' }).click()

  await expect(page.getByRole('button', { name: 'Bob', pressed: true })).toBeVisible()
  await page.getByRole('button', { name: 'Zoë' }).click()
  await expect(page.getByRole('button', { name: 'Zoë', pressed: true })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('button', { name: 'Bob', pressed: true })).toBeVisible()
})

test('editing keeps the sensors and can switch the goal off', async ({ page, context, baseURL }) => {
  await logIn(context, baseURL!, 'user-1:Zoë')
  await page.goto('')
  await page.getByRole('button', { name: 'Settings' }).click()
  await page.getByRole('button', { name: 'Edit Zoë' }).click()
  await expect(page.getByLabel('Steps sensor')).toHaveValue('sensor.example_steps')
  await page.getByLabel(/Step goal/).fill('')
  await page.getByRole('button', { name: 'Save person' }).click()
  await expect(page.getByText('No step goal · steps are automatic')).toBeVisible()
})

test('without a login the phone remembers the person', async ({ page }) => {
  await page.goto('')
  await page.getByRole('button', { name: 'Bob' }).click()
  await expect(page.getByRole('navigation')).toBeVisible()
  await page.reload()
  await expect(page.getByRole('button', { name: 'Bob', pressed: true })).toBeVisible()
})

test('a lost connection keeps what was typed', async ({ page, context, baseURL }) => {
  await logIn(context, baseURL!, 'user-1:Zoë')
  await page.goto('')
  await page.getByRole('button', { name: 'Settings' }).click()
  await page.getByRole('button', { name: 'Add a person' }).click()
  await page.getByLabel('Name').fill('Cid')
  await context.setOffline(true)
  await page.getByRole('button', { name: 'Save person' }).click()
  await expect(page.getByRole('alert')).toHaveText('No connection to Home Assistant.')
  await expect(page.getByLabel('Name')).toHaveValue('Cid')
  await context.setOffline(false)
  await page.getByRole('button', { name: 'Save person' }).click()
  await expect(page.getByText('Cid', { exact: true }).first()).toBeVisible()
})

test('sensors with other names and units are explained and saved', async ({ page, context, baseURL }) => {
  await logIn(context, baseURL!, 'user-2:Bob')
  await page.goto('')
  await page.getByRole('button', { name: 'Settings' }).click()
  await page.getByRole('button', { name: 'Edit Bob' }).click()
  await page.getByLabel('Distance sensor').fill('sensor.example_power')
  await expect(page.getByText('This sensor has the unit “W”')).toBeVisible()
  await page.getByLabel('Distance sensor').fill('sensor.example_miles')
  await expect(page.getByText('Now: 1 mi, saved in km')).toBeVisible()
  await page.getByLabel('Sleep sensor').fill('sensor.example_hours')
  await expect(page.getByText('Now: 7.5 h, saved in min')).toBeVisible()
  await page.getByLabel('Steps sensor').fill('sensor.not_there')
  await expect(page.getByText('Home Assistant has no sensor with this name.')).toBeVisible()
  await page.getByLabel('Steps sensor').fill('')
  await page.getByRole('button', { name: 'Save person' }).click()
  await page.getByRole('button', { name: 'Edit Bob' }).click()
  await expect(page.getByLabel('Distance sensor')).toHaveValue('sensor.example_miles')
})
