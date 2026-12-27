import { expect, test, type APIRequestContext, type Page } from './test'
import { open, openSettings, tab } from './open'

const button = (page: Page, name: string | RegExp) => page.getByRole('button', { name, exact: typeof name === 'string' })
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
  await openSettings(page, 'Features')
  await page.getByRole('switch', { name: /Virtual journeys/ }).tap()
  await page.getByLabel('Length of a step, cm').fill('60')
  // New steps arrive while the field is being changed, and must not empty it.
  await jon.walk(5, 100, null)
  const news = page.waitForResponse((r) => r.url().endsWith('/journeys') && r.status() === 200)
  await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
  await news
  await expect(page.getByLabel('Length of a step, cm')).toHaveValue('60')
  await page.getByLabel('Length of a step, cm').blur()
  await expect(tab(page, 'Journey')).toBeVisible()

  await open(page, 'Journey')
  await button(page, 'Choose a route').tap()
  const form = page.getByRole('dialog')
  await expect(form.getByRole('radio')).toHaveCount(11)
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
  await open(page, 'Today')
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
  await open(page, 'Journey')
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
  await open(page, 'Today')
  await open(page, 'Journey')
  await expect(page.getByRole('region', { name: 'Who walks' })).toContainText(/Lea\s*100%\s*40 km/)
  await expect(page.getByRole('region', { name: 'Warsaw to Kraków' })).toContainText('40 km today')

  await button(page, 'Leave…').tap()
  await button(page, 'Leave, and stop counting').tap()
  await expect(page.getByText('You left this journey')).toBeVisible()
  await button(page, 'Kim').tap()
  await expect(page.getByRole('region', { name: 'Who walks' })).toContainText('Lea, left')
  await expect(page.getByRole('region', { name: 'Warsaw to Kraków' })).toContainText('40 km of 349 km')
})

