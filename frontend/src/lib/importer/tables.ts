import { typedNumber, typedWhole } from '../key'
import { dateOf, dayNumber, Days, type Found } from './days'
import { ImportError, text, type Entry } from './zip'

/** Splits CSV text into rows. The separator is the one that the first line uses most. */
export function parseCSV(content: string): string[][] {
  const first = content.slice(0, content.search(/[\r\n]|$/))
  const separator = [',', ';', '\t'].sort((a, b) => first.split(b).length - first.split(a).length)[0]
  const rows: string[][] = []
  let row: string[] = []
  let cell = ''
  let quoted = false
  for (let i = content.charCodeAt(0) === 0xfeff ? 1 : 0; i < content.length; i++) {
    const c = content[i]
    if (quoted) {
      if (c !== '"') cell += c
      else if (content[i + 1] === '"') cell += content[i++]
      else quoted = false
    } else if (c === '"') quoted = true
    else if (c === separator) {
      row.push(cell)
      cell = ''
    } else if (c === '\n' || c === '\r') {
      if (c === '\r' && content[i + 1] === '\n') i++
      row.push(cell)
      rows.push(row)
      row = []
      cell = ''
    } else cell += c
  }
  if (cell || row.length) rows.push([...row, cell])
  return rows.filter((r) => r.some((c) => c.trim()))
}

type Column = { metric: 'steps' | 'distance_km' | 'sleep_min'; factor: number }

/** The headings that are understood, without spaces, brackets and capitals. */
const columns: Record<string, Column> = {}
const name = (names: string, metric: Column['metric'], factor = 1) => names.split(' ').forEach((n) => (columns[n] = { metric, factor }))
name('steps stepcount totalsteps', 'steps')
name('distancekm distancekilometres distancekilometers', 'distance_km')
name('distancem distancemetres distancemeters', 'distance_km', 0.001)
name('distancemi distancemiles', 'distance_km', 1.609344)
name('sleepminutes sleepmin sleepmins minutesasleep', 'sleep_min')
name('sleephours sleeph hoursasleep', 'sleep_min', 60)

const heading = (s: string) => s.toLowerCase().replace(/[^\p{L}\d]/gu, '')

/** Finds out how the dates of a file are written, and turns them into YYYY-MM-DD. */
export function dateReader(samples: string[]): (text: string) => string | null {
  // 3/4/2027 is a day in March or in April. One date with a number above 12 settles it.
  const slashed = samples.map((s) => /^(\d{1,2})\/(\d{1,2})\/\d{4}/.exec(s.trim())).filter((m) => m !== null)
  const dayFirst = slashed.some((m) => +m[1] > 12)
  const monthFirst = slashed.some((m) => +m[2] > 12)
  if (slashed.length && dayFirst === monthFirst) {
    throw new ImportError('It is not clear which number in the dates is the day and which is the month. Write dates like 2027-03-02.')
  }
  return (text) => {
    const t = text.trim()
    const iso = /^(\d{4})[-/.](\d{1,2})[-/.](\d{1,2})(?!\d)/.exec(t)
    const other = /^(\d{1,2})([/.])(\d{1,2})\2(\d{4})(?!\d)/.exec(t)
    let parts: number[]
    if (iso) parts = [+iso[1], +iso[2], +iso[3]]
    else if (other) parts = other[2] === '/' && monthFirst ? [+other[4], +other[1], +other[3]] : [+other[4], +other[3], +other[1]]
    else return null
    const date = dateOf(dayNumber(parts[0], parts[1], parts[2]))
    return date === parts.map((n, i) => String(n).padStart(i ? 2 : 4, '0')).join('-') ? date : null
  }
}

function amount(cell: string, metric: Column['metric']): number | null {
  if (metric === 'steps') {
    const whole = typedWhole(cell)
    // Some apps write 5234.0.
    return Number.isNaN(whole) && /^\s*\d+\.\d{1,2}\s*$/.test(cell) ? Number(cell) : whole
  }
  return typedNumber(cell)
}

