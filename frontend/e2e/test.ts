import { expect, test as base } from '@playwright/test'

export * from '@playwright/test'

/** Every test also fails when a script on one of its pages does, even if nothing shows it. */
export const test = base.extend<{ noErrors: void }>({
  noErrors: [
    async ({ context }, use) => {
      const errors: string[] = []
      context.on('weberror', (e) => errors.push(e.error().stack ?? String(e.error())))
      await use()
      expect(errors, 'errors in the page').toEqual([])
    },
    { auto: true },
  ],
})
