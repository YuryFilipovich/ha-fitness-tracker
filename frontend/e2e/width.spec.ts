import { expect, test, type Locator } from '@playwright/test'
import { gear } from './open'

// iPhones size date fields their own way (RenderThemeIOS in WebKit), which made Today
// wider than the screen. No other browser does, so it is imitated here. The app also
// cuts off what is too wide; that is switched off, so that nothing hides behind it.
const imitated = `
  .days input[type='date'] { box-sizing: content-box; min-width: 110px }
  .app { overflow: visible }`

for (const width of [320, 390, 430, 720, 1000, 1280]) {
  test(`no tab is wider than a screen of ${width} pixels`, async ({ page, request }) => {
    const send = async (method: 'post' | 'put', path: string, data: object) => {
      const answer = await request[method](path, { data })
      const text = await answer.text()
      expect(answer.ok(), text).toBe(true)
      return text ? JSON.parse(text) : null
    }
    // Names of 40 characters, the most the app accepts, without a space to break at.
    const long = (start: string) => `${start}${width}`.padEnd(40, 'mwx')
    const person = async (start: string) => {
      const { id } = await send('post', 'api/people', {
        name: long(start),
        colour: '#338ced',
        step_goal: 5_000_000,
        sleep_sensor: 'sensor.example_sleep',
      })
      await send('put', `api/people/${id}/household`, { joined: true })
      return id as number
    }
    const id = await person('Wolfe')
    const other = await person('Schlegel')
    const { today } = await (await request.get(`api/people/${id}/progress`)).json()
    const exercises = await send('post', `api/people/${id}/exercises`, { name: long('Exercise'), unit: 'reps' })
    const { id: exercise, slug } = exercises.find((x: { name: string }) => x.name === long('Exercise'))
    await send('put', `api/people/${id}/weekly-goals`, { on: true })
    await send('put', `api/people/${id}/weekly-goals/${exercise}`, { target: 1_000_000 })
    await send('put', `api/people/${id}/exercise-days/${today}/${slug}`, {
      log: { sets: [100, 100, 100], total: null },
      expected: { sets: [], total: null },
    })
    await send('post', `api/people/${id}/races`, { key: long('race'), name: long('Race'), date: '2027-10-10', distance_m: 42_195 })
    await send('post', `api/people/${id}/challenges`, {
      key: long('challenge'),
      name: long('Challenge'),
      mode: 'versus',
      measure: 'steps',
      target: null,
      from: today,
      to: today,
      people: [other],
    })

    await send('put', `api/people/${id}/journeys`, { on: true, step_mm: null })
    await send('post', `api/people/${id}/journeys`, { key: long('solo'), route: 'lands-end-john-o-groats', kind: 'solo', from: '2020-01-01', people: [] })
    await send('post', `api/people/${id}/journeys`, { key: long('shared'), route: 'warsaw-lisbon', kind: 'household', from: today, people: [other] })
    const made = await request.post(`api/people/${id}/journey-files?key=${long('own')}&start=${long('Start')}&end=${long('End')}`, {
      data: Buffer.from('<gpx><rte><rtept lat="50" lon="20"/><rtept lat="51" lon="20"/></rte></gpx>'),
    })
    const { routes } = await made.json()
    await send('post', `api/people/${id}/journeys`, { key: long('faster'), route: routes[0].id, kind: 'race', from: today, people: [other] })

    await page.setViewportSize({ width, height: 800 })
    await page.addInitScript((id) => localStorage.setItem('fitness-person', String(id)), id)
    await page.goto('')
    await page.addStyleTag({ content: imitated })
    const tabs = page.getByRole('navigation').getByRole('button')
    await expect(tabs.filter({ hasText: 'Together' })).toBeVisible()
    const tooWide = () => page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
    // The many long names in the bar at the top can cover what is below it, so no real taps.
    const press = (button: Locator) => button.evaluate((el: HTMLElement) => el.click())
    const names = ['Today', 'Progress', 'Island', 'Running', 'Days', 'Together', 'Journey', 'Passport', 'Settings', 'Exercises', 'Reminders', 'People', 'App']
    for (const name of names) {
      if (name === 'Island' || name === 'Running') await press(tabs.filter({ hasText: 'Progress' }))
      await press(name === 'Settings' ? gear(page) : tabs.filter({ hasText: name }))
      await expect(page.locator('main .card, main .item, main .book').first()).toBeVisible()
      await page.waitForLoadState('networkidle')
      expect.soft(await tooWide(), name).toBe(0)
    }
    const dialog = page.getByRole('dialog')
    await press(tabs.filter({ hasText: 'Journey' }))
    await press(page.getByRole('button', { name: /race$/ }))
    await press(page.getByRole('button', { name: 'Change the route' }))
    await expect(dialog.getByLabel('Name of the route')).toBeVisible()
    await dialog.locator('details').evaluate((el: HTMLDetailsElement) => (el.open = true))
    expect.soft(await dialog.locator('> .body').evaluate((el) => el.scrollWidth - el.clientWidth), 'the route').toBe(0)
    await press(dialog.getByRole('button', { name: 'Close' }))
    await press(tabs.filter({ hasText: 'Today' }))
    await press(page.getByRole('button', { name: 'Rest, sick or holiday?' }))
    await press(dialog.getByRole('button', { name: 'Mark this day' }))
    await expect(dialog.getByRole('button', { name: /^Remove/ })).toBeVisible()
    expect.soft(await dialog.locator('> .body').evaluate((el) => el.scrollWidth - el.clientWidth), 'days off').toBe(0)
    await press(dialog.getByRole('button', { name: 'Close' }))
    await press(page.getByRole('button', { name: long('Exercise') }).first())
    await expect(page.getByLabel('Set 3', { exact: true })).toBeVisible()
    expect.soft(await tooWide(), 'the form').toBe(0)
  })
}

test('the smallest phone does not split ordinary words', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 640 })
  await page.goto('')
  await page.getByRole('button', { name: 'Ben' }).click()
  const tabs = page.getByRole('navigation').getByRole('button')
  for (const [tab, place, word] of [
    ['Progress', 'button', 'Table'],
    ['Progress', 'dt', 'Exercise'],
    ['Exercises', 'li span', 'Crunches'],
  ]) {
    if (tab === 'Exercises') await gear(page).click()
    await tabs.filter({ hasText: tab }).click()
    const found = page.locator(`main ${place}`).filter({ hasText: word }).first()
    await expect(found).toBeVisible()
    const lines = await found.evaluate((el, word) => {
      const text = [...el.childNodes].find((n) => n.textContent!.includes(word))!
      const range = document.createRange()
      const start = text.textContent!.indexOf(word)
      range.setStart(text, start)
      range.setEnd(text, start + word.length)
      return new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size
    }, word)
    expect(lines, word).toBe(1)
  }
})
