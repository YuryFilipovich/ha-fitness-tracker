import { expect, test, type Page } from '@playwright/test'

// Every test has its own person, exercise or day, so they can run at the same time.
const exercises = [
  { slug: 'push-ups', name: 'Push-ups', timed: false },
  { slug: 'crunches', name: 'Crunches', timed: false },
  { slug: 'plank', name: 'Plank', timed: true },
  { slug: 'side-plank', name: 'Side plank', timed: true },
  { slug: 'dead-bugs', name: 'Dead bugs', timed: false },
  { slug: 'bulgarian-split-squats', name: 'Bulgarian split squats', timed: false },
  { slug: 'squats', name: 'Squats', timed: false },
  { slug: 'wall-sit', name: 'Wall sit', timed: true },
]

const card = (page: Page, name: string) => page.locator('li button').filter({ has: page.getByText(name, { exact: true }) })
const button = (page: Page, name: string | RegExp) => page.getByRole('button', { name, exact: typeof name === 'string' })

/** Opens the app. A phone that is new to the app first asks who is using it. */
async function start(page: Page, person = 'Anna') {
  await page.goto('./')
  await button(page, person).tap()
}

async function openDay(page: Page, date: string) {
  await start(page)
  await page.getByLabel('Other day').fill(date)
  await expect(page.locator('label.active')).toBeVisible()
}

for (const [i, person] of ['Anna', 'Ben'].entries()) {
  for (const x of exercises) {
    test(`${person} logs, edits, undoes and deletes ${x.name}`, async ({ page }) => {
      await start(page, person)
      const c = card(page, x.name)
      const show = (n: number) => (x.timed ? `${Math.floor(n / 60)}:${String(n % 60).padStart(2, '0')}` : String(n))
      const type = async (n: number) => {
        if (!x.timed) return page.getByLabel(/^(Set \d+|Total)$/).fill(String(n))
        await page.getByLabel(/, minutes$/).fill(String(Math.floor(n / 60)))
        await page.getByLabel(/, seconds$/).fill(String(n % 60))
      }

      await expect(c).toContainText('+ Add')
      await c.tap()
      await type(70 + i)
      await button(page, '+ Set').tap()
      await type(65)
      await button(page, /^Save/).tap()
      await expect(c).toContainText(show(135 + i))
      await expect(c).toContainText(`${show(70 + i)} · ${show(65)}`)

      // Edit the second set, then undo that edit.
      await c.tap()
      await button(page, x.timed ? '−5' : '−1').tap()
      await button(page, /^Save/).tap()
      const edited = 135 + i - (x.timed ? 5 : 1)
      await expect(c).toContainText(show(edited))
      await button(page, 'Undo').tap()
      await expect(c).toContainText(show(135 + i))

      // Delete, undo the deletion, and check that the server agrees.
      await c.tap()
      await button(page, 'Delete').tap()
      await expect(c).toContainText('+ Add')
      await button(page, 'Undo').tap()
      await expect(c).toContainText(show(135 + i))
      await page.reload()
      await button(page, person).tap()
      await expect(c).toContainText(show(135 + i))

      await c.tap()
      await button(page, 'Delete').tap()
      await expect(c).toContainText('+ Add')
    })
  }
}

test('the number field is focused as soon as a form opens', async ({ page }) => {
  await openDay(page, '2026-01-02')
  await card(page, 'Squats').tap()
  await expect(page.getByLabel('Set 1', { exact: true })).toBeFocused()
  await expect(page.getByLabel('Set 1', { exact: true })).toHaveAttribute('inputmode', 'numeric')
})

test('one total instead of sets', async ({ page }) => {
  await openDay(page, '2026-01-03')
  await card(page, 'Squats').tap()
  await button(page, 'Total').tap()
  await page.getByLabel('Total').fill('36')
  await button(page, 'Save 36 reps').tap()
  await expect(card(page, 'Squats')).toContainText('36')
  await card(page, 'Squats').tap()
  await expect(page.getByLabel('Total')).toHaveValue('36')
})

test('same as last time fills in the earlier sets', async ({ page }) => {
  await openDay(page, '2026-01-04')
  await card(page, 'Crunches').tap()
  await page.getByLabel('Set 1').fill('12')
  await button(page, '+ Set').tap()
  await button(page, '+ Set').tap()
  await button(page, 'Save 36 reps').tap()
  await page.getByLabel('Other day').fill('2026-01-05')
  await expect(card(page, 'Crunches')).toContainText('+ Add')
  await card(page, 'Crunches').tap()
  await button(page, /Same as last time/).tap()
  await button(page, 'Save 36 reps').tap()
  await expect(card(page, 'Crunches')).toContainText('12 · 12 · 12')
})

