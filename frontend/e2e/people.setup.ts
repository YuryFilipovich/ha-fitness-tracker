import { expect, test } from '@playwright/test'

test('add the people the other tests use', async ({ request }) => {
  // Pia, Paul, Sam, Uma and Hugo have nothing recorded when their tests start. Only Sam tracks
  // sleep, with a sensor that has not changed since Home Assistant restarted.
  for (const name of ['Anna', 'Ben', 'Pia', 'Paul', 'Rita', 'Tom', 'Sam', 'Uma', 'Hugo']) {
    const step_goal = name === 'Pia' ? 3_650_000 : null
    const created = await request.post('api/people', { data: { name, colour: '#ff7a1a', step_goal, sleep_sensor: name === 'Sam' ? 'sensor.example_unsynced_sleep' : '' } })
    expect(created.ok()).toBe(true)
  }
})
