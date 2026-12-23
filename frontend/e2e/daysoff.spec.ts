import { expect, test, type Page } from '@playwright/test'

const tab = (page: Page, name: string) => page.getByRole('navigation').getByRole('button', { name })
const login = (page: Page, id: string, baseURL: string) =>
  page.context().addCookies([{ name: 'login', value: encodeURIComponent(`${id}:${id}`), url: new URL(baseURL).origin }])

async function person(page: Page, name: string) {
  const answer = await page.request.post('api/people', { data: { name, colour: '#338ced', step_goal: 3_650_000 } })
  expect(answer.ok(), await answer.text()).toBe(true)
  const id = (await answer.json()).id as number
  const { today } = await (await page.request.get(`api/people/${id}/progress`)).json()
  const ago = (n: number) => new Date(Date.parse(today) - n * 86_400_000).toISOString().slice(0, 10)
  return { id, today, ago }
}

test('sick days marked afterwards bring a streak back, and can be undone', async ({ page }) => {
  const { id, ago } = await person(page, 'Iris')
  for (const n of [1, 5, 6, 7]) {
    expect((await page.request.put(`api/people/${id}/days/${ago(n)}`, { data: { steps: 12_000 } })).ok()).toBe(true)
  }
  await page.addInitScript((id) => localStorage.setItem('fitness-person', String(id)), id)
  await page.goto('')
  const streaks = page.getByRole('region', { name: 'Streaks' })
  await expect(streaks.locator('.figure')).toHaveText('1 day')

  await streaks.getByRole('button', { name: 'Rest, sick or holiday?' }).tap()
  const dialog = page.getByRole('dialog')
  await expect(dialog).toContainText('everyone who opens the app can see the reasons')
  await dialog.getByText('Sick', { exact: true }).tap()
  await dialog.getByLabel('First day').fill(ago(4))
  await dialog.getByLabel('Last day').fill(ago(5))
  await dialog.getByRole('button', { name: /^Mark/ }).tap()
  await expect(dialog.getByRole('alert')).toContainText('before the first one')
  await dialog.getByLabel('Last day').fill(ago(2))
  await dialog.getByRole('button', { name: 'Mark 3 days' }).tap()
  await expect(dialog.getByRole('status')).toContainText('Active streak: 4 days')
  await expect(dialog.getByRole('listitem')).toContainText('Sick · 3 days')

  await dialog.getByRole('button', { name: 'Undo' }).tap()
  await expect(dialog.getByRole('status')).toContainText('Active streak: 1 day')
  await expect(dialog.getByRole('listitem')).toHaveCount(0)

  // From the list of past days, one missed day at a time.
  await dialog.getByRole('button', { name: 'Close' }).tap()
  await tab(page, 'Days').tap()
  await page.locator(`[data-date="${ago(3)}"] .day`).tap()
  await page.getByRole('button', { name: 'Rest, sick or holiday?' }).tap()
  await expect(dialog.getByLabel('First day')).toHaveValue(ago(3))
  await dialog.getByRole('button', { name: 'Mark this day' }).tap()
  await expect(dialog.getByRole('listitem')).toContainText('Rest')
  await dialog.getByRole('button', { name: 'Close' }).tap()
  await expect(page.locator(`[data-date="${ago(3)}"] .when`)).toContainText('day off')

  await tab(page, 'Settings').tap()
  await page.getByRole('switch', { name: /Rest, sick and holiday days/ }).tap()
  await tab(page, 'Today').tap()
  await expect(streaks).toBeVisible()
  await expect(streaks.getByRole('button')).toHaveCount(0)
})

test('others see that a day was off, but not why', async ({ page, browser, baseURL }) => {
  const { id, today } = await person(page, 'Vera')
  await login(page, 'vera', baseURL!)
  expect((await page.request.put('api/me', { data: { person_id: id } })).ok()).toBe(true)
  await page.goto('')
  await page.getByRole('button', { name: 'Rest, sick or holiday?' }).tap()
  const dialog = page.getByRole('dialog')
  await expect(dialog).toContainText('but not why')
  await dialog.getByText('Sick', { exact: true }).tap()
  await dialog.getByRole('button', { name: 'Mark this day' }).tap()
  await expect(dialog.getByRole('listitem')).toContainText('Sick')
  await dialog.getByRole('button', { name: 'Close' }).tap()
  await expect(page.getByText('Marked as a day off')).toBeVisible()
  await expect(page.getByRole('region', { name: 'Streaks' })).toContainText('Today is a day off.')

  const other = await (await browser.newContext({ baseURL, hasTouch: true, viewport: { width: 390, height: 844 } })).newPage()
  await login(other, 'viktor', baseURL!)
  const viktor = await person(other, 'Viktor')
  await other.request.put('api/me', { data: { person_id: viktor.id } })
  await other.goto('')
  await other.getByRole('button', { name: 'Vera' }).tap()
  await other.getByRole('button', { name: 'Rest, sick or holiday?' }).tap()
  const theirs = other.getByRole('dialog')
  await expect(theirs).toContainText('Only Vera can mark days')
  await expect(theirs.getByRole('listitem')).toContainText('Day off')
  await expect(theirs.getByRole('listitem')).not.toContainText('Sick')
  await expect(theirs.getByRole('button', { name: /Mark|Remove/ })).toHaveCount(0)
  expect(await (await other.request.get(`api/people/${id}/days-off`)).json()).toMatchObject({ days: [{ date: today, reason: null }] })
  await other.context().close()
})
