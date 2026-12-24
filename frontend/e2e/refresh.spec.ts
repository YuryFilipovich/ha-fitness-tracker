import { expect, test, type Page } from './test'

type Watched = { answers: number[]; changes: number }

/**
 * Lets the page's own minutes pass, and counts what it asks for. The page itself is asked,
 * because Playwright reports a 304 as a 200 in WebKit.
 */
async function watch(page: Page) {
  await page.addInitScript(() => {
    const watched: Watched = { answers: [], changes: 0 }
    Object.assign(window, { watched })
    const real = window.fetch
    window.fetch = async (...args) => {
      const answer = await real(...args)
      if (String(args[0]).endsWith('/progress')) watched.answers.push(answer.status)
      return answer
    }
  })
  await page.clock.install()
  await page.goto('')
  await page.getByRole('button', { name: 'Uma' }).click()
  await page.getByRole('button', { name: 'Progress', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Records' })).toBeVisible()
  await page.waitForLoadState('networkidle')
}
const read = (page: Page) => page.evaluate(() => (window as unknown as { watched: Watched }).watched)
const forget = (page: Page) => page.evaluate(() => void ((window as unknown as { watched: Watched }).watched.answers.length = 0))

const show = (page: Page, state: 'hidden' | 'visible') =>
  page.evaluate((state) => {
    Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => state })
    document.dispatchEvent(new Event('visibilitychange'))
  }, state)

test('an unchanged refresh is neither sent nor drawn again', async ({ page }) => {
  await watch(page)
  await forget(page)
  await page.evaluate(() => {
    const { watched } = window as unknown as { watched: Watched }
    new MutationObserver((list) => (watched.changes += list.length)).observe(document.body, {
      subtree: true,
      childList: true,
      attributes: true,
      characterData: true,
    })
  })
  await page.clock.runFor(61_000)
  await expect.poll(async () => (await read(page)).answers).toEqual([304])
  expect((await read(page)).changes).toBe(0)
})

test('a hidden page asks for nothing and catches up when shown', async ({ page }) => {
  await watch(page)
  await show(page, 'hidden')
  await forget(page)
  await page.clock.runFor(600_000)
  expect((await read(page)).answers).toEqual([])
  await show(page, 'visible')
  await expect.poll(async () => (await read(page)).answers.length).toBe(1)
})

test('a changed setting is read once and closes nothing', async ({ page }) => {
  await watch(page)
  await page.getByRole('button', { name: 'Settings' }).click()
  const running = page.getByRole('switch', { name: 'Running' })
  await expect(running).toBeVisible()
  await page.waitForLoadState('networkidle')
  await forget(page)
  await running.click()
  await expect.poll(async () => (await read(page)).answers.length).toBe(1)
  // The switches of the other parts stay on the screen meanwhile.
  await expect(page.getByRole('switch', { name: 'Virtual journeys' })).toBeVisible()
  await running.click()
  await expect.poll(async () => (await read(page)).answers.length).toBe(2)
  await page.waitForLoadState('networkidle')
  expect((await read(page)).answers).toHaveLength(2)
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
  let gone = true
  await page.route('**/assets/Progress-*.js', (route) => (gone ? route.fulfill({ status: 404, body: '' }) : route.continue()))
  await page.goto('')
  await page.getByRole('button', { name: 'Uma' }).click()
  await page.getByRole('button', { name: 'Progress', exact: true }).click()
  await expect(page.getByText('This page could not be loaded.')).toBeVisible()
  // Only the page that is loaded again finds them. Safari would also mend the old one by itself.
  page.once('framenavigated', () => (gone = false))
  await page.getByRole('button', { name: 'Load the app again' }).click()
  await expect(page.locator('.app[data-tab=today]')).toBeVisible()
  await page.getByRole('button', { name: 'Progress', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Records' })).toBeVisible()
})
