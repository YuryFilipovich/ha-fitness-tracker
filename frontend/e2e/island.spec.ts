import { expect, test, type Page } from '@playwright/test'
import { open, openSettings, tab } from './open'

// The people of the demo: Wanda walks, Remy runs and Stella trains.
async function visit(page: Page, name: string, path = '') {
  await page.goto(path)
  await page.getByRole('button', { name }).first().click()
}
const part = (page: Page, name: string) => page.locator(`[data-part='${name}']`)

test('before 1 January the island is announced, and nothing counts yet', async ({ page }) => {
  await visit(page, 'Stella', 'http://127.0.0.1:8094/')
  await expect(part(page, 'island-card')).toContainText('2 days to go')
  await part(page, 'island-card').click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Stella’s 2027 island')
  await expect(part(page, 'island')).toContainText('2 days to go')
  await expect(part(page, 'island-finds').getByRole('listitem')).not.toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Watch it grow' })).toBeHidden()
  await expect(part(page, 'island-buildings')).toBeHidden()
})

test('the days of an island can be watched and moved through', async ({ page }) => {
  await visit(page, 'Remy')
  await open(page, 'Island')
  const day = page.getByRole('slider', { name: 'Day' })
  await expect(day).toHaveValue('78')
  await day.fill('0')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Remy’s 2027 island')
  await expect(part(page, 'island')).toContainText('1 Jan')
  await page.getByRole('button', { name: 'Watch it grow' }).click()
  await expect.poll(async () => Number(await day.inputValue())).toBeGreaterThan(3)
  await page.getByRole('button', { name: 'Stop' }).click()
  await expect(page.getByRole('button', { name: 'Watch it grow' })).toBeVisible()
  const stopped = Number(await day.inputValue())
  expect(stopped).toBeLessThan(78)
  await page.waitForTimeout(200)
  expect(Number(await day.inputValue())).toBe(stopped)
})

test('a building shows what made it and can look different', async ({ page }) => {
  await visit(page, 'Stella')
  await open(page, 'Island')
  const row = part(page, 'island-buildings').getByRole('button', { name: /Push-ups/ })
  await expect(row).toContainText('Fortress')
  await row.click()
  await expect(part(page, 'island').getByRole('status')).toContainText('Built by Push-ups')
  await page.getByRole('button', { name: 'Change the building' }).click()
  await page.getByRole('dialog').getByRole('button', { name: 'Windmill' }).click()
  await expect(page.getByRole('dialog')).toBeHidden()
  await expect(row).toContainText('Windmill')
  await page.reload()
  await open(page, 'Island')
  await expect(row).toContainText('Windmill')
})

test('things on the drawing answer a tap, also with the keyboard', async ({ page }) => {
  await visit(page, 'Stella')
  await open(page, 'Island')
  const drawing = part(page, 'island-scene').locator('canvas').last()
  const box = (await drawing.boundingBox())!
  await drawing.click({ position: { x: box.width / 2, y: box.height / 2 } })
  const about = part(page, 'island').getByRole('status')
  await expect(about).toBeVisible()
  await about.getByRole('button', { name: 'Close' }).click()
  await expect(about).toBeHidden()
  await part(page, 'island-finds').getByRole('button', { name: /whale/i }).press('Enter')
  await expect(about).toContainText(/whale/i)
  await about.getByRole('button', { name: 'Open this day' }).click()
  await expect(page.getByLabel('Steps')).toBeVisible()
})

test('the picture is saved as an image', async ({ browser }) => {
  const page = await browser.newPage({ baseURL: 'http://127.0.0.1:8093/', hasTouch: false, isMobile: false, viewport: { width: 1200, height: 800 } })
  await visit(page, 'Remy')
  await open(page, 'Island')
  const [file] = await Promise.all([page.waitForEvent('download'), page.getByRole('button', { name: 'Save picture' }).click()])
  expect(file.suggestedFilename()).toBe('Island 2027-03-20.png')
  await page.close()
})

test('a neighbour can be visited', async ({ page }) => {
  await visit(page, 'Remy')
  await open(page, 'Island')
  await part(page, 'island-neighbours').getByRole('button', { name: /Stella/ }).click()
  await expect(page.getByText('Stella’s island on day 79 of 2027')).toBeVisible()
})

test('the island can be switched off and comes back as it was', async ({ page }) => {
  await visit(page, 'Wanda')
  await expect(part(page, 'island-card')).toBeVisible()
  const toggle = part(page, 'island-switch').getByRole('switch')
  await openSettings(page)
  await toggle.click()
  await expect(toggle).not.toBeChecked()
  await tab(page, 'Today').click()
  await expect(part(page, 'steps')).toBeVisible()
  await expect(part(page, 'island-card')).toBeHidden()
  await tab(page, 'Progress').first().click()
  await expect(tab(page, 'Island')).toBeHidden()
  await openSettings(page)
  await toggle.click()
  await expect(toggle).toBeChecked()
  await tab(page, 'Today').click()
  await expect(part(page, 'island-card')).toBeVisible()
})
