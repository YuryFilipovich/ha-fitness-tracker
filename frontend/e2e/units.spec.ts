import { expect, test, type Page } from './test'
import { open, openSettings } from './open'

const button = (page: Page, name: string | RegExp) => page.getByRole('button', { name, exact: typeof name === 'string' })

/** Miles or Kilometres, Pounds or Kilograms. */
async function choose(page: Page, ...names: string[]) {
  await openSettings(page, 'App')
  for (const name of names) {
    await button(page, name).tap()
    await expect(button(page, name)).toHaveAttribute('aria-pressed', 'true')
  }
}

test('switching units changes what is shown and no record', async ({ page, baseURL }) => {
  const put = async (path: string, data: object, method: 'put' | 'post' = 'put') => {
    const answer = await page.request[method](`api/${path}`, { data })
    expect(answer.ok(), await answer.text()).toBe(true)
    return answer.status() === 204 ? null : answer.json()
  }
  await page.context().addCookies([{ name: 'login', value: 'mila:mila', url: new URL(baseURL!).origin }])
  const { id } = await put('people', { name: 'Mila', colour: '#338ced', distance_sensor: 'sensor.example_unread' }, 'post')
  await put('me', { person_id: id })
  const { today } = await (await page.request.get(`api/people/${id}/running`)).json()
  const yesterday = new Date(Date.parse(today) - 86_400_000).toISOString().slice(0, 10)
  await put(`people/${id}/days/${yesterday}`, { steps: 7000, distance_km: 5.2 })
  await put(`people/${id}/runs`, { key: 'mila-1', date: today, distance_m: 5000, seconds: 1500, pulse: null, note: '' }, 'post')
  await put(`people/${id}/exercises`, { name: 'Deadlift', unit: 'weight', count_name: '', hint: '', shown: true }, 'post')
  await put(`people/${id}/exercises`, { name: 'Rowing', unit: 'kilometres', count_name: '', hint: '', shown: true }, 'post')
  await put(`people/${id}/body`, { on: true })
  await put(`people/${id}/body/${yesterday}`, { weight_g: 71_400, waist_mm: 803 })
  const saved = async () => {
    const all = await Promise.all(
      ['running', `days?from=${yesterday}&to=${yesterday}`, `body`, `exercise-days/${today}`, 'weekly-goals'].map(async (p) => {
        const got = await (await page.request.get(`api/people/${id}/${p}`)).json()
        delete got.last_sync
        return got
      }),
    )
    return JSON.stringify(all)
  }

  // Everything saved in metric units, with a goal and a set.
  await page.goto('')
  await openSettings(page, 'Exercises')
  await page.getByRole('switch', { name: /Weekly goals/ }).tap()
  const goal = page.getByRole('list', { name: 'Weekly goals' }).getByLabel('Rowing', { exact: true })
  await goal.fill('30')
  await goal.blur()
  await expect(page.getByText('km a week')).toBeVisible()
  await open(page, 'Today')
  await page.getByRole('region', { name: 'Exercises' }).getByRole('button', { name: /^Deadlift/ }).tap()
  await page.getByLabel('Set 1, repetitions').fill('8')
  await page.getByLabel('Set 1, weight in kg').fill('60')
  await button(page, 'Save 1 set').tap()
  await expect(page.getByRole('region', { name: 'Exercises' })).toContainText('8 × 60 kg')
  const before = await saved()

  await choose(page, 'Miles', 'Pounds')
  await openSettings(page, 'Exercises')
  await expect(goal).toHaveValue('18.64')
  await goal.focus()
  await goal.blur()

  // Forms opened and saved without a change must not round anything.
  await open(page, 'Running')
  const list = page.getByRole('region', { name: 'All runs' })
  await expect(list).toContainText('3.11 mi')
  await expect(list).toContainText('8:03 /mi')
  await list.getByRole('button', { name: /3.11 mi/ }).tap()
  await expect(page.getByLabel('Distance, mi')).toHaveValue('3.11')
  await button(page, 'Save run').tap()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await open(page, 'Progress')
  const card = page.getByRole('region', { name: 'Measurements' })
  await expect(card).toContainText('157.4 lb')
  await expect(card).toContainText('31.6 in')
  await button(page, 'All entries').tap()
  await card.getByRole('button', { name: /^Edit/ }).tap()
  await expect(page.getByLabel('Weight, lb')).toHaveValue('157.41')
  await page.getByRole('dialog').getByRole('button', { name: 'Save' }).tap()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await open(page, 'Days')
  await page.getByRole('button', { name: /Yesterday/ }).tap()
  await expect(page.getByLabel('Distance, mi')).toHaveValue('3.23')
  await button(page, 'Save').tap()
  await expect(page.getByLabel('Distance, mi')).toHaveCount(0)
  expect(await saved()).toBe(before)

  // What is typed in miles and pounds reads back the same.
  await open(page, 'Today')
  const today_ = page.getByRole('region', { name: 'Exercises' })
  await expect(today_).toContainText('8 × 132.28 lb')
  await today_.getByRole('button', { name: /^Deadlift/ }).tap()
  await page.getByLabel('Set 1, weight in lb').fill('135')
  await button(page, '+5 lb').tap()
  await expect(page.getByLabel('Set 1, weight in lb')).toHaveValue('140')
  await button(page, 'Save 1 set').tap()
  await expect(today_).toContainText('8 × 140 lb')
  await today_.getByRole('button', { name: /^Rowing/ }).tap()
  await page.getByLabel('Set 1').fill('3.1')
  await button(page, 'Save 3.1 mi').tap()
  await expect(today_).toContainText('3.1 mi')
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)

  // The units follow the login to other profiles, and nobody else gets them.
  await button(page, 'Rita').tap()
  await open(page, 'Running')
  await expect(page.getByRole('region', { name: 'All runs' })).toContainText('6.56 mi')
  const rita = (await (await page.request.get('api/people')).json()).find((p: { name: string }) => p.name === 'Rita')
  expect(rita.distance_unit).toBe('km')

  await choose(page, 'Kilometres', 'Kilograms')
  await open(page, 'Running')
  await expect(page.getByRole('region', { name: 'All runs' })).toContainText('10.55 km')
})

test('a new exercise has a card, a graph and records on Progress', async ({ page }) => {
  const form = page.getByRole('dialog')
  await page.goto('')
  await page.getByRole('button', { name: 'Rita' }).click()
  await page.getByRole('button', { name: '+ Your own exercise' }).click()
  await form.getByLabel('Name').fill('Ring rows')
  await form.getByRole('button', { name: 'Save exercise' }).click()
  await expect(form).toHaveCount(0)

  // The card is there before anything is logged.
  await open(page, 'Progress')
  const card = page.getByRole('group', { name: 'Exercise', exact: true }).getByRole('button', { name: 'Ring rows' })
  await card.click()
  const graph = page.getByRole('region', { name: 'Ring rows', exact: true })
  await expect(graph).toContainText('Nothing logged')

  await open(page, 'Today')
  await page.locator('li button').filter({ hasText: 'Ring rows' }).click()
  await page.getByLabel('Set 1').fill('14')
  await page.keyboard.press('Enter')
  await expect(page.locator('li button').filter({ hasText: 'Ring rows' })).toContainText('14')
  await open(page, 'Progress')
  await expect(card).toContainText('14')
  await card.click()
  await expect(graph).toContainText('14 reps')
  await expect(graph.locator('svg path')).toHaveCount(1)
  await expect(page.getByRole('region', { name: 'Records' })).toContainText('Ring rows, best set')
  await expect(page.getByRole('region', { name: 'Records' })).toContainText('Ring rows, best day')
})
