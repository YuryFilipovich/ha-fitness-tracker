import { expect, test, type APIRequestContext, type Page } from './test'
import { open, openSettings } from './open'

const button = (page: Page, name: string) => page.getByRole('button', { name, exact: true })

/** What the stand-in for Home Assistant received. */
const taken = async (request: APIRequestContext) =>
  (await request.get('http://127.0.0.1:8124/test/taken', { headers: { authorization: 'Bearer test-token' } })).json()

test('sensors, reminders and the weekly summary are off until they are turned on', async ({ page, request }) => {
  test.skip(!!process.env.E2E_URL, 'needs the stand-in for Home Assistant')
  await page.goto('')
  await button(page, 'Hugo').tap()
  const people = await (await request.get('api/people')).json()
  const { id } = people.find((p: { name: string }) => p.name === 'Hugo')
  const { today } = await (await request.get(`api/people/${id}/progress`)).json()
  const monday = new Date(`${today}T12:00:00Z`)
  monday.setUTCDate(monday.getUTCDate() - ((monday.getUTCDay() + 6) % 7) - 7)
  const lastWeek = monday.toISOString().slice(0, 10)
  const run = await request.post(`api/people/${id}/runs`, {
    data: { key: 'hugo', date: lastWeek, distance_m: 5000, seconds: 1800, pulse: null, note: '' },
  })
  expect(run.ok(), await run.text()).toBe(true)
  await open(page, 'Progress')
  await expect(button(page, 'Weekly summary')).toHaveCount(0)

  await openSettings(page, 'Reminders')
  const sensors = page.getByRole('switch', { name: /Sensors in Home Assistant/ })
  await expect(sensors).not.toBeChecked()
  await sensors.tap()
  await page.getByText(/^\d+ sensors?$/).tap()
  await expect(page.getByRole('list', { name: 'Sensors in Home Assistant' })).toContainText('sensor.fitness_tracker_hugo_streak')
  expect((await taken(request)).states['sensor.fitness_tracker_hugo_streak'].state).toBe('0')
  await sensors.tap()
  await expect(sensors).not.toBeChecked()
  expect((await taken(request)).states).not.toHaveProperty('sensor.fitness_tracker_hugo_streak')

  const summary = page.locator('[data-part=reminders]').getByRole('switch', { name: /Weekly summary/ })
  await expect(summary).toHaveCount(0)
  await page.getByLabel('Reminders on your phone').selectOption('Example phone')
  await expect(summary).toBeDisabled()
  await page.locator('[data-part=weekly-switch]').getByRole('switch').tap()
  await summary.tap()
  await page.getByRole('switch', { name: /Streak at risk/ }).tap()
  await page.getByLabel('Time for the streak').fill('20:15')
  // The change is kept even if the tab is left at once.
  await open(page, 'Today')
  await expect
    .poll(async () => (await (await request.get(`api/people/${id}/home`)).json()).reminders)
    .toEqual({ phone: 'mobile_app_example_phone', steps: false, steps_at: '19:00', streak: true, streak_at: '20:15', summary: true })

  await button(page, 'Your week is ready').or(page.locator('[data-part=week-ready]')).first().tap()
  const week = page.getByRole('dialog')
  await expect(week).toContainText('1 run')
  await expect(week).toContainText('5 km')
  await expect(week.getByRole('button', { name: 'Earlier week' })).toBeDisabled()
  await button(page, 'Close').tap()
  await expect(page.locator('[data-part=week-ready]')).toHaveCount(0)
  await open(page, 'Progress')
  await expect(button(page, 'Weekly summary')).toBeVisible()

  await openSettings(page, 'Reminders')
  await button(page, 'Send a test').tap()
  await expect(page.getByRole('status')).toContainText('Sent')
  expect((await taken(request)).notifications).toContainEqual(
    expect.objectContaining({
      phone: 'mobile_app_example_phone',
      data: expect.objectContaining({ url: '/abc_fitness_tracker', clickAction: '/abc_fitness_tracker' }),
    }),
  )
})

test('another login cannot see or change them', async ({ page, context, request }) => {
  const people = await (await request.get('api/people')).json()
  const { id } = people.find((p: { name: string }) => p.name === 'Paul')
  const paul = { headers: { cookie: 'login=paul-id:Paul' } }
  expect((await request.put('api/me', { ...paul, data: { person_id: id } })).ok()).toBe(true)
  await context.addCookies([{ name: 'login', value: 'other-id:Other', url: 'http://127.0.0.1:8123' }])
  await page.goto('')
  await button(page, 'Ben').tap()
  // Until that is saved, a tap on Paul would link this login to Paul instead.
  await expect(page.getByRole('heading', { level: 1 })).not.toHaveText('Who is using this app?')
  await button(page, 'Paul').tap()
  await openSettings(page, 'Reminders')
  await expect(page.locator('[data-part=reminders]')).toContainText('only Paul can see and change them')
  await expect(page.locator('[data-part=weekly-switch]').getByRole('switch')).toBeDisabled()
})
