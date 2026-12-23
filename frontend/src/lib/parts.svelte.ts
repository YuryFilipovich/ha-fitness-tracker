/**
 * The pages of the app, each in a file of its own, so that Today opens without loading
 * the rest. They follow a moment later, so that changing the page needs no waiting.
 */
const files = {
  progress: () => import('./Progress.svelte'),
  island: () => import('./island/Island.svelte'),
  running: () => import('./running/Running.svelte'),
  days: () => import('./metrics/PastDays.svelte'),
  wrapped: () => import('./wrapped/Wrapped.svelte'),
  together: () => import('./household/Together.svelte'),
  journey: () => import('./journey/Journey.svelte'),
  settings: () => import('./Settings.svelte'),
  islandCard: () => import('./island/IslandCard.svelte'),
}
export type Part = keyof typeof files
type Loaded = { [P in Part]?: Awaited<ReturnType<(typeof files)[P]>>['default'] }

export const parts = $state<Loaded>({})
/** A part that is needed now did not arrive: no connection, or the app was updated since the page was opened. */
export const missing = $state({ part: null as Part | null })

async function load<P extends Part>(part: P) {
  if (!parts[part]) parts[part] = (await files[part]()).default as Loaded[P]
}

export async function need(part: Part) {
  missing.part = null
  try {
    await load(part)
  } catch {
    missing.part = part
  }
}

let started = false
/** Loads what is left, one after the other, once the first page is there. */
export function loadRest() {
  if (started) return
  started = true
  setTimeout(async () => {
    for (const part of Object.keys(files) as Part[]) await load(part).catch(() => {}) // asked for again when it is needed
  }, 1000)
}
