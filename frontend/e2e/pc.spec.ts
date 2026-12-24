import { expect, test } from './test'
import { open, openSettings } from './open'

test('on a PC the form opens beside the list and works with the keyboard', async ({ page }) => {
  await page.goto('')
  await page.getByRole('button', { name: 'Ben' }).click()
  await page.getByLabel('Other day').fill('2026-02-03')
  await expect(page.locator('label.active')).toBeVisible()
  const card = (name: string) => page.locator('li button').filter({ has: page.getByText(name, { exact: true }) })
  await card('Squats').click()
  await expect(card('Crunches')).toBeVisible()
  await expect(page.getByLabel('Set 1')).toBeFocused()
  await page.keyboard.type('30')

  // Another exercise can be opened directly. The typed number is kept.
  await card('Dead bugs').click()
  await expect(page.getByLabel('Set 1')).toHaveValue('')
  await card('Squats').click()
  await expect(page.getByLabel('Set 1')).toHaveValue('30')
  await page.keyboard.press('Enter')
  await expect(card('Squats')).toContainText('30')
  await expect(page.getByRole('button', { name: 'Close' })).toBeHidden()
})

test('the screens use the width, at several window sizes', async ({ page }) => {
  await page.goto('')
  await page.getByRole('button', { name: 'Anna' }).click()
  for (const width of [720, 900, 1100, 1293, 1440, 1920]) {
    await page.setViewportSize({ width, height: 900 })
    for (const name of ['Today', 'Progress', 'Island', 'Running', 'Days', 'Settings']) {
      if (name === 'Settings') await openSettings(page)
      else await open(page, name)
      expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0)
      const main = (await page.locator('main').boundingBox())!
      expect(Math.abs(main.x - (width - main.x - main.width))).toBeLessThanOrEqual(1) // equal margins
    }
  }
  await page.getByRole('navigation').getByRole('button', { name: 'Progress' }).click()
  const box = await page.getByRole('region', { name: 'Records' }).boundingBox()
  expect(box!.width).toBeGreaterThan(1200)
})

test('a day in the calendar opens for editing', async ({ page }) => {
  await page.goto('')
  await page.getByRole('button', { name: 'Anna' }).click()
  await page.getByRole('navigation').getByRole('button', { name: 'Progress' }).click()
  const cells = page.getByRole('region', { name: 'Active days' }).getByRole('button')
  const first = (await cells.first().getAttribute('aria-label'))!
  expect(first).toContain('1 Jan')
  // On 1 January itself the first cell is today, which opens Today instead.
  test.skip((await cells.count()) === 1)
  await cells.first().click()
  await expect(page.getByLabel('Steps')).toBeVisible()
})

test('the exercise graph is as tall as the list and only moves beside a very long one', async ({ page }) => {
  let count = 8
  let filled = false
  await page.route('**/api/people/*/progress', async (route) => {
    // Without this header the answer could be an empty "not changed".
    const headers = { ...route.request().headers() }
    delete headers['if-none-match']
    const response = await route.fetch({ headers })
    const body = await response.json()
    const pattern = body.exercises[0]
    body.exercises = Array.from({ length: count }, (_, i) => ({
      ...pattern,
      id: 1000 + i,
      slug: `test-${i}`,
      name: `Exercise ${i + 1}`,
      days: filled ? { [body.today]: 10 + i } : {},
    }))
    await route.fulfill({ response, json: body })
  })
  await page.goto('')
  await page.getByRole('button', { name: 'Anna' }).click()
  const list = page.getByRole('group', { name: 'Exercise', exact: true })
  const graph = page.locator('.exercises > section')
  const boxes = async () => ({ list: (await list.boundingBox())!, graph: (await graph.boundingBox())! })

  for (filled of [false, true]) {
    for (count of [2, 3, 4, 5, 8, 9, 15]) {
      await page.reload()
      await open(page, 'Progress')
      await expect(list.getByRole('button')).toHaveCount(count)
      const before = await boxes()
      expect(Math.abs(before.list.y - before.graph.y)).toBeLessThanOrEqual(1)
      expect(Math.abs(before.list.height - before.graph.height)).toBeLessThanOrEqual(1)
      if (filled) {
        // The drawing itself fills the card, and the table does not change its height.
        const drawing = (await graph.locator('svg').boundingBox())!
        expect(before.graph.y + before.graph.height - drawing.y - drawing.height).toBeLessThan(30)
        await graph.getByRole('button', { name: 'Table' }).click()
        expect((await boxes()).graph.height).toBeCloseTo(before.graph.height, 0)
      }
      // Scrolled past the top, both still go together.
      await list.evaluate((e) => scrollBy(0, e.getBoundingClientRect().bottom - 200))
      const after = await boxes()
      expect(Math.abs(after.list.y - after.graph.y)).toBeLessThanOrEqual(1)
    }
  }

  // With more exercises than fit in the window, the last one still shows its graph.
  count = 30
  await page.reload()
  await open(page, 'Progress')
  await list.getByRole('button').last().click()
  await expect(graph.getByRole('heading')).toHaveText('Exercise 30')
  await expect(graph).toBeInViewport({ ratio: 0.5 })
  const end = await boxes()
  expect(end.graph.height).toBeLessThan(700)
  expect(end.graph.y - end.list.y).toBeGreaterThan(200)
})
