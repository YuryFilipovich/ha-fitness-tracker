import { expect, test } from '@playwright/test'

test('add the people the other tests use', async ({ request }) => {
  // Pia and Paul have nothing recorded when their tests start.
  for (const name of ['Anna', 'Ben', 'Pia', 'Paul']) {
    const step_goal = name === 'Pia' ? 3_650_000 : null
    const created = await request.post('api/people', { data: { name, colour: '#ff7a1a', step_goal } })
    expect(created.ok()).toBe(true)
  }
})
