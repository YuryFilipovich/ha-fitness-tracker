import { expect, test } from '@playwright/test'

test('add the two people the other tests use', async ({ request }) => {
  for (const name of ['Anna', 'Ben']) {
    const created = await request.post('api/people', { data: { name, colour: '#ff7a1a' } })
    expect(created.ok()).toBe(true)
  }
})
