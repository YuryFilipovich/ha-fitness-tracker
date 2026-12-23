import type { Page } from '@playwright/test'

type Section = 'Features' | 'Exercises' | 'Reminders' | 'People' | 'App'

export const tab = (page: Page, name: string) => page.getByRole('navigation').getByRole('button', { name })
export const gear = (page: Page) => page.getByRole('button', { name: 'Settings', exact: true })

/** Opens a tab, or a page of Progress. */
export async function open(page: Page, name: string) {
  if (['Island', 'Running', 'Days', 'Wrapped'].includes(name)) await tab(page, 'Progress').first().click()
  await tab(page, name).first().click()
}

export async function openSettings(page: Page, section: Section = 'Features') {
  await gear(page).click()
  await tab(page, section).click()
}