test('typed 90 seconds become 1:30', async ({ page }) => {
  await openDay(page, '2026-01-06')
  await card(page, 'Plank').tap()
  await page.getByLabel('Set 1, seconds').pressSequentially('90')
  await expect(button(page, 'Save 1:30')).toBeVisible()
  await page.getByLabel('Set 1, minutes').focus()
  await expect(page.getByLabel('Set 1, minutes')).toHaveValue('1')
  await expect(page.getByLabel('Set 1, seconds')).toHaveValue('30')
})

for (const name of ['Plank', 'Side plank', 'Wall sit']) {
  test(`timer for ${name}, also across a reload`, async ({ page }) => {
    await page.clock.install({ time: new Date('2026-12-20T18:00:00Z') })
    await openDay(page, '2026-01-07')
    await card(page, name).tap()
    await button(page, 'Start timer').tap()
    await page.clock.fastForward(45_000)
    await expect(page.getByLabel('Timer')).toHaveText('0:45')
    await button(page, 'Stop').tap()
    await button(page, name === 'Side plank' ? 'Time other side' : 'Continue set 1').tap()
    await page.clock.fastForward(30_000)
    await button(page, 'Stop').tap()
    await expect(button(page, 'Save 1:15')).toBeVisible()

    await button(page, 'Time next set').tap()
    await page.clock.fastForward(20_000)
    await openDay(page, '2026-01-07')
    await expect(card(page, name)).toContainText('Timer running')
    await page.clock.fastForward(20_000)
    await card(page, name).tap()
    await expect(page.getByLabel('Timer')).toHaveText(/^0:4\d$/)
    await button(page, 'Stop').tap()
    await button(page, /^Save 1:5\d$/).tap()
    await expect(card(page, name)).toContainText(/1:15 · 0:4\d/)
  })
}

test('without a connection the numbers stay and can be sent again', async ({ page, context }) => {
  await openDay(page, '2026-01-08')
  await card(page, 'Dead bugs').tap()
  await page.getByLabel('Set 1').fill('20')
  await context.setOffline(true)
  await button(page, 'Save 20 reps').tap()
  await expect(page.getByRole('alert')).toContainText('No connection')
  await context.setOffline(false)
  await openDay(page, '2026-01-08')
  await expect(card(page, 'Dead bugs')).toContainText('Not saved yet')
  await card(page, 'Dead bugs').tap()
  await expect(page.getByLabel('Set 1')).toHaveValue('20')
  await button(page, 'Save 20 reps').tap()
  await expect(card(page, 'Dead bugs')).toContainText('20')
  await expect(card(page, 'Dead bugs')).not.toContainText('Not saved')
})

test('numbers typed on the wrong day move along with the day switch', async ({ page }) => {
  await openDay(page, '2026-01-09')
  await card(page, 'Push-ups').tap()
  await page.getByLabel('Set 1').fill('15')
  await page.getByLabel('Other day').fill('2026-01-10')
  await expect(page.locator('label.active')).toContainText('10 Jan')
  await expect(page.getByLabel('Set 1')).toHaveValue('15')
  await button(page, 'Save 15 reps').tap()
  await expect(card(page, 'Push-ups')).toContainText('15')
  await page.getByLabel('Other day').fill('2026-01-09')
  await expect(card(page, 'Push-ups')).toContainText('+ Add')
})

test('a change on another phone is shown, not overwritten', async ({ page, browser }) => {
  await openDay(page, '2026-01-11')
  await card(page, 'Squats').tap()
  await page.getByLabel('Set 1').fill('10')
  const other = await (await browser.newContext()).newPage()
  await openDay(other, '2026-01-11')
    await card(other, 'Squats').tap()
  await other.getByLabel('Set 1').fill('25')
  await button(other, 'Save 25 reps').tap()
  await expect(card(other, 'Squats')).toContainText('25')

  await button(page, 'Save 10 reps').tap()
  await expect(page.getByRole('alert')).toContainText('now holds 25')
  await button(page, 'Save mine').tap()
  await expect(card(page, 'Squats')).toContainText('10')
  await button(page, 'Undo').tap()
  await expect(card(page, 'Squats')).toContainText('25')
})

test('buttons are at least 44 px high and nothing scrolls sideways', async ({ page }) => {
  await openDay(page, '2026-01-12')
  const check = async () => {
    const small = await page
      .locator('section[aria-label=Exercises] button:visible, section[aria-label=Exercises] input:visible')
      .evaluateAll((all) => all.filter((e) => e.getBoundingClientRect().height < 44 || e.getBoundingClientRect().width < 44).map((e) => e.outerHTML))
    expect(small).toEqual([])
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  }
  await check()
  for (const x of exercises) {
    await card(page, x.name).tap()
    await check()
    await button(page, 'Back').tap()
  }
})
