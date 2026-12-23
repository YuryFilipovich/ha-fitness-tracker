import { expect, test, type Page } from '@playwright/test'
import { open, openSettings, tab } from './open'

const button = (page: Page, name: string | RegExp) => page.getByRole('button', { name, exact: typeof name === 'string' })

test('a run is logged on Today, then edited, deleted and brought back', async ({ page }) => {
  await page.goto('')
  await button(page, 'Rita').tap()
  const runs = page.getByRole('region', { name: 'Exercises', exact: true })
  await runs.getByRole('button', { name: /^Run/ }).tap()
  await expect(page.getByLabel('Distance, km')).toBeFocused()
  await page.getByLabel('Distance, km').fill('10,5')
  await page.getByLabel('Minutes').fill('62')
  await page.getByLabel('Seconds').fill('5')
  await expect(page.getByText('5:55 per km')).toBeVisible()

  // Without a connection the form stays open with everything typed.
  await page.route('**/runs', (r) => r.abort())
  await button(page, 'Save run').tap()
  await expect(page.getByRole('alert')).toContainText('No connection')
  await expect(page.getByLabel('Distance, km')).toHaveValue('10,5')
  await page.unroute('**/runs')
  await button(page, 'Save run').tap()
  await expect(runs).toContainText('10.5 km')
  await expect(runs).toContainText('1:02:05')
  // The run makes today an active day.
  await expect(page.getByRole('region', { name: 'Streaks' })).toContainText('1 day')

  await open(page, 'Running')
  const list = page.getByRole('region', { name: 'All runs' })
  await list.getByRole('button', { name: /10.5 km/ }).tap()
  await expect(page.getByLabel('Hours')).toHaveValue('1')
  await expect(page.getByLabel('Seconds')).toHaveValue('05')
  await page.getByLabel('Distance, km').fill('10.55')
  await page.getByLabel('Average pulse').fill('151')
  await button(page, 'Save run').tap()
  await expect(list).toContainText('10.55 km')
  await expect(list).toContainText('151 bpm')

  await list.getByRole('button', { name: /10.55 km/ }).tap()
  await button(page, 'Delete').tap()
  await expect(list).toContainText('No runs yet')
  await button(page, 'Undo').tap()
  await expect(list).toContainText('10.55 km')
  await expect(list).toContainText('151 bpm')
  await expect(page.getByRole('region', { name: 'Running records' })).toContainText('10.55 km')
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
})

test('a race counts down', async ({ page, request }) => {
  const people = await (await request.get('api/people')).json()
  const id = people.find((p: { name: string }) => p.name === 'Paul').id
  const { today } = await (await request.get(`api/people/${id}/running`)).json()
  const race = new Date(Date.parse(today) + 208 * 86_400_000).toISOString().slice(0, 10)

  await page.goto('')
  await button(page, 'Paul').tap()
  await open(page, 'Running')
  await button(page, 'Add a race').tap()
  await page.getByLabel('Name').fill('Half marathon')
  await page.getByLabel('Date').fill(race)
  await button(page, 'Save race').tap()
  const card = page.getByRole('region', { name: 'Next race' })
  await expect(card).toContainText('208 days')
  await expect(card).toContainText('29 weeks and 5 days to go')
  await expect(card).toContainText('21.1 km')

  await button(page, 'Edit Half marathon').tap()
  await button(page, 'Delete').tap()
  await expect(button(page, 'Add a race')).toBeVisible()
})

test('running can be switched off and on without losing runs', async ({ page, request }) => {
  const { id } = await (await request.post('api/people', { data: { name: 'Wera', colour: '#338ced', step_goal: null } })).json()
  const date = (await (await request.get(`api/people/${id}/progress`)).json()).today
  const body = { key: 'wera-1', date, distance_m: 5000, seconds: 1800, pulse: null, note: '' }
  expect((await request.post(`api/people/${id}/runs`, { data: body })).ok()).toBe(true)
  await page.goto('')
  await page.getByRole('button', { name: 'Wera', exact: true }).tap()
  const list = page.getByRole('region', { name: 'Exercises', exact: true }).getByRole('listitem')
  await expect(list.filter({ hasText: 'Another run' })).toBeVisible()
  await expect(list.last()).toContainText('Your own exercise')

  await openSettings(page, 'Features')
  const toggle = page.getByRole('switch', { name: /^Running/ })
  await expect(toggle).toBeChecked()
  await toggle.tap()
  await expect(toggle).not.toBeChecked()
  await expect(tab(page, 'Running')).toHaveCount(0)
  await open(page, 'Today')
  await expect(list.last()).toContainText('Your own exercise')
  await expect(list.filter({ hasText: /\brun/i })).toHaveCount(0)
  await open(page, 'Progress')
  const badges = page.getByRole('region', { name: 'Badges' })
  await expect(badges).toContainText(/Exercise days(New)? 1 day/) // the saved run still counts
  await expect(badges).not.toContainText('Longest run')

  await openSettings(page, 'Features')
  await toggle.tap()
  await open(page, 'Running')
  await expect(page.getByRole('main')).toContainText('5 km')

  // Someone else who has it off sees the overview when they are chosen on the Running page.
  await request.put(`api/people/${id}/running`, { data: { running: false } })
  await page.reload()
  await page.getByRole('button', { name: 'Ben', exact: true }).tap()
  await open(page, 'Running')
  await page.getByRole('button', { name: 'Wera', exact: true }).tap()
  await expect(tab(page, 'Overview')).toHaveAttribute('aria-current', 'page')
})
