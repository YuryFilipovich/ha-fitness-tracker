import { expect, test, type Page } from '@playwright/test'

/** Lets the page's own minutes pass, and counts what it asks for. */
async function watch(page: Page) {
  const answers: number[] = []
  page.on('response', (r) => r.url().endsWith('/progress') && answers.push(r.status()))
  await page.clock.install()
  await page.goto('')
  await page.getByRole('button', { name: 'Uma' }).click()
  await page.getByRole('button', { name: 'Progress', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Records' })).toBeVisible()
  await page.waitForLoadState('networkidle')
  return answers
}

const show = (page: Page, state: 'hidden' | 'visible') =>
  page.evaluate((state) => {
    Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => state })
    document.dispatchEvent(new Event('visibilitychange'))
  }, state)

test('an unchanged refresh is neither sent nor drawn again', async ({ page }) => {
  const answers = await watch(page)
  answers.length = 0
  await page.evaluate(() => {
    const seen = { changes: 0 }
    new MutationObserver((list) => (seen.changes += list.length)).observe(document.body, {
      subtree: true,
      childList: true,
      attributes: true,
      characterData: true,
    })
    Object.assign(window, { seen })
  })
  await page.clock.runFor(61_000)
  await expect.poll(() => answers).toEqual([304])
  expect(await page.evaluate(() => (window as unknown as { seen: { changes: number } }).seen.changes)).toBe(0)
})

test('a hidden page asks for nothing and catches up when shown', async ({ page }) => {
  const answers = await watch(page)
  await show(page, 'hidden')
  answers.length = 0
  await page.clock.runFor(600_000)
  expect(answers).toEqual([])
  await show(page, 'visible')
  await expect.poll(() => answers.length).toBe(1)
})

test('a changed setting is read once and closes nothing', async ({ page }) => {
  const answers = await watch(page)
  await page.getByRole('button', { name: 'Settings' }).click()
  const running = page.getByRole('switch', { name: 'Running' })
  await expect(running).toBeVisible()
  await page.waitForLoadState('networkidle')
  answers.length = 0
  await running.click()
  await expect.poll(() => answers.length).toBe(1)
  // The switches of the other parts stay on the screen meanwhile.
  await expect(page.getByRole('switch', { name: 'Virtual journeys' })).toBeVisible()
  await running.click()
  await expect.poll(() => answers.length).toBe(2)
  await page.waitForLoadState('networkidle')
  expect(answers).toHaveLength(2)
})

test('one part that cannot be read does not hold back the others', async ({ page }) => {
  await page.route('**/api/people/*/weekly', (route) => route.fulfill({ status: 500, json: { error: 'The week is broken.' } }))
  await page.goto('')
  await page.getByRole('button', { name: 'Uma' }).click()
  await expect(page.getByText('The week is broken.')).toBeVisible()
  await page.getByRole('button', { name: 'Progress', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Records' })).toBeVisible()
})

test('a page that did not arrive can be loaded again', async ({ page }) => {
  // As after an update of the app, when the files of the open page are gone.
  await page.route('**/assets/Progress-*.js', (route) => route.fulfill({ status: 404, body: '' }))
  await page.goto('')
  await page.getByRole('button', { name: 'Uma' }).click()
  await page.getByRole('button', { name: 'Progress', exact: true }).click()
  await expect(page.getByText('This page could not be loaded.')).toBeVisible()
  await page.unroute('**/assets/Progress-*.js')
  await page.getByRole('button', { name: 'Load the app again' }).click()
  await page.getByRole('button', { name: 'Uma' }).click()
  await page.getByRole('button', { name: 'Progress', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Records' })).toBeVisible()
})