test('a journey by bike counts rides and no steps, next to one on foot', async ({ page, request }) => {
  const quentin = await person(request, 'Quentin')
  const odette = await person(request, 'Odette')
  await quentin.send('put', 'journeys', { on: true, step_mm: 700 })
  await odette.send('put', 'journeys', { on: true, step_mm: 700 })
  await quentin.walk(1, 10_000, 9)
  await quentin.send('post', 'journeys', { key: 'bike-foot', route: 'krakow-zakopane', kind: 'solo', from: quentin.date(1), people: [] })
  await openAs(page, quentin.id)
  await open(page, 'Journey')
  const card = page.getByRole('region', { name: 'Kraków to Zakopane' })
  await expect(card).toContainText('9 km of 116 km')

  // Alone on foot is taken, so what is left is by bike.
  await button(page, 'New journey').tap()
  const form = page.getByRole('dialog')
  const by = form.getByRole('group', { name: 'On foot or by bike' })
  if (await by.isVisible()) await by.getByRole('button', { name: 'Cycling' }).tap()
  await expect(form).toContainText('Your steps do not move it')
  await form.getByRole('button', { name: 'Add Indoor cycling' }).tap()
  await expect(form).toContainText('What counts: Indoor cycling')
  await form.getByText('Kraków to Zakopane').tap()
  await form.getByLabel('First day').fill(quentin.date(1))
  await form.getByRole('button', { name: /^Start/ }).tap()
  await expect(card).toContainText('By bike')
  await expect(card).toContainText('0 km of 116 km')

  // A ride on Today moves the journey by bike, and only that one.
  await open(page, 'Today')
  await expect(page.getByText('Indoor cycling')).toBeVisible()
  const list = await (await request.get(`api/people/${quentin.id}/exercises`)).json()
  const slug = `own-${list.find((x: { name: string }) => x.name === 'Indoor cycling').id}`
  await quentin.send('put', `exercise-days/today/${slug}`, { log: { sets: [20_000, 15_000], total: null }, expected: { sets: [], total: null } })
  await page.reload()
  const cards = page.locator('[data-part="journey-card"]')
  await expect(cards.filter({ hasText: '35 km by bike' })).toBeVisible()
  await expect(cards.filter({ hasText: '9 km done' })).toBeVisible()
  await open(page, 'Journey')
  await page.getByRole('group', { name: 'Journey', exact: true }).getByRole('button', { name: /by bike/ }).tap()
  await expect(card).toContainText('35 km of 116 km')
  await expect(page.locator('canvas')).toHaveAttribute('data-metres', '35000')
  await button(page, 'Passport').or(page.getByRole('button', { name: /^Passport/ })).first().tap()
  await expect(page.locator('main')).toContainText('by bike')

  // Someone else in the home finds the same exercise instead of adding a second one.
  await button(page, 'Odette').tap()
  await open(page, 'Journey')
  await button(page, 'Choose a route').tap()
  await form.getByRole('button', { name: 'Cycling', exact: true }).tap()
  await form.getByRole('button', { name: 'Add Indoor cycling' }).tap()
  await expect(form).toContainText('What counts: Indoor cycling')
  const after = await (await request.get(`api/people/${odette.id}/exercises`)).json()
  expect(after.filter((x: { name: string }) => x.name === 'Indoor cycling')).toHaveLength(1)

  // Adding one that is no longer marked as a ride marks it again.
  const { id, hint } = after.find((x: { name: string }) => x.name === 'Indoor cycling')
  await odette.send('put', `exercise-days/today/own-${id}`, { log: { sets: [20_000], total: null }, expected: { sets: [], total: null } })
  await odette.send('post', 'journeys', { key: 'bike-odette', route: 'krakow-zakopane', kind: 'solo', ride: true, from: odette.date(0), people: [] })
  await odette.send('put', `exercises/${id}`, { name: 'Indoor cycling', unit: 'kilometres', count_name: '', hint, ride: false, shown: true })
  await page.reload()
  await button(page, 'Odette').tap()
  await open(page, 'Journey')
  await expect(card).toContainText('0 km of 116 km')
  await button(page, 'Add Indoor cycling').tap()
  await expect(card).toContainText('What counts: Indoor cycling.')
  await expect(card).toContainText('20 km of 116 km')
  const again = await (await request.get(`api/people/${odette.id}/exercises`)).json()
  expect(again.filter((x: { name: string }) => x.name.startsWith('Indoor cycling'))).toEqual([expect.objectContaining({ id, ride: true })])
})

