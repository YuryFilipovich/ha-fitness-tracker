import { addDays } from '../exercises/log'
import { weekday } from '../progress'

export type Run = {
  id: number
  date: string
  distance_m: number
  seconds: number
  pulse: number | null
  note: string
}
export type Race = { id: number; name: string; date: string; distance_m: number }
export type RunningData = { today: string; runs: Run[]; races: Race[] }

export const kilometres = (m: number, digits = 1) =>
  (m / 1000).toLocaleString('en-GB', { maximumFractionDigits: digits })

/** 48:05, or 2:03:11 from an hour on. */
export function clockTime(seconds: number): string {
  const s = Math.round(seconds)
  const two = (n: number) => String(n).padStart(2, '0')
  const h = Math.floor(s / 3600)
  const rest = `${h ? two(Math.floor((s % 3600) / 60)) : Math.floor(s / 60)}:${two(s % 60)}`
  return h ? `${h}:${rest}` : rest
}

/** Seconds per kilometre. */
export const paceOf = (r: Pick<Run, 'distance_m' | 'seconds'>) => r.seconds / (r.distance_m / 1000)

export const daysBetween = (from: string, to: string) => Math.round((Date.parse(to) - Date.parse(from)) / 86_400_000)

export const sumMetres = (runs: Run[], from: string, to: string) =>
  runs.reduce((sum, r) => (r.date >= from && r.date <= to ? sum + r.distance_m : sum), 0)

/** The longest run; the first one if several are equally long. Runs are newest first. */
export const longest = (runs: Run[]): Run | null =>
  runs.reduce<Run | null>((best, r) => (!best || r.distance_m >= best.distance_m ? r : best), null)

/** The fastest average pace among runs of at least this length. */
export const fastest = (runs: Run[], metres: number): Run | null =>
  runs
    .filter((r) => r.distance_m >= metres)
    .reduce<Run | null>((best, r) => (!best || paceOf(r) <= paceOf(best) ? r : best), null)

/** The runs that were the longest ever on the day they were run, without the very first one. */
export function longestYet(runs: Run[]): Set<number> {
  const ids = new Set<number>()
  let best = 0
  for (const r of [...runs].reverse()) {
    if (best && r.distance_m > best) ids.add(r.id)
    best = Math.max(best, r.distance_m)
  }
  return ids
}

/** The Monday and distance of the week with the most kilometres. */
export function biggestWeek(runs: Run[]): { monday: string; metres: number } | null {
  const weeks = new Map<string, number>()
  for (const r of runs) {
    const monday = addDays(r.date, -weekday(r.date))
    weeks.set(monday, (weeks.get(monday) ?? 0) + r.distance_m)
  }
  return [...weeks].reduce<{ monday: string; metres: number } | null>(
    (best, [monday, metres]) => (!best || metres >= best.metres ? { monday, metres } : best),
    null,
  )
}

export type Estimate = { seconds: number; from: Run }

/**
 * A race time from the best run of the last 90 days, with Riegel's formula:
 * time × (race distance ÷ run distance) ^ 1.06. Runs under a quarter of the race
 * distance, or under 3 km, say too little and are left out.
 */
export function estimate(runs: Run[], metres: number, today: string): Estimate | null {
  const from = addDays(today, -90)
  let best: Estimate | null = null
  for (const r of runs) {
    if (r.date < from || r.distance_m < Math.max(3000, metres / 4)) continue
    const seconds = r.seconds * (metres / r.distance_m) ** 1.06
    if (!best || seconds < best.seconds) best = { seconds, from: r }
  }
  return best
}

/** The run that finished a race: the one on its day that covers the distance, allowing for GPS error. */
export const resultOf = (race: Race, runs: Run[]): Run | null =>
  runs.find((r) => r.date === race.date && r.distance_m >= race.distance_m * 0.97) ?? null

/** The next race, or the last one that was run. */
export const mainRace = (races: Race[], today: string): Race | null =>
  races.find((r) => r.date >= today) ?? races.at(-1) ?? null

/** The average pace of each run and the four before it, weighted by distance. Oldest first. */
export function paceTrend(runs: Run[]): { run: Run; average: number }[] {
  const ordered = [...runs].reverse()
  return ordered.map((run, i) => {
    const last = ordered.slice(Math.max(0, i - 4), i + 1)
    return {
      run,
      average: last.reduce((a, r) => a + r.seconds, 0) / (last.reduce((a, r) => a + r.distance_m, 0) / 1000),
    }
  })
}
