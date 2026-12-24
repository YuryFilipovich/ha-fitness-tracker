import { expect, test as base, type Download } from '@playwright/test'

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

/** The name of a saved file. WebKit on some Linux systems writes "_" for each space. */
export const savedName = (file: Download) =>
  file.page().context().browser()?.browserType().name() === 'webkit' ? file.suggestedFilename().replaceAll('_', ' ') : file.suggestedFilename()