test('a finished journey shows who walked how much, now and later', async ({ page, request }) => {
  const ada = await person(request, 'Ada', true)
  const bo = await person(request, 'Bo', true)
  for (const back of [3, 2, 1]) await ada.walk(back, 10_000, 10)
  await ada.send('put', 'journeys', { on: true, step_mm: null })
  await ada.send('post', 'journeys', { key: `ada-${ada.id}`, route: 'krakow-zakopane', kind: 'household', from: ada.date(0), people: [bo.id] })
  const { journeys } = await (await request.get(`api/people/${bo.id}/journeys`)).json()
  await bo.send('put', `journeys/${journeys[0].id}`, { accept: true })
  const run = (who: typeof ada, distance_m: number) =>
    who.send('post', 'runs', { key: `${who.id}-${distance_m}`, date: who.date(0), distance_m, seconds: 14_000, pulse: null, note: '' })

  // More than a usual day of 10 km. 115.6 km need eleven more days after it, and 0.4 km less than that ten.
  await run(ada, 12_000)
  await openAs(page, ada.id)
  await open(page, 'Journey')
  const card = page.getByRole('region', { name: 'Kraków to Zakopane' })
  await expect(card).toContainText('2 km more than usual today. Another 3.6 km today brings the arrival a day closer.')

  await run(ada, 60_000)
  await run(bo, 80_000)
  await open(page, 'Today')
  await expect(page.locator('[data-part="journey-card"]')).toContainText('Finished in 1 day')
  await page.locator('[data-part="journey-card"]').tap()
  await expect(card).toContainText('You did it together')
  // The last day is shared out up to the end: 72 and 80 of 152 km.
  await expect(card).toContainText(/Bo\s*Walked on 1 day\s*53%\s*60\.8 km/)
  await expect(card).toContainText(/Ada\s*Walked on 1 day\s*47%\s*54\.8 km/)
  await expect(card).toContainText('2 marathons')
  // The passport of a journey together names both and compares nothing.
  await page.getByRole('button', { name: 'Passport (6 new)' }).tap()
  const passport = page.locator('[data-part="passport"]')
  await expect(passport).toContainText('Ada and Bo together, 116 km')
  await expect(passport).not.toContainText(/%|60\.8|54\.8/)
  await expect(passport.locator('[data-part="stamps"]').getByRole('button')).toHaveCount(6)
  await expect(page.getByRole('img', { name: 'Postcard: Zakopane' })).toBeVisible()
  await passport.getByRole('button', { name: /^Wieliczka, / }).tap()
  await expect(page.getByRole('img', { name: 'Postcard: Wieliczka' })).toBeVisible()
  await button(page, 'Turn over').tap()
  await expect(passport.getByText('Salt was mined here')).toBeVisible()
  // New steps arrive while someone reads, and must not turn the postcard back.
  await ada.walk(4, 9000, 9)
  const news = page.waitForResponse((r) => r.url().endsWith('/journeys') && r.status() === 200)
  await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
  await news
  await page.waitForTimeout(300)
  await expect(button(page, 'Turn over')).toHaveAttribute('aria-pressed', 'true')
  await button(page, 'Next postcard').tap()
  await expect(page.getByRole('img', { name: 'Postcard: Myślenice' })).toBeVisible()
  await button(page, 'Save').tap()
  await expect(page.getByRole('dialog').getByRole('img')).toBeVisible()
  await button(page, 'Close').tap()
  await button(page, 'Map').tap()
  await expect(button(page, 'Passport')).toBeVisible() // nothing new any more
  await page.reload()
  await open(page, 'Journey')
  await expect(card).toContainText('You did it together')
})

