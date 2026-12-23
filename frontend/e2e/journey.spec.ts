import { expect, test, type APIRequestContext, type Page } from '@playwright/test'

const button = (page: Page, name: string | RegExp) => page.getByRole('button', { name, exact: typeof name === 'string' })
const tab = (page: Page, name: string) => page.getByRole('navigation').getByRole('button', { name })
const done = (page: Page) => page.locator('canvas').getAttribute('data-metres').then(Number)

async function person(request: APIRequestContext, name: string, together = false) {
  const send = async (method: 'post' | 'put', path: string, data: object) => {
    const answer = await request[method](`api/people${path}`, { data })
    expect(answer.ok(), await answer.text()).toBe(true)
    return answer
  }
  const { id } = await (await send('post', '', { name, colour: '#338ced' })).json()
  if (together) await send('put', `/${id}/household`, { joined: true })
  const { today } = await (await request.get(`api/people/${id}/journeys`)).json()
  const date = (back: number) => new Date(Date.parse(today) - back * 86_400_000).toISOString().slice(0, 10)
  return {
    id: id as number,
    date,
    walk: (back: number, steps: number | null, distance_km: number | null) => send('put', `/${id}/days/${date(back)}`, { steps, distance_km }),
    send: (method: 'post' | 'put', path: string, data: object) => send(method, `/${id}/${path}`, data),
  }
}
const openAs = async (page: Page, id: number) => {
  await page.addInitScript((id) => localStorage.setItem('fitness-person', String(id)), id)
  await page.goto('')
}

test('a journey alone, from the switch in Settings to the next milestone', async ({ page, request, baseURL }) => {
  const elsewhere: string[] = []
  const failures: string[] = []
  page.on('request', (r) => !r.url().startsWith(new URL(baseURL!).origin) && !r.url().startsWith('data:') && elsewhere.push(r.url()))
  page.on('pageerror', (e) => failures.push(e.message))
  const jon = await person(request, 'Jon')
  await jon.walk(3, 10_000, 9)
  await jon.walk(2, 10_000, null)
  await openAs(page, jon.id)

  await expect(tab(page, 'Today')).toBeVisible()
  await expect(tab(page, 'Journey')).toBeHidden()
  await tab(page, 'Settings').tap()
  await page.getByRole('switch', { name: /Virtual journeys for Jon/ }).tap()
  await page.getByLabel('Length of a step, cm').fill('60')
  await page.getByLabel('Length of a step, cm').blur()
  await expect(tab(page, 'Journey')).toBeVisible()

  await tab(page, 'Journey').tap()
  await button(page, 'Choose a route').tap()
  const form = page.getByRole('dialog')
  await expect(form.getByRole('radio')).toHaveCount(10)
  await form.getByText('Kraków to Zakopane').tap()
  await form.getByLabel('First day').fill(jon.date(3))
  await form.getByRole('button', { name: 'Start: Kraków to Zakopane' }).tap()

  // 9 km from the sensor and 10,000 steps of 60 cm.
  const card = page.getByRole('region', { name: 'Kraków to Zakopane' })
  await expect(card).toContainText('15 km of 116 km')
  await expect(page.locator('canvas')).toHaveAttribute('data-metres', '15000')
  await expect(page.getByRole('region', { name: 'New' })).toContainText('You reached Wieliczka')
  await expect(card).toContainText('Myślenice in 19')
  await expect(card).toContainText('near ')
  const stops = page.getByRole('region', { name: 'Milestones' })
  await expect(stops.getByRole('button', { name: /Wieliczka/ })).toContainText('Reached on')
  await stops.getByRole('button', { name: /Zakopane/ }).tap()
  await expect(page.locator('.about')).toContainText('the winter capital of Poland')
  await button(page, 'Close').tap()

  // A later day moves the marker on, and Today shows where it is.
  await jon.walk(1, 30_000, 21)
  await tab(page, 'Today').tap()
  await page.locator('[data-part="journey-card"]').tap()
  await expect(card).toContainText('36 km of 116 km')
  await expect(page.getByRole('region', { name: 'New' })).toContainText('You reached Myślenice')
  expect(await done(page)).toBe(36_000)

  await button(page, 'Larger map').tap()
  await expect(button(page, 'Smaller map')).toBeVisible()
  await button(page, 'Whole route').tap()
  await button(page, 'Smaller map').tap()
  await button(page, 'Delete…').tap()
  await button(page, 'Delete this journey').tap()
  await expect(button(page, 'Choose a route')).toBeVisible()
  expect(elsewhere).toEqual([])
  expect(failures).toEqual([])
})

