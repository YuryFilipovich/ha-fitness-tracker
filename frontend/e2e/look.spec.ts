import { expect, test, type APIRequestContext, type Page } from '@playwright/test'
import { gear, open, openSettings } from './open'

const button = (page: Page, name: string) => page.getByRole('button', { name, exact: true })
const radius = (page: Page) => page.locator('.card').first().evaluate((el) => getComputedStyle(el).borderTopLeftRadius)
const editor = (page: Page) => page.getByLabel('Your CSS')

/** A new person who uses this browser. */
async function person(page: Page, request: APIRequestContext, name: string, css = '') {
  const { id } = await (await request.post('api/people', { data: { name, colour: '#338ced', step_goal: null } })).json()
  if (css) expect((await request.put(`api/people/${id}/css`, { data: { css } })).ok()).toBe(true)
  await page.addInitScript((id) => localStorage.setItem('fitness-person', String(id)), id)
  await page.goto('')
  await expect(button(page, name)).toHaveAttribute('aria-pressed', 'true')
  return id as number
}

test('own CSS is tried, kept and removed again', async ({ page, request }) => {
  await person(page, request, 'Lena')
  await openSettings(page, 'App')
  await button(page, 'Write your own CSS').tap()
  await button(page, 'Start with an example').tap()
  expect(await radius(page)).toBe('20px')
  await button(page, 'Try it').tap()
  expect(await radius(page)).toBe('10px')
  await button(page, 'Undo').tap()
  expect(await radius(page)).toBe('20px')

  await editor(page).fill('.card { border-radius: 3px }')
  await button(page, 'Try it').tap()
  // The trial goes on while looking around.
  await open(page, 'Today')
  expect(await radius(page)).toBe('3px')
  // Keep stays in view until it is really saved, so that nobody leaves too early.
  await page.route('**/css', async (route) => {
    if (route.request().method() === 'PUT') await new Promise((done) => setTimeout(done, 1500))
    await route.continue()
  })
  await button(page, 'Keep').tap()
  await expect(button(page, 'Keep')).toBeHidden()
  await page.reload()
  await expect(button(page, 'Lena')).toBeVisible()
  expect(await radius(page)).toBe('3px')
  // It belongs to the one who uses this phone, also while someone else is shown.
  await button(page, 'Ben').tap()
  expect(await radius(page)).toBe('3px')

  await openSettings(page, 'App')
  await button(page, 'Use the default look').tap()
  await expect(button(page, 'Use the default look')).toBeHidden()
  expect(await radius(page)).toBe('20px')
  await expect(editor(page)).toHaveValue('.card { border-radius: 3px }')
  await page.reload()
  await expect(button(page, 'Lena')).toBeVisible()
  expect(await radius(page)).toBe('20px')
})

test('a trial that hides everything ends by itself', async ({ page, request }) => {
  await page.clock.install()
  const id = await person(page, request, 'Mia')
  await openSettings(page, 'App')
  await button(page, 'Write your own CSS').tap()
  await editor(page).fill('body * { display: none !important }')
  await button(page, 'Try it').tap()
  await expect(gear(page)).toBeHidden()
  await page.clock.runFor(31_000)
  await expect(gear(page)).toBeVisible()
  expect((await (await request.get(`api/people/${id}/css`)).json()).css).toBe('')
})

test('CSS that hides the way back cannot be kept', async ({ page, request }) => {
  await person(page, request, 'Nora')
  await openSettings(page, 'App')
  await button(page, 'Write your own CSS').tap()
  for (const css of ['#own-css { opacity: 0 }', 'nav { display: none }', 'nav { pointer-events: none }', 'nav { translate: 0 -5000px }', '.gear { display: none }', '[data-part=header] { display: none }']) {
    await editor(page).fill(css)
    await button(page, 'Try it').tap()
    await button(page, 'Keep').tap()
    await expect(page.getByRole('alert')).toContainText('Not saved')
    await expect(gear(page)).toBeVisible()
  }
  await editor(page).fill('not css')
  await button(page, 'Try it').tap()
  await expect(page.getByRole('alert')).toContainText('no complete CSS rule')
})

test('saved CSS that hides the way back is left out', async ({ page, request }) => {
  await person(page, request, 'Olga', '[data-part=nav] { visibility: hidden } .card { border-radius: 3px }')
  await expect(page.getByRole('alert')).toContainText('default look')
  await button(page, 'Open Settings').tap()
  await expect(editor(page)).toHaveValue(/visibility/)
  expect(await radius(page)).toBe('20px')
  await button(page, 'Use the default look').tap()
  await expect(page.getByRole('alert')).toBeHidden()
})

test('own CSS that is fine stays, on every tab', async ({ page, request }) => {
  await person(page, request, 'Petra', '.card { border-radius: 3px } nav { position: static !important } main { animation: in 0.6s } @keyframes in { from { opacity: 0 } }')
  for (const show of [() => openSettings(page), () => open(page, 'Today'), () => open(page, 'Running')]) {
    await show()
    await page.waitForTimeout(2500)
    await expect(page.getByRole('alert')).toBeHidden()
  }
})

test('own CSS loads nothing from another server', async ({ page, request }) => {
  const asked: string[] = []
  const answered: string[] = []
  page.on('request', (r) => asked.push(r.url()))
  page.on('response', (r) => answered.push(r.url()))
  const blocked: string[] = []
  page.on('console', (m) => m.type() === 'error' && blocked.push(m.text()))
  await person(
    page,
    request,
    'Romy',
    `@import url('http://127.0.0.1:8124/import.css');
    @font-face { font-family: x; src: url('http://127.0.0.1:8124/font.woff2') }
    body { font-family: x; background: url('http://127.0.0.1:8124/outside.png') }
    main { background: url('/local/inside.png') }`,
  )
  await expect.poll(() => asked.some((url) => url.endsWith('/local/inside.png'))).toBe(true)
  await expect.poll(() => blocked.filter((text) => text.includes('Content Security Policy')).length).toBeGreaterThanOrEqual(2)
  // The stand-in for the other server would have answered at once.
  expect(answered.filter((url) => url.includes(':8124'))).toEqual([])
  expect(asked.filter((url) => url.includes('import.css'))).toEqual([])
})
