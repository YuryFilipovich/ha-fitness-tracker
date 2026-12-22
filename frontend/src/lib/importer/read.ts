import { AppleHealth } from './apple'
import type { Found } from './days'
import { fitbit, garmin, readFitbit, readGarmin, readSamsung, readTable, samsung } from './tables'
import { beginning, ImportError, open, type Entry } from './zip'

export type Options = {
  today: string
  /** The time zone of the home. */
  timeZone: string
  /** From 0 to 1, for files that take a while. */
  progress?: (share: number) => void
}

/** A reading that can be finished again with other sources switched off. */
export type Reading = (off: string[]) => Found

async function appleHealth(entries: Entry[]): Promise<Entry | null> {
  // The name of the file depends on the language of the phone, so its content decides.
  const candidates = entries.filter((e) => /\.xml$/i.test(e.name)).sort((a, b) => b.size - a.size)
  for (const entry of candidates.slice(0, 5)) {
    if (/<!DOCTYPE HealthData|<HealthData/.test(await beginning(entry))) return entry
  }
  return null
}

async function readApple(entry: Entry, { today, progress }: Options): Promise<Reading> {
  const health = new AppleHealth()
  const reader = entry.stream().getReader()
  const decoder = new TextDecoder()
  let read = 0
  let told = 0
  for (;;) {
    const { done, value } = await reader.read()
    if (done) break
    health.push(decoder.decode(value, { stream: true }))
    read += value.length
    if (progress && entry.size && read / entry.size > told + 0.01) progress((told = read / entry.size))
  }
  if (!health.records) throw new ImportError('This Apple Health export holds no steps, distance or sleep.')
  return (off) => health.finish(today, off)
}

/** Finds out what the chosen files are and reads them. */
export async function read(files: File[], options: Options): Promise<Reading> {
  const entries = await open(files)
  const has = (pattern: RegExp) => entries.some((e) => pattern.test(e.name))
  const once = async (found: Promise<Found>): Promise<Reading> => {
    const result = await found
    return () => result
  }
  const { today, timeZone } = options

  const apple = await appleHealth(entries)
  if (apple) return readApple(apple, options)
  if (has(samsung.days) || has(samsung.trend) || has(samsung.sleep)) return once(readSamsung(entries, today))
  if (has(garmin.days) || has(garmin.sleep)) return once(readGarmin(entries, today))
  if (has(fitbit)) return once(readFitbit(entries, today, timeZone))
  // Google Fit has one file with all days, beside one file per day that is not needed.
  const fit = entries.filter((e) => /(^|\/)Daily activity metrics\.csv$/i.test(e.name))
  if (fit.length) return once(readTable(fit, 'Google Fit', today))
  // The records downloaded from this app.
  const own = entries.filter((e) => /(^|\/)days\.csv$/.test(e.name))
  if (own.length) return once(readTable(own, 'Fitness Tracker', today))
  const tables = entries.filter((e) => /\.(csv|txt|tsv)$/i.test(e.name))
  if (tables.length === 1) return once(readTable(tables, 'CSV file', today))
  if (has(/health_connect_export\.db$/i)) {
    throw new ImportError('A backup of Health Connect cannot be read here. Use the export of the app that counted your steps, or a CSV file.')
  }
  throw new ImportError(
    tables.length
      ? 'There are several CSV files here, and none is known. Choose one at a time.'
      : 'Nothing here can be read. Open the instructions for your phone or app below, or use a CSV file.',
  )
}
