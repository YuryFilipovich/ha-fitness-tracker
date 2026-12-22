import { expect, test, type Page } from '@playwright/test'

const button = (page: Page, name: string | RegExp) => page.getByRole('button', { name, exact: typeof name === 'string' })
const tab = (page: Page, name: string) => page.getByRole('navigation').getByRole('button', { name })

test('comparing is off until each person joins, and a challenge has to be accepted', async ({ page }) => {
  await page.goto('')
  await button(page, 'Rita').tap()
  await expect(tab(page, 'Today')).toBeVisible()
  await expect(tab(page, 'Together')).toBeHidden()
  await tab(page, 'Settings').tap()
  await page.getByRole('switch', { name: /Compare Rita/ }).tap()
  await tab(page, 'Together').tap()
  await expect(page.getByText('Nobody else takes part yet')).toBeVisible()
  await expect(page.getByText('Tom')).toHaveCount(1) // only as a profile to switch to

  await button(page, 'Tom').tap()
  await page.getByRole('switch', { name: /Compare Tom/ }).tap()
  await expect(page.getByRole('region', { name: 'Steps', exact: true })).toContainText('Rita')

  await button(page, 'Rita').tap()
  await button(page, 'New challenge').tap()
  await page.getByRole('dialog').getByRole('button', { name: /^Together/ }).tap()
  await page.getByLabel(/Target together/).fill('300 000')
  await button(page, 'Start challenge').tap()
  const challenge = page.getByRole('region', { name: /300 000 steps together/ })
  await expect(challenge).toContainText('Waiting for an answer from Tom')

  await button(page, 'Tom').tap()
  await expect(tab(page, 'Together')).toContainText('1')
  await expect(challenge).toContainText('Rita invites you')
  await challenge.getByRole('button', { name: 'Take part' }).tap()
  await expect(challenge).toContainText('300,000 steps to go')
  await expect(challenge.getByRole('list')).toContainText('Tom')

  // Leaving takes Tom out of everything at once.
  await tab(page, 'Settings').tap()
  await page.getByRole('switch', { name: /Compare Tom/ }).tap()
  await expect(tab(page, 'Together')).toBeHidden()
  await button(page, 'Rita').tap()
  await tab(page, 'Together').tap()
  await expect(page.getByText('Nobody else takes part yet')).toBeVisible()
  await expect(challenge.getByRole('list')).not.toContainText('Tom')
})
