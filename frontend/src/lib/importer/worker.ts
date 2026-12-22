import type { Found } from './days'
import { read, type Options, type Reading } from './read'
import { ImportError } from './zip'

// Reading takes seconds for a large export, so it runs beside the page. The file never
// leaves the device: only the totals of each day come back.
export type Ask = { files: File[]; today: string; timeZone: string } | { off: string[] }
export type Answer = { progress: number } | { found: Found } | { error: string }

const scope = self as unknown as { postMessage: (a: Answer) => void; onmessage: (e: MessageEvent<Ask>) => void }
let reading: Reading | null = null

scope.onmessage = async ({ data }) => {
  try {
    if ('files' in data) {
      const options: Options = { ...data, progress: (progress) => scope.postMessage({ progress }) }
      reading = await read(data.files, options)
      scope.postMessage({ found: reading([]) })
    } else if (reading) scope.postMessage({ found: reading(data.off) })
  } catch (err) {
    console.error(err)
    scope.postMessage({ error: err instanceof ImportError ? err.message : 'This file could not be read. It may be damaged; export it again.' })
  }
}
