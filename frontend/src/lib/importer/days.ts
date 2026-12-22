/** What a file says about one date. Null means nothing. */
export type DayValues = { date: string; steps: number | null; distance_km: number | null; sleep_min: number | null }

/** A phone, watch or app that recorded something, for exports that keep them apart. */
export type Source = { id: string; name: string; kind: 'watch' | 'phone' | 'app'; steps: number; nights: number; from: string; to: string }

/** What was read from the chosen files. */
export type Found = {
  /** Where the data comes from, such as "Apple Health". */
  source: string
  days: DayValues[]
  sources: Source[]
  /** Values that cannot be right, such as 500,000 steps in a day. They are left out. */
  impossible: number
}

/** Limits of the server for one day. */
const limits = { steps: 200_000, distance_km: 300, sleep_min: 24 * 60 }

/** Collects values by date and hands them out clean: whole numbers, in order, only finished days. */
export class Days {
  private days = new Map<string, DayValues>()

  private day(date: string): DayValues {
    let day = this.days.get(date)
    if (!day) this.days.set(date, (day = { date, steps: null, distance_km: null, sleep_min: null }))
    return day
  }

  add(date: string, metric: keyof typeof limits, value: number) {
    const day = this.day(date)
    day[metric] = (day[metric] ?? 0) + value
  }

  /** For files that hold the same day several times, once per device. */
  highest(date: string, metric: keyof typeof limits, value: number) {
    const day = this.day(date)
    day[metric] = Math.max(day[metric] ?? 0, value)
  }

  finish(today: string): { days: DayValues[]; impossible: number } {
    let impossible = 0
    const days = [...this.days.values()]
      .filter((d) => d.date >= '2000-01-01' && d.date < today)
      .sort((a, b) => (a.date < b.date ? -1 : 1))
      .map((d) => {
        const clean = { ...d }
        for (const metric of ['steps', 'distance_km', 'sleep_min'] as const) {
          let value = d[metric]
          if (value !== null) value = metric === 'distance_km' ? Math.round(value * 1000) / 1000 : Math.round(value)
          if (value !== null && value > limits[metric]) {
            impossible++
            value = null
          }
          // Nothing counted is the same as nothing known.
          clean[metric] = value || null
        }
        return clean
      })
      .filter((d) => d.steps !== null || d.distance_km !== null || d.sleep_min !== null)
    return { days, impossible }
  }
}

/** The number of a calendar date, counted from 1970, and back. */
export const dayNumber = (year: number, month: number, day: number) => Date.UTC(year, month - 1, day) / 86_400_000
export const dateOf = (n: number) => new Date(n * 86_400_000).toISOString().slice(0, 10)
