import { expect, test, type Page } from '@playwright/test'
import { readFile } from 'node:fs/promises'

async function open(page: Page, person: string) {
  await page.goto('')
  await page.getByRole('button', { name: person }).click()
  // The day after the year ended, Today points to it.
  await page.getByRole('button', { name: 'Your 2027 Wrapped is ready' }).click()
}

test('the finished year is a story from cover to finale', async ({ page }) => {
  const problems: string[] = []
  page.on('pageerror', (e) => problems.push(e.message))
  await open(page, 'Anna')
  await expect(page.getByRole('heading', { name: '2027 Wrapped' })).toBeVisible()
  await expect(page.getByRole('img', { name: /^Anna 2027. One line/ })).toBeInViewport()
  await expect(page.getByText('final cards')).toHaveCount(0)

  const back = page.getByRole('button', { name: 'Back' })
  const next = page.getByRole('button', { name: 'Next' })
  await expect(back).toBeDisabled()
  const cards = await page.getByRole('button', { name: /^Card \d/ }).count()
  expect(cards).toBe(14)
  for (let i = 2; i <= cards; i++) {
    await next.click()
    await expect(page.getByRole('button', { name: `Card ${i} of` })).toHaveAttribute('aria-current', 'true')
  }
  await expect(next).toBeDisabled()
  await expect(page.getByRole('img', { name: /steps.*kilometres/ })).toBeInViewport()
  await page.keyboard.press('ArrowLeft')
  await expect(page.getByRole('button', { name: 'Card 13 of' })).toHaveAttribute('aria-current', 'true')
  expect(problems).toEqual([])
})

test('no text leaves its card', async ({ page }) => {
  await open(page, 'Anna')
  await expect(page.locator('.track svg')).toHaveCount(14)
  await page.evaluate(() => document.fonts.ready)
  const outside = await page.locator('.track svg text').evaluateAll((all) =>
    (all as SVGTextElement[])
      .filter((t) => t.textContent!.trim())
      .filter((t) => {
        const b = t.getBBox()
        return b.x < 60 || b.x + b.width > 1020
      })
      .map((t) => t.textContent),
  )
  expect(outside).toEqual([])
})

test('another year can be chosen', async ({ page }) => {
  await page.route('**/api/people/1/wrapped', async (route) => {
    const response = await route.fetch()
    await route.fulfill({ response, json: { ...(await response.json()), years: [2028, 2027] } })
  })
  await open(page, 'Anna')
  const asked = page.waitForRequest('**/api/people/1/wrapped?year=2028')
  await page.getByLabel('Year').selectOption('2028')
  await asked
})

test('the tab appears on 15 December 2027', async ({ page }) => {
  let today = '2027-12-14'
  await page.route('**/api/people/1/progress', async (route) => {
    // Without the tag the app always sends the full answer.
    const { 'if-none-match': _, ...headers } = route.request().headers()
    const response = await route.fetch({ headers })
    await route.fulfill({ response, json: { ...(await response.json()), today } })
  })
  // Every answer has to be there before the page is loaded again, or its handler fails.
  const answered = () => page.waitForResponse('**/api/people/1/progress')
  await page.goto('')
  await Promise.all([answered(), page.getByRole('button', { name: 'Anna' }).click()])
  await Promise.all([answered(), page.getByRole('button', { name: 'Progress' }).click()])
  await expect(page.getByRole('heading').first()).toBeVisible()
  await expect(page.getByRole('button', { name: 'Wrapped' })).toHaveCount(0)
  today = '2027-12-15'
  await page.reload()
  await expect(page.getByRole('button', { name: 'Your 2027 Wrapped is ready' })).toBeVisible()
  await page.getByRole('button', { name: 'Progress' }).click()
  await expect(page.getByRole('button', { name: 'Wrapped' })).toBeVisible()
})

test('someone without records sees what to expect', async ({ page }) => {
  await open(page, 'Cleo')
  await expect(page.getByText('Nothing recorded in 2027 yet')).toBeVisible()
})

test('on a phone without a share sheet the image is shown for saving', async ({ page }) => {
  await page.addInitScript(() => Object.defineProperty(navigator, 'canShare', { value: undefined }))
  await open(page, 'Anna')
  await page.getByRole('button', { name: 'Save image' }).click()
  await expect(page.getByRole('dialog')).toContainText('Touch and hold')
  await page.getByRole('button', { name: 'Done' }).click()
  await expect(page.getByRole('dialog')).toHaveCount(0)
})

test.describe('on a PC', () => {
  test.use({ viewport: { width: 1440, height: 900 }, hasTouch: false, isMobile: false })

  test('a card is saved as a full-size PNG', async ({ page }) => {
    await open(page, 'Anna')
    const [download] = await Promise.all([
      page.waitForEvent('download'),
      page.getByRole('button', { name: 'Save image' }).click(),
    ])
    expect(download.suggestedFilename()).toBe('Anna 2027 01 cover.png')
    const png = await readFile(await download.path())
    expect([png.readUInt32BE(16), png.readUInt32BE(20)]).toEqual([1080, 1350])
  })

  test('card and buttons fit the window', async ({ page }) => {
    await open(page, 'Anna')
    await expect(page.locator('.slide.active')).toBeInViewport({ ratio: 1 })
    await expect(page.getByRole('button', { name: 'Save image' })).toBeInViewport({ ratio: 1 })
  })
})
