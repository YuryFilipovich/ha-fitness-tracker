import { expect, savedName, test, type Page } from './test'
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

test('a treasure is opened once and gives a find a star', async ({ page }) => {
  await visit(page, 'Wanda')
  await expect(part(page, 'island-card')).toContainText('A treasure is waiting')
  await open(page, 'Island')
  const hunt = part(page, 'island-hunt')
  await expect(hunt).toContainText(/this week|in one day|on \d days?/)
  const stars = async () => (await (await page.request.get('api/people/1/island')).json()).finds.reduce((sum: number, f: { dates: string[] }) => sum + f.dates.length, 0)
  const before = await stars()
  const waiting = Number((await hunt.getByRole('button').textContent())!.match(/\((\d+) waiting/)![1])
  await hunt.getByRole('button').click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('button', { name: 'Open it' }).click()
  await expect(dialog.getByRole('heading', { level: 3 })).toContainText(/New on your island|A star for|bigger/)
  await expect(dialog).toContainText(`(${waiting - 1} waiting)`)
  expect(await stars()).toBe(before + 1)
  await dialog.getByRole('button', { name: 'Show it on the island' }).click()
  await expect(dialog).toBeHidden()
  await expect(part(page, 'island').getByRole('status')).toContainText('star')
  await page.reload()
  await open(page, 'Island')
  await expect(hunt.getByRole('button')).toContainText(waiting > 2 ? `(${waiting - 1} waiting)` : 'Open')
})

test('the picture is saved as an image', async ({ browser }) => {
  const page = await browser.newPage({ baseURL: 'http://127.0.0.1:8093/', hasTouch: false, isMobile: false, viewport: { width: 1200, height: 800 } })
  await visit(page, 'Remy')
  await open(page, 'Island')
  const [file] = await Promise.all([page.waitForEvent('download'), page.getByRole('button', { name: 'Save picture' }).click()])
  expect(savedName(file)).toBe('Island 2027-03-20.png')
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

test('the drawing moves less while nobody touches the page, and rests when it is left open', async ({ page }) => {
  await page.clock.install({ time: new Date('2027-03-20T12:00:00+01:00') })
  await page.addInitScript(() => {
    const clear = CanvasRenderingContext2D.prototype.clearRect
    const counted = window as unknown as { pictures: number }
    counted.pictures = 0
    CanvasRenderingContext2D.prototype.clearRect = function (...a) {
      if (this.canvas.closest('[data-part=island-scene]')) counted.pictures++
      clear.apply(this, a)
    }
  })
  /** Pictures drawn in the next five seconds. */
  const pictures = async () => {
    const count = () => page.evaluate(() => (window as unknown as { pictures: number }).pictures)
    const before = await count()
    await page.clock.runFor(5000)
    return (await count()) - before
  }
  await visit(page, 'Remy')
  await open(page, 'Island')
  await part(page, 'island-scene').scrollIntoViewIfNeeded()
  await page.mouse.move(100, 300)
  await expect.poll(pictures).toBeGreaterThan(90)
  await page.clock.fastForward(61_000)
  const slower = await pictures()
  expect(slower).toBeGreaterThan(40)
  expect(slower).toBeLessThan(60)
  await page.clock.fastForward(600_000)
  // The light of the day is still followed, once a minute.
  expect(await pictures()).toBeLessThan(3)
  await page.mouse.move(120, 320)
  expect(await pictures()).toBeGreaterThan(90)
})