test('a journey together counts each person from the day they join', async ({ page, request }) => {
  const kim = await person(request, 'Kim', true)
  const lea = await person(request, 'Lea', true)
  await openAs(page, kim.id)
  await kim.send('put', 'journeys', { on: true, step_mm: null })
  await page.reload()
  await tab(page, 'Journey').tap()
  await button(page, 'Choose a route').tap()
  const form = page.getByRole('dialog')
  await form.getByRole('button', { name: /^Together/ }).tap()
  for (const box of await form.getByRole('checkbox').all()) await box.uncheck()
  await form.getByRole('checkbox', { name: 'Lea' }).check()
  await form.getByText('Warsaw to Kraków').tap()
  await form.getByRole('button', { name: /^Start/ }).tap()
  await expect(page.getByText('Waiting for an answer from Lea')).toBeVisible()

  // Lea never turned journeys on, but has to see the invitation.
  await button(page, 'Lea').tap()
  await expect(tab(page, 'Journey')).toContainText('1')
  await page.getByRole('region', { name: 'Invitation: Warsaw to Kraków' }).getByRole('button', { name: 'Take part' }).tap()
  await lea.send('post', 'runs', { key: `lea-${lea.id}`, date: lea.date(0), distance_m: 40_000, seconds: 14_000, pulse: null, note: '' })
  await tab(page, 'Today').tap()
  await tab(page, 'Journey').tap()
  await expect(page.getByRole('region', { name: 'Who walks' })).toContainText(/Lea\s*40 km/)
  await expect(page.getByRole('region', { name: 'Warsaw to Kraków' })).toContainText('40 km today')

  await button(page, 'Leave…').tap()
  await button(page, 'Leave, and stop counting').tap()
  await expect(page.getByText('You left this journey')).toBeVisible()
  await button(page, 'Kim').tap()
  await expect(page.getByRole('region', { name: 'Who walks' })).toContainText('Lea, left')
  await expect(page.getByRole('region', { name: 'Warsaw to Kraków' })).toContainText('40 km of 349 km')
})

test.describe('on a PC', () => {
  test.use({ viewport: { width: 1440, height: 900 }, isMobile: false, hasTouch: false })
  test('the mouse moves the map, and scrolling past it does not', async ({ page, request }) => {
    const max = await person(request, 'Max')
    await max.walk(1, 40_000, 30)
    await max.send('put', 'journeys', { on: true, step_mm: null })
    await max.send('post', 'journeys', { key: `max-${max.id}`, route: 'warsaw-krakow', kind: 'solo', from: max.date(1), people: [] })
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await openAs(page, max.id)
    await tab(page, 'Journey').click()
    await expect(page.locator('canvas')).toHaveAttribute('data-metres', '30000')
    const at = async () => {
      await page.waitForTimeout(100)
      const box = await page.locator('.marker svg').first().boundingBox()
      return { x: Math.round(box!.x), y: Math.round(box!.y) }
    }
    const first = await at()
    const map = (await page.locator('canvas').boundingBox())!
    await page.mouse.move(map.x + 300, map.y + 300)
    await page.mouse.wheel(0, 40)
    await page.waitForTimeout(300)
    const scrolled = await page.evaluate(() => scrollY)
    const after = await at()
    expect(after.x).toBe(first.x)
    expect(after.y).toBe(first.y - Math.round(scrolled))
    await page.mouse.move(map.x + 300, map.y + 300)
    await page.mouse.down()
    await page.mouse.move(map.x + 360, map.y + 340, { steps: 4 })
    await page.mouse.up()
    const moved = await at()
    expect(Math.abs(moved.x - after.x - 60)).toBeLessThanOrEqual(1)
    expect(Math.abs(moved.y - after.y - 40)).toBeLessThanOrEqual(1)
    await page.locator('canvas').focus()
    await page.keyboard.press('ArrowRight')
    expect((await at()).x).toBe(moved.x - 80)

    // The large map lies over everything else, also the menu and the list of milestones.
    await button(page, 'Larger map').click()
    const covered = await page.evaluate(() => {
      const map = document.querySelector('.map.large')!
      const spots = [[0.5, 0.02], [0.2, 0.02], [0.8, 0.02], [0.8, 0.6], [0.7, 0.9], [0.5, 0.5]]
      return spots.map(([x, y]) => map.contains(document.elementFromPoint(innerWidth * x, innerHeight * y)))
    })
    expect(covered).not.toContain(false)
    await page.keyboard.press('Escape')
    await expect(button(page, 'Larger map')).toBeVisible()
  })

  test('changing between a long and a short journey', async ({ page, request }) => {
    const failures: string[] = []
    page.on('pageerror', (e) => failures.push(e.message))
    const ida = await person(request, 'Ida')
    for (const back of [4, 3, 2, 1]) await ida.walk(back, 100_000, 80)
    await ida.send('put', 'journeys', { on: true, step_mm: null })
    for (const route of ['krakow-zakopane', 'warsaw-krakow'])
      await ida.send('post', 'journeys', { key: `${route}-${ida.id}`, route, kind: 'solo', from: ida.date(4), people: [] })
    await openAs(page, ida.id)
    await tab(page, 'Journey').click()
    await expect(page.locator('canvas')).toHaveAttribute('data-metres', '320000')
    await page.getByRole('button', { name: /Kraków to Zakopane/ }).click()
    await expect(page.getByRole('region', { name: 'Kraków to Zakopane' })).toContainText('Arrived on')
    await expect(page.getByRole('region', { name: 'New' })).toContainText('You reached Zakopane')
    await expect(page.locator('canvas')).toHaveAttribute('data-metres', '115610')
    await page.getByRole('button', { name: /Warsaw to Kraków/ }).first().click()
    await expect(page.locator('canvas')).toHaveAttribute('data-metres', '320000')
    expect(failures).toEqual([])
  })
})