test('an own route from a search, with milestones, becomes a race', async ({ page, request, baseURL }) => {
  const elsewhere: string[] = []
  const failures: string[] = []
  page.on('request', (r) => !r.url().startsWith(new URL(baseURL!).origin) && !r.url().startsWith('data:') && elsewhere.push(r.url()))
  page.on('pageerror', (e) => failures.push(e.message))
  const ola = await person(request, 'Ola', true)
  const ned = await person(request, 'Ned', true)
  await ola.send('put', 'journeys', { on: true, step_mm: null })
  await openAs(page, ola.id)
  await open(page, 'Journey')
  await button(page, 'Choose a route').tap()
  const form = page.getByRole('dialog')
  await form.getByRole('button', { name: /^Race/ }).tap()
  await form.getByRole('button', { name: 'Make your own route' }).tap()
  await expect(form.getByText('These public OpenStreetMap servers')).toBeVisible()
  await form.getByRole('textbox', { name: 'From' }).fill('Nowhere')
  await form.getByRole('button', { name: 'Find from' }).tap()
  await expect(form.getByRole('alert')).toContainText('Nothing found')
  for (const [end, town] of [['From', 'Gdynia'], ['To', 'Karlskrona']]) {
    await form.getByRole('textbox', { name: end }).fill(town)
    await form.getByRole('button', { name: `Find ${end.toLowerCase()}` }).tap()
  }
  // The only place found is taken at once. Of several, one is chosen.
  await expect(form.getByRole('button', { name: 'Change Gdynia' })).toBeVisible()
  await form.getByRole('button', { name: /^Karlskrona.*Sweden/ }).tap()
  await form.getByRole('button', { name: 'Find the way on foot' }).tap()

  // 30% of the way is on land. The ferry adds nothing.
  await expect(form.locator('.figure')).toHaveText('78 km')
  await expect(form.getByText('Dotted parts')).toBeVisible()
  await expect(form.getByText('Your passport needs milestones')).toBeVisible()
  const question = form.getByLabel('Question for the assistant')
  await expect(question).toHaveValue(/on foot from Gdynia to Karlskrona. The route is 78 km long/)
  await form.getByLabel('Start').fill('Orłowo')
  await expect(question).toHaveValue(/on foot from Orłowo to Karlskrona/)
  await form.getByLabel('Answer of the assistant').fill('Sorry, no.')
  await form.getByRole('button', { name: 'Check the answer' }).tap()
  await expect(form.getByRole('alert')).toContainText('no list of milestones')
  await form.getByLabel('Answer of the assistant').fill(`Here you go: [
    {"name": "The bay", "lat": 54.6, "lon": 18.4, "about": "<b>Shallow</b> water.", "scene": "sea"},
    {"name": "Rome", "lat": 41.9, "lon": 12.5, "about": "Too far."},
    {"name": "The islands", "lat": 56.0, "lon": 15.8, "about": "Almost there."}]`)
  await form.getByRole('button', { name: 'Check the answer' }).tap()
  await expect(form.getByText('2 milestones are on the way')).toBeVisible()
  await expect(form.getByText(/Rome is about [\d,]+ km from the way/)).toBeVisible()
  await expect(form.getByText('<b>Shallow</b> water.')).toBeVisible()
  await expect(form.getByLabel('Postcard of The bay')).toHaveValue('sea')
  await form.getByLabel('Postcard of The bay').selectOption('Harbour')
  await form.getByRole('button', { name: 'Remove The islands' }).tap()
  await form.getByLabel('Name of the route').fill('Over the Baltic')
  await form.getByRole('button', { name: 'Save the route' }).tap()

  await expect(form.getByRole('radio', { name: /Over the Baltic/ })).toBeChecked()
  for (const box of await form.getByRole('checkbox').all()) await box.uncheck()
  await form.getByRole('checkbox', { name: 'Ned' }).check()
  await form.getByRole('button', { name: 'Start: Over the Baltic' }).tap()
  await button(page, 'Ned').tap()
  await page.getByRole('region', { name: 'Invitation: Over the Baltic' }).getByRole('button', { name: 'Take part' }).tap()
  const race = page.getByRole('region', { name: 'Race' })
  await expect(race.getByRole('listitem')).toHaveCount(2)
  for (const [who, metres] of [[ola, 12_000], [ned, 30_000]] as const)
    await who.send('post', 'runs', { key: `race-${who.id}`, date: who.date(0), distance_m: metres, seconds: 9000, pulse: null, note: '' })
  await button(page, 'Ola').tap()
  await open(page, 'Today')
  await expect(page.locator('[data-part="journey-card"]')).toContainText('2nd of 2 in the race')
  await open(page, 'Journey')
  await expect(race.getByRole('listitem').first()).toContainText(/1\s*Ned\s*30 km today\s*30 km/)
  await expect(page.getByRole('region', { name: 'Over the Baltic' })).toContainText('12 km of 78 km')
  await expect(page.locator('.rival')).toHaveCount(1)
  await expect(page.getByRole('button', { name: 'Change the route' })).toBeVisible()
  // In the passport of a race everyone has only their own stamps, and nobody else is named.
  await page.getByRole('button', { name: /^Passport \(\d new\)$/ }).tap()
  const passport = page.locator('[data-part="passport"]')
  await expect(passport.locator('[data-part="stamps"]').getByRole('button').first()).toHaveAccessibleName(/^Orłowo, /)
  await expect(passport.locator('.book')).not.toContainText('Ned')
  expect(elsewhere).toEqual([])
  expect(failures).toEqual([])
})