/** One row per day, with headings such as date, steps, distance_km and sleep_minutes. */
export async function readTable(entries: Entry[], source: string, today: string): Promise<Found> {
  const days = new Days()
  const seen = new Set<string>()
  for (const entry of entries) {
    const [head = [], ...rows] = parseCSV(await text(entry))
    const names = head.map(heading)
    const dateAt = names.findIndex((n) => n === 'date' || n === 'day')
    const found = names.map((n) => columns[n])
    if (dateAt < 0 || !found.some(Boolean)) {
      throw new ImportError(
        source === 'Google Fit'
          ? 'The headings in this file are not in English. Set your Google Account to English, export again, or rename them as shown under CSV file.'
          : 'The first line must name the columns: date, and then steps, distance_km or sleep_minutes. The example under CSV file shows it.',
      )
    }
    const read = dateReader(rows.map((r) => r[dateAt] ?? ''))
    rows.forEach((row, i) => {
      const date = read(row[dateAt] ?? '')
      if (!date) throw new ImportError(`Line ${i + 2} of ${entry.name} has no date that can be read. Write dates like 2027-03-02.`)
      if (seen.has(date)) throw new ImportError(`${date} is in the file more than once. Each day needs one line.`)
      seen.add(date)
      found.forEach((column, at) => {
        if (!column) return
        const value = amount(row[at] ?? '', column.metric)
        if (Number.isNaN(value)) throw new ImportError(`Line ${i + 2} of ${entry.name}: "${row[at].slice(0, 40)}" is not a number.`)
        if (value !== null) days.add(date, column.metric, value * column.factor)
      })
    })
  }
  return { source, sources: [], ...days.finish(today) }
}

/** Samsung puts a line about the file before the headings, and long prefixes before some of them. */
async function samsungRows(entry: Entry): Promise<Record<string, string>[]> {
  const content = await text(entry)
  const [head = [], ...rows] = parseCSV(content.slice(content.indexOf('\n') + 1))
  const names = head.map((h) => h.trim().split('.').at(-1)!)
  return rows.map((r) => Object.fromEntries(names.map((n, i) => [n, r[i] ?? ''])))
}

/** A moment as milliseconds: a number, or "2027-03-01 22:14:00.000" in UTC. */
const moment = (s: string) => (/^\d{9,}$/.test(s) ? Number(s) : Date.parse(`${s.trim().replace(' ', 'T')}Z`))

export const samsung = {
  days: /com\.samsung\.shealth\.tracker\.pedometer_day_summary\.[^/]*csv$/,
  trend: /com\.samsung\.shealth\.step_daily_trend\.[^/]*csv$/,
  sleep: /com\.samsung\.shealth\.sleep\.\d[^/]*csv$/,
}

export async function readSamsung(entries: Entry[], today: string): Promise<Found> {
  const days = new Days()
  const summaries = entries.filter((e) => samsung.days.test(e.name))
  for (const entry of summaries.length ? summaries : entries.filter((e) => samsung.trend.test(e.name))) {
    // A day is there once per device and once for all together, so the highest one counts.
    for (const row of await samsungRows(entry)) {
      const at = moment(row.day_time ?? '')
      if (!Number.isFinite(at)) continue
      const date = new Date(at).toISOString().slice(0, 10)
      days.highest(date, 'steps', Number(row.step_count ?? row.count) || 0)
      days.highest(date, 'distance_km', (Number(row.distance) || 0) / 1000)
    }
  }
  const nights = new Map<string, { from: number; to: number; minutes: number }[]>()
  for (const entry of entries.filter((e) => samsung.sleep.test(e.name))) {
    for (const row of await samsungRows(entry)) {
      const offset = /^UTC([+-])(\d{2}):?(\d{2})$/.exec(row.time_offset ?? '')
      const shift = offset ? (offset[1] === '-' ? -1 : 1) * (+offset[2] * 60 + +offset[3]) : 0
      const from = moment(row.start_time ?? '') / 60_000 + shift
      const to = moment(row.end_time ?? '') / 60_000 + shift
      if (!(to > from)) continue
      const slept = Number(row.sleep_duration)
      const date = dateOf(Math.floor((to + 6 * 60) / (24 * 60)))
      nights.set(date, [...(nights.get(date) ?? []), { from, to, minutes: slept > 0 ? Math.min(slept, to - from) : to - from }])
    }
  }
  for (const [date, parts] of nights) {
    // The watch and the phone can both have the same night.
    const kept: typeof parts = []
    for (const p of parts.sort((a, b) => b.minutes - a.minutes)) {
      if (kept.every((k) => p.to <= k.from || p.from >= k.to)) kept.push(p)
    }
    days.add(date, 'sleep_min', kept.reduce((a, p) => a + p.minutes, 0))
  }
  return { source: 'Samsung Health', sources: [], ...days.finish(today) }
}

