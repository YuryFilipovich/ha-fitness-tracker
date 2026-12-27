import type { Page } from '@playwright/test'
import { AxeBuilder } from '@axe-core/playwright'
import { seeThrough } from './background'
import { open, openSettings } from './open'
import { expect, test } from './test'

// Every screen has to be readable in both colour schemes and usable with a screen reader and
// a keyboard. It only looks, so it can share the demo of the Wrapped tests.
const pages = ['Today', 'Progress', 'Island', 'Running', 'Days', 'Wrapped', 'Together', 'Journey']

async function check(page: Page, where: string) {
  await page.waitForLoadState('networkidle')
  const found = await new AxeBuilder({ page })
    // The cards of Wrapped scroll too, but the buttons below them do the same for a keyboard.
    .exclude('.track')
    .analyze()
  const said = found.violations.flatMap((v) => v.nodes.map((n) => `${where}: ${v.id} at ${n.target.join(' ')} ${n.any[0]?.message ?? v.help}`))
  expect.soft(said).toEqual([])
  expect.soft(await seeThrough(page), `${where}: what has no background`).toEqual([])
}

for (const colorScheme of ['dark', 'light'] as const)
  for (const width of [390, 1440]) {
    test.describe(`${colorScheme}, ${width} pixels`, () => {
      test.use({ colorScheme, viewport: { width, height: 900 }, contextOptions: { reducedMotion: 'reduce' } })

      test('the pages', async ({ page }) => {
        await page.goto('./')
        await check(page, 'who')
        await page.getByRole('button', { name: 'Anna', exact: true }).click()
        for (const name of pages) {
          await open(page, name)
          await expect(page.getByText('Loading…')).toHaveCount(0)
          await check(page, name)
        }
        await page.getByRole('button', { name: /^Passport/ }).first().click()
        await check(page, 'Passport')
        for (const section of ['Features', 'Exercises', 'Reminders', 'People', 'App'] as const) {
          await openSettings(page, section)
          await check(page, `Settings, ${section}`)
        }
      })

      test('the windows', async ({ page }) => {
        await page.goto('./')
        await page.getByRole('button', { name: 'Anna', exact: true }).click()
        const look = async (name: string) => {
          await expect(page.getByRole('dialog')).toBeVisible()
          await check(page, name)
          await page.keyboard.press('Escape')
          await expect(page.getByRole('dialog')).toBeHidden()
        }
        // The four of these tests share the week, so none of them may mark it as seen.
        await page.route('**/weekly/seen', (route) => route.abort())
        await page.getByRole('button', { name: /^Your week is ready/ }).click()
        await look('week')
        await page.getByRole('button', { name: '+ Your own exercise' }).click()
        await look('own exercise')
        await page.locator('li').getByRole('button', { name: /^(Run|Another run).*Add/ }).click()
        await look('run')
        await page.getByRole('button', { name: /^Squats/ }).click()
        await check(page, 'exercise form')
        await open(page, 'Running')
        await page.getByRole('button', { name: /^Add (a|another) race/ }).click()
        await look('race')
        await open(page, 'Together')
        await page.getByRole('button', { name: 'New challenge' }).click()
        await look('challenge')
        await open(page, 'Journey')
        await page.getByRole('button', { name: /New journey|Start a journey/ }).first().click()
        await look('journey')
        await openSettings(page, 'People')
        await page.getByRole('button', { name: /^Edit/ }).first().click()
        await check(page, 'person form')
        // The demo has no Home Assistant, so the list gets its sensor here.
        await page.route('**/api/sensors', (route) => route.fulfill({ json: [{ entity_id: 'sensor.example', name: 'Example', state: '1', unit: '', distance: false, sleep: false }] }))
        await page.getByRole('button', { name: 'Cancel' }).click()
        await page.getByRole('button', { name: /^Edit/ }).first().click()
        await page.getByLabel('Sleep sensor').fill('exam')
        await expect(page.getByRole('listbox')).toBeVisible()
        await check(page, 'sensor list')
      })

      test('what lies over the page has a background', async ({ page }) => {
        const solid = async (where: string) => expect.soft(await seeThrough(page), where).toEqual([])
        await page.goto('./')
        await page.getByRole('button', { name: 'Anna', exact: true }).click()
        await open(page, 'Progress')
        await page.locator('[data-part=chart] svg').first().hover()
        await expect(page.locator('.tip')).toBeVisible()
        await solid('value in a graph')
        await open(page, 'Together')
        await page.getByRole('button', { name: 'New challenge' }).click()
        const measure = page.getByLabel('What counts')
        await measure.click()
        await solid('open list of a select')
        await page.keyboard.press('ArrowDown')
        await page.keyboard.press('Enter')
        await expect(measure).toHaveValue('steps')
        await page.getByRole('button', { name: 'Close' }).click()
        await open(page, 'Island')
        await page.getByRole('button', { name: 'Larger picture' }).click()
        await expect(page.locator('.scene.large')).toBeVisible()
        await solid('large island')
      })
    })
  }

test('everything on Today can be reached with the keyboard', async ({ page, browserName }) => {
  test.skip(browserName === 'webkit', 'Safari leaves buttons out of the Tab order until its own setting is on.')
  await page.goto('./')
  await page.getByRole('button', { name: 'Anna', exact: true }).click()
  await page.waitForLoadState('networkidle')
  const all = await page.locator('button:visible:not(:disabled), a:visible, input:visible, select:visible').count()
  const seen = new Set<number>()
  for (let i = 0; i < all * 2 && seen.size < all; i++) {
    await page.keyboard.press('Tab')
    const at = await page.evaluate(() => {
      const at = document.activeElement!
      const box = at.closest('label') ?? at
      // The outline that shows where the keyboard is.
      const shown = [at, box].some((e) => getComputedStyle(e).outlineStyle !== 'none' || getComputedStyle(e).boxShadow !== 'none')
      if (at !== document.body && !shown) throw new Error(`No outline on ${at.outerHTML.slice(0, 200)}`)
      return [...document.querySelectorAll('button, a, input, select')].indexOf(at)
    })
    if (at >= 0) seen.add(at)
  }
  expect(seen.size).toBe(all)
})