test('an own route from a GPX file', async ({ page, request }) => {
  const gil = await person(request, 'Gil')
  await gil.send('put', 'journeys', { on: true, step_mm: null })
  await gil.walk(1, null, 6)
  await openAs(page, gil.id)
  await open(page, 'Journey')
  await button(page, 'Choose a route').tap()
  const form = page.getByRole('dialog')
  await form.getByRole('button', { name: 'Make your own route' }).tap()
  await form.getByRole('button', { name: 'GPX file' }).tap()
  const file = (text: string) => ({ name: 'walk.gpx', mimeType: 'application/gpx+xml', buffer: Buffer.from(text) })
  await form.getByLabel(/^GPX file/).setInputFiles(file('<gpx></gpx>'))
  await form.getByLabel('Name of the start').fill('Home')
  await form.getByLabel('Name of the end').fill('Lake')
  await form.getByRole('button', { name: 'Make the route' }).tap()
  await expect(form.getByRole('alert')).toContainText('no way in this file')
  await form.getByLabel(/^GPX file/).setInputFiles(file('<gpx><trk><trkseg><trkpt lat="50" lon="20"/><trkpt lat="50.1" lon="20"/></trkseg></trk></gpx>'))
  await form.getByRole('button', { name: 'Make the route' }).tap()
  await form.getByRole('button', { name: 'Save the route' }).tap()
  await form.getByLabel('First day').fill(gil.date(1))
  await form.getByRole('button', { name: 'Start: Home to Lake' }).tap()
  await expect(page.getByRole('region', { name: 'Home to Lake' })).toContainText('6 km of 11 km')

  // Without milestones there are three stamps, and the passport says what is missing.
  await page.getByRole('button', { name: /^Passport/ }).tap()
  const collected = page.locator('[data-part="stamps"]').getByRole('button')
  await expect(collected).toHaveCount(2)
  await expect(collected.last()).toHaveAccessibleName(/^Halfway, /)
  await button(page, 'Add milestones').tap()
  await form.getByLabel('Answer of the assistant').fill('[{"name": "Old mill", "lat": 50.03, "lon": 20, "about": "A mill by the river."}]')
  await form.getByRole('button', { name: 'Check the answer' }).tap()
  await expect(form.getByLabel('Postcard of Old mill')).toContainText('Auto: river')
  await form.getByRole('button', { name: 'Save the route' }).tap()
  await expect(collected.last()).toHaveAccessibleName(/^Old mill, /)
  await expect(button(page, 'Add milestones')).toBeHidden()
})

test('around the world, a ship takes over at the coast', async ({ page, request }) => {
  const failures: string[] = []
  page.on('pageerror', (e) => failures.push(e.message))
  const eva = await person(request, 'Eva')
  await eva.send('put', 'journeys', { on: true, step_mm: null })
  for (let back = 60; back > 0; back--) await eva.walk(back, null, 100)
  await eva.send('post', 'journeys', { key: `eva-${eva.id}`, route: 'around-the-world', kind: 'solo', from: eva.date(60), people: [] })
  await openAs(page, eva.id)
  await open(page, 'Journey')
  await expect(page.locator('canvas')).toHaveAttribute('data-metres', '6000000')
  await expect(page.getByText('By ship: no distance')).toBeVisible()
  const stops = page.getByRole('region', { name: 'Milestones' })
  await expect(stops.getByRole('button', { name: /^Aktau/ })).toContainText('By ship from Baku')
  await expect(stops.getByRole('button', { name: /^San Francisco/ })).toContainText('By ship from Shanghai')
  await button(page, 'Whole route').tap()
  await page.waitForTimeout(1200)
  await stops.getByRole('button', { name: /^Sacramento/ }).tap()
  await expect(page.locator('.about')).toContainText('The capital of California')
  expect(failures).toEqual([])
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
    await open(page, 'Journey')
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
    // Some browsers scroll smoothly.
    await expect.poll(() => page.evaluate(() => Math.round(scrollY))).toBe(40)
    const after = await at()
    expect(after.x).toBe(first.x)
    expect(after.y).toBe(first.y - 40)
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
    await open(page, 'Journey')
    await expect(page.locator('canvas')).toHaveAttribute('data-metres', '320000')
    await page.getByRole('button', { name: /Kraków to Zakopane/ }).click()
    await expect(page.getByRole('region', { name: 'Kraków to Zakopane' })).toContainText('You did it')
    await expect(page.getByRole('region', { name: 'Kraków to Zakopane' })).toContainText('116 km in 2 days')
    await expect(page.locator('canvas')).toHaveAttribute('data-metres', '115610')
    await page.getByRole('button', { name: /Warsaw to Kraków/ }).first().click()
    await expect(page.locator('canvas')).toHaveAttribute('data-metres', '320000')
    expect(failures).toEqual([])
  })
})
