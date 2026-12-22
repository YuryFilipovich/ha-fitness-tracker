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
