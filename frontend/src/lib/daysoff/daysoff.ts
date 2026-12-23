import { addDays } from '../exercises/log'
import type { IconName } from '../Icon.svelte'

export type Reason = 'rest' | 'sick' | 'holiday'
/** Reason is null for everyone who may not know it. */
export type DayOff = { date: string; reason: Reason | null }
export type DaysOff = {
  today: string
  may_change: boolean
  /** The reasons stay with one Home Assistant login. */
  private: boolean
  /** Oldest first, also those still to come. */
  days: DayOff[]
}

export const reasons: { id: Reason; name: string; icon: IconName }[] = [
  { id: 'rest', name: 'Rest', icon: 'rest' },
  { id: 'sick', name: 'Sick', icon: 'sick' },
  { id: 'holiday', name: 'Holiday', icon: 'holiday' },
]

/** The most days that can be marked at once, and how far ahead. */
export const mostDays = 366

/** Every date from one to the other, both included. Empty if they are the wrong way round. */
export function datesBetween(from: string, to: string): string[] {
  const out: string[] = []
  // One more than allowed is enough to see that it is too long.
  for (let date = from; date <= to && out.length <= mostDays; date = addDays(date, 1)) out.push(date)
  return out
}

export type Period = { from: string; to: string; days: number; reason: Reason | null }

/** Days that follow each other for the same reason, as one period. The newest comes first. */
export function periods(days: DayOff[]): Period[] {
  const out: Period[] = []
  for (const d of days) {
    const last = out.at(-1)
    if (last && last.reason === d.reason && addDays(last.to, 1) === d.date) {
      last.to = d.date
      last.days++
    } else {
      out.push({ from: d.date, to: d.date, days: 1, reason: d.reason })
    }
  }
  return out.reverse()
}
