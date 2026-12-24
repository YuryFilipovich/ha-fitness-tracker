import type { Page } from '@playwright/test'
import { open } from './open'
import { expect, test } from './test'

// What goes wrong in daily use: a lost connection, an app that restarts, an answer that never
// arrives and a finger that taps twice. The demo has an own copy for these tests, on 2 September 2027.

async function start(page: Page, person = 'Anna') {
  await page.goto('./')
  await page.getByRole('button', { name: person, exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Thursday 2 September', level: 1 })).toBeVisible()
}

type Form = {
  name: string
  /** Opens the form and fills it in. */
  fill: (page: Page) => Promise<void>
  /** The last part of the address it is sent to. */
  path: string
  /** A field that has to keep what was typed. */
  field: (page: Page) => ReturnType<Page['getByLabel']>
  typed: string
  save: string | RegExp
  /** What is there exactly once in the end, whatever happened in between. */
  saved: (page: Page) => Promise<number>
  /** What a second try says when the first one was saved after all. Without this it simply succeeds. */
  again?: string
}

const records = async (page: Page, path: string) => (await page.request.get(`api/people/1/${path}`)).json()
const dialog = (page: Page) => page.getByRole('dialog')

const forms: Form[] = [
  {
    name: 'an exercise',
    fill: async (page) => {
      await page.getByRole('button', { name: /^Dead bugs/ }).click()
      await page.getByLabel('Set 1', { exact: true }).fill('37')
    },
    path: 'dead-bugs',
    field: (page) => page.getByLabel('Set 1', { exact: true }),
    typed: '37',
    save: /^(Save|Try again: save) /,
    saved: async (page) =>
      (await records(page, 'exercise-days/2027-09-02')).exercises.filter((x: { slug: string; log: { sets: number[] } }) => x.slug === 'dead-bugs' && x.log.sets.join() === '37').length,
  },
  {
    name: 'a run',
    fill: async (page) => {
      await page.locator('li').getByRole('button', { name: /^(Run|Another run).*Add/ }).click()
      await page.getByLabel('Distance, km').fill('6.123')
      await page.getByLabel('Minutes').fill('41')
    },
    path: 'runs',
    field: (page) => page.getByLabel('Distance, km'),
    typed: '6.123',
    save: 'Save run',
    saved: async (page) => (await records(page, 'running')).runs.filter((r: { distance_m: number }) => r.distance_m === 6123).length,
  },
  {
    name: 'a race',
    fill: async (page) => {
      await open(page, 'Running')
      await page.getByRole('button', { name: /^Add (a|another) race/ }).click()
      await page.getByLabel('Name').fill('Example city run')
      await dialog(page).getByLabel('Date').fill('2027-10-10')
      await page.getByLabel('Distance, km').fill('12')
    },
    path: 'races',
    field: (page) => dialog(page).getByLabel('Name'),
    typed: 'Example city run',
    save: 'Save race',
    saved: async (page) => (await records(page, 'running')).races.filter((r: { name: string }) => r.name === 'Example city run').length,
  },
  {
    name: 'an exercise of your own',
    fill: async (page) => {
      await page.getByRole('button', { name: '+ Your own exercise' }).click()
      await dialog(page).getByLabel('Name').fill('Rope skips')
    },
    path: 'exercises',
    field: (page) => dialog(page).getByLabel('Name'),
    typed: 'Rope skips',
    save: 'Save exercise',
    saved: async (page) =>
      (await records(page, 'exercise-days/2027-09-02')).exercises.filter((x: { name: string }) => x.name === 'Rope skips').length,
    again: 'There is already an exercise with this name.',
  },
  {
    name: 'a challenge',
    fill: async (page) => {
      await open(page, 'Together')
      await page.getByRole('button', { name: 'New challenge' }).click()
      await dialog(page).getByRole('checkbox', { name: 'Ben' }).check()
      await dialog(page).getByLabel('Name').fill('Example week')
    },
    path: 'challenges',
    field: (page) => dialog(page).getByLabel('Name'),
    typed: 'Example week',
    save: /^Start challenge/,
    saved: async (page) => (await records(page, 'household')).challenges.filter((c: { name: string }) => c.name === 'Example week').length,
  },
]

for (const f of forms) {
  test(`${f.name} survives a stopped app, a lost answer and a double tap`, async ({ page }) => {
    let how: 'stopped' | 'offline' | 'lost' | 'slow' = 'stopped'
    let sent = 0
    await page.route(
      (url) => url.pathname.endsWith(`/${f.path}`),
      async (route) => {
        if (route.request().method() === 'GET') return route.continue()
        sent++
        if (how === 'stopped') return route.fulfill({ status: 502, contentType: 'text/plain', body: '502: Bad Gateway' })
        if (how === 'offline') return route.abort()
        const answer = await route.fetch()
        // Saved, but the phone lost its connection before it heard so.
        if (how === 'lost') return route.abort()
        await new Promise((done) => setTimeout(done, 400))
        return route.fulfill({ response: answer })
      },
    )
    await start(page)
    await f.fill(page)
    const save = page.getByRole('button', { name: f.save }).last()

    await save.click()
    await expect(page.getByRole('alert')).toContainText('The app is not running.')
    await expect(f.field(page)).toHaveValue(f.typed)
    how = 'offline'
    await save.click()
    await expect(page.getByRole('alert')).toContainText('No connection to Home Assistant.')
    await expect(f.field(page)).toHaveValue(f.typed)
    expect(await f.saved(page)).toBe(0)

    how = 'lost'
    sent = 0
    await save.click()
    await expect.poll(() => f.saved(page)).toBe(1)
    await expect(save).toBeEnabled()
    await expect(page.getByRole('alert')).toContainText('No connection to Home Assistant.')
    expect(sent).toBe(1)

    // Two quick taps, the second one while the first is still on its way.
    how = 'slow'
    sent = 0
    await save.evaluate((b: HTMLButtonElement) => {
      b.click()
      setTimeout(() => b.click(), 60)
    })
    if (f.again) await expect(page.getByRole('alert')).toContainText(f.again)
    else await expect(f.field(page)).toBeHidden()
    expect(sent).toBe(1)
    expect(await f.saved(page)).toBe(1)
  })
}

test('an app that is not running when the page opens can be tried again', async ({ page }) => {
  let down = true
  await page.route('**/api/**', (route) => (down ? route.fulfill({ status: 503, body: '503: Service Unavailable' }) : route.continue()))
  await page.goto('./')
  await expect(page.getByText('The app is not running. Start it in Home Assistant.')).toBeVisible()
  down = false
  await page.getByRole('button', { name: 'Try again' }).click()
  await expect(page.getByRole('button', { name: 'Anna', exact: true })).toBeVisible()
})

test('a connection that comes back clears its message without a reload', async ({ page }) => {
  await page.clock.install({ time: new Date('2027-09-02T19:30:00+02:00') })
  await start(page)
  await page.route('**/api/**', (route) => route.abort())
  await page.clock.runFor(61_000)
  const lost = page.getByText('No connection to Home Assistant.').first()
  await expect(lost).toBeVisible()
  // What was on the screen stays there.
  await expect(page.getByRole('button', { name: /^Squats/ })).toBeVisible()
  await page.unroute('**/api/**')
  await page.clock.runFor(61_000)
  await expect(lost).toBeHidden()
})

// The browser is somewhere else than Home Assistant, whose day counts for everybody.
for (const [zone, browserDay] of [['Pacific/Auckland', '2027-09-03'], ['America/Los_Angeles', '2027-09-02'], ['Pacific/Kiritimati', '2027-09-03']]) {
  test.describe(zone, () => {
    test.use({ timezoneId: zone })
    test('shows the day of Home Assistant', async ({ page }) => {
      await page.clock.setFixedTime(new Date('2027-09-02T19:30:00+02:00'))
      await start(page)
      expect(await page.evaluate(() => new Date().toLocaleDateString('en-CA'))).toBe(browserDay)
      await expect(page.locator('input[type=date]').first()).toHaveValue('2027-09-02')
      await page.locator('li').getByRole('button', { name: /^(Run|Another run).*Add/ }).click()
      await expect(dialog(page).locator('input[type=date]')).toHaveValue('2027-09-02')
      await page.keyboard.press('Escape')
      await open(page, 'Days')
      await expect(page.locator('li[data-date]').first()).toHaveAttribute('data-date', '2027-09-01')
      await expect(page.locator('li[data-date]').first()).toContainText('Yesterday')
    })
  })
}

test('Escape closes a window and the keyboard is back where it was', async ({ page }) => {
  await start(page)
  const add = page.getByRole('button', { name: '+ Your own exercise' })
  await add.focus()
  await page.keyboard.press('Enter')
  await expect(dialog(page)).toBeVisible()
  await dialog(page).getByLabel('Name').fill('Not wanted')
  await page.keyboard.press('Escape')
  await expect(dialog(page)).toBeHidden()
  await expect(add).toBeFocused()
})