export const garmin = { days: /UDSFile_[^/]*\.json$/, sleep: /_sleepData\.json$/ }

export async function readGarmin(entries: Entry[], today: string): Promise<Found> {
  const days = new Days()
  for (const entry of entries) {
    const steps = garmin.days.test(entry.name)
    if (!steps && !garmin.sleep.test(entry.name)) continue
    for (const d of await list(entry)) {
      const date = String(d.calendarDate ?? '')
      if (!/^\d{4}-\d\d-\d\d$/.test(date)) continue
      if (steps) {
        days.highest(date, 'steps', Number(d.totalSteps) || 0)
        days.highest(date, 'distance_km', (Number(d.totalDistanceMeters) || 0) / 1000)
      } else {
        const asleep = [d.deepSleepSeconds, d.lightSleepSeconds, d.remSleepSeconds].reduce((a: number, s) => a + (Number(s) || 0), 0)
        days.highest(date, 'sleep_min', asleep / 60)
      }
    }
  }
  return { source: 'Garmin', sources: [], ...days.finish(today) }
}

export const fitbit = /(?:^|\/)(steps|distance|sleep)-\d{4}-\d\d-\d\d\.json$/

/** Steps and distance are kept per minute in UTC, so they need the home's time zone to find their day. */
export async function readFitbit(entries: Entry[], today: string, timeZone: string): Promise<Found> {
  const days = new Days()
  const format = new Intl.DateTimeFormat('en-CA', { timeZone, year: 'numeric', month: '2-digit', day: '2-digit' })
  const known = new Map<string, string>()
  const localDate = (stamp: string) => {
    const m = /^(\d\d)\/(\d\d)\/(\d\d) (\d\d):(\d\d)/.exec(stamp)
    if (!m) return null
    // Quarters of an hour are enough for every time zone, and far fewer than minutes.
    const quarter = Math.floor(+m[5] / 15) * 15
    const key = `${stamp.slice(0, 11)}${quarter}`
    let date = known.get(key)
    if (!date) known.set(key, (date = format.format(Date.UTC(2000 + +m[3], +m[1] - 1, +m[2], +m[4], quarter))))
    return date
  }
  for (const entry of entries) {
    const kind = fitbit.exec(entry.name)?.[1]
    if (!kind) continue
    for (const d of await list(entry)) {
      if (kind === 'sleep') {
        const date = String(d.dateOfSleep ?? '')
        if (/^\d{4}-\d\d-\d\d$/.test(date)) days.add(date, 'sleep_min', Number(d.minutesAsleep) || 0)
        continue
      }
      const date = localDate(String(d.dateTime ?? ''))
      const value = Number(d.value) || 0
      // Distance is in centimetres.
      if (date && value > 0) days.add(date, kind === 'steps' ? 'steps' : 'distance_km', kind === 'steps' ? value : value / 100_000)
    }
  }
  return { source: 'Fitbit', sources: [], ...days.finish(today) }
}

async function list(entry: Entry): Promise<Record<string, unknown>[]> {
  try {
    const data: unknown = JSON.parse(await text(entry))
    return Array.isArray(data) ? data : []
  } catch {
    throw new ImportError(`${entry.name} is damaged and cannot be read. Export it again.`)
  }
}
