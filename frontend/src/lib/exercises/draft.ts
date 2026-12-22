import { emptyLog, isEmpty, sameLog, type Log } from './log'

/** A form being filled in. An amount is null while its field is empty. */
export interface Draft {
  mode: 'sets' | 'total'
  sets: (number | null)[]
  /** The grams of each set, only for exercises with weights. */
  weights?: (number | null)[]
  total: number | null
  selected: number
  /** Set while the timer runs. `from` is what the field held at the start. */
  timer: { startedAt: number; from: number } | null
  /** What the server held when the form was opened. */
  base: Log
}

export function draftFrom(log: Log, base: Log = log, weighted = false): Draft {
  return {
    mode: log.total === null ? 'sets' : 'total',
    sets: log.sets.length > 0 ? [...log.sets] : [null],
    total: log.total,
    ...(weighted && { weights: log.weights?.length ? [...log.weights] : [null] }),
    selected: Math.max(0, log.sets.length - 1),
    timer: null,
    base: { ...base, sets: [...base.sets] },
  }
}

export function toLog(draft: Draft): Log {
  if (draft.mode === 'total') return { sets: [], total: draft.total || null }
  const sets = draft.sets.filter((n): n is number => !!n)
  if (!draft.weights) return { sets, total: null }
  return { sets, total: null, weights: draft.weights.filter((_, i) => draft.sets[i]).map((g) => g ?? 0) }
}

/** Sets that cannot be saved yet, because their weight is not typed. */
export const lacksWeight = (draft: Draft) => !!draft.weights && draft.sets.some((n, i) => n && !draft.weights![i])

export const isDirty = (draft: Draft) => draft.timer !== null || !sameLog(toLog(draft), draft.base)

export const currentAmount = (draft: Draft) =>
  draft.mode === 'total' ? draft.total : draft.sets[draft.selected]

export function setCurrentAmount(draft: Draft, amount: number | null) {
  const value = amount !== null && amount > 0 ? amount : null
  if (draft.mode === 'total') draft.total = value
  else draft.sets[draft.selected] = value
}

/** Uses the clock, not a counter, so a locked phone does not lose time. */
export const timerAmount = (timer: { startedAt: number; from: number }, now: number) =>
  timer.from + Math.max(0, Math.floor((now - timer.startedAt) / 1000))

export function startTimer(draft: Draft, now: number) {
  draft.timer = { startedAt: now, from: currentAmount(draft) ?? 0 }
}

export function stopTimer(draft: Draft, now: number) {
  if (!draft.timer) return
  setCurrentAmount(draft, timerAmount(draft.timer, now))
  draft.timer = null
}

export function addSet(draft: Draft, amount: number | null) {
  draft.sets.push(amount)
  draft.weights?.push(draft.weights[draft.selected])
  draft.selected = draft.sets.length - 1
}

export function removeSelectedSet(draft: Draft) {
  draft.sets.splice(draft.selected, 1)
  draft.weights?.splice(draft.selected, 1)
  if (draft.sets.length === 0) {
    draft.sets.push(null)
    draft.weights?.push(null)
  }
  draft.selected = Math.min(draft.selected, draft.sets.length - 1)
}

export function changeMode(draft: Draft, mode: Draft['mode']) {
  if (mode === draft.mode) return
  if (mode === 'total') {
    draft.total = draft.sets.reduce<number>((a, n) => a + (n ?? 0), 0) || null
  } else if (draft.sets.reduce<number>((a, n) => a + (n ?? 0), 0) !== (draft.total ?? 0)) {
    // The total was changed, so the old sets no longer add up to it.
    draft.sets = [draft.total]
    draft.selected = 0
  }
  draft.mode = mode
}

// Drafts are kept on the phone, so typed numbers and a running timer survive a lost
// connection or a reload. The map covers browsers that refuse local storage.
const memory = new Map<string, string>()
const key = (person: number, date: string, slug: string) => `fitness:draft:${person}:${date}:${slug}`

export function saveDraft(person: number, date: string, slug: string, draft: Draft) {
  const k = key(person, date, slug)
  if (!isDirty(draft)) return removeDraft(person, date, slug)
  const json = JSON.stringify(draft)
  memory.set(k, json)
  try {
    localStorage.setItem(k, json)
  } catch {
    // Kept in memory only.
  }
}

export function loadDraft(person: number, date: string, slug: string): Draft | null {
  const k = key(person, date, slug)
  let json = memory.get(k) ?? null
  try {
    json ??= localStorage.getItem(k)
  } catch {
    // Local storage is not available.
  }
  return json ? (JSON.parse(json) as Draft) : null
}

export function removeDraft(person: number, date: string, slug: string) {
  const k = key(person, date, slug)
  memory.delete(k)
  try {
    localStorage.removeItem(k)
  } catch {
    // Local storage is not available.
  }
}

/**
 * Takes numbers typed for one day along to another, for the moment someone notices
 * they are on the wrong day. Only between days with nothing saved: anything else
 * would mix two days, so then the numbers wait where they were typed.
 */
export function moveDraft(person: number, slug: string, from: string, to: string, target: Log): 'moved' | 'kept' | 'none' {
  const draft = loadDraft(person, from, slug)
  if (!draft) return 'none'
  if (!isEmpty(draft.base) || !isEmpty(target) || loadDraft(person, to, slug)) return 'kept'
  removeDraft(person, from, slug)
  saveDraft(person, to, slug, { ...draft, base: emptyLog() })
  return 'moved'
}
