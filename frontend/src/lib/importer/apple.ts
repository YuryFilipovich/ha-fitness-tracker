import { dateOf, dayNumber, Days, type Found, type Source } from './days'

// A walk is usually in the export twice, once from the iPhone and once from the watch.
// Health shows a total without the overlap, so adding up all records gives too much.
// Here a day is cut into slots of five minutes, and each slot counts for one source
// only: the watch if it has something there, else the iPhone, else other apps. That is
// close to what Health does, but not the same to the step.
const slotMinutes = 5
const slots = (24 * 60) / slotMinutes
const minutesInDay = 24 * 60
/** A night runs from 18:00 to 18:00 and belongs to the morning, as everywhere in the app. */
const nightShift = 6 * 60

type Recorder = {
  name: string
  kind: Source['kind']
  steps: Map<number, Float32Array>
  km: Map<number, Float32Array>
  /** One mark per minute asleep. */
  sleep: Map<number, Uint8Array>
}

const record = /<Record type="HK(?:QuantityTypeIdentifier(StepCount|DistanceWalkingRunning)|CategoryTypeIdentifierSleepAnalysis)"((?:\s+\w+="[^"]*")*)\s*\/?>/g
const attribute = /(\w+)="([^"]*)"/g
const kilometres: Record<string, number> = { km: 1, m: 0.001, mi: 1.609344, yd: 0.0009144, ft: 0.0003048 }

const entities: Record<string, string> = { '&amp;': '&', '&lt;': '<', '&gt;': '>', '&quot;': '"', '&apos;': "'" }
const plain = (s: string) => s.replace(/&(amp|lt|gt|quot|apos);/g, (e) => entities[e]).replace(/\s+/g, ' ').trim()

function kindOf(name: string, device: string): Source['kind'] {
  const all = `${name} ${device}`
  if (/model:Watch|Apple\sWatch/i.test(all)) return 'watch'
  return /iPhone|iPad|iPod/i.test(name) || (/model:iPhone/.test(device) && /name:iPhone/.test(device)) ? 'phone' : 'app'
}

/** Minutes since 1970 on the clock of the phone: "2027-03-01 08:10:34 +0100" is 08:10 on 1 March. */
export class Clock {
  private date = ''
  private midnight = 0
  read(text: string): number {
    const date = text.slice(0, 10)
    if (date !== this.date) {
      this.midnight = dayNumber(+date.slice(0, 4), +date.slice(5, 7), +date.slice(8, 10)) * minutesInDay
      this.date = date
    }
    return this.midnight + +text.slice(11, 13) * 60 + +text.slice(14, 16) + +text.slice(17, 19) / 60
  }
}

/** Reads the export.xml of Apple Health from pieces of text. */
export class AppleHealth {
  private rest = ''
  private recorders = new Map<string, Recorder>()
  private starts = new Clock()
  private ends = new Clock()
  records = 0

  push(piece: string) {
    const text = this.rest + piece
    record.lastIndex = 0
    let end = 0
    for (let m; (m = record.exec(text)); end = record.lastIndex) this.add(m[1], m[2])
    // A record that is cut off is read again together with the next piece.
    const cut = text.lastIndexOf('<')
    this.rest = cut >= end ? text.slice(cut) : ''
  }

  private add(type: string | undefined, attributes: string) {
    let source = ''
    let device = ''
    let unit = ''
    let start = ''
    let finish = ''
    let value = ''
    for (const [, name, v] of attributes.matchAll(attribute)) {
      if (name === 'sourceName') source = v
      else if (name === 'device') device = v
      else if (name === 'unit') unit = v
      else if (name === 'startDate') start = v
      else if (name === 'endDate') finish = v
      else if (name === 'value') value = v
    }
    // In bed and awake are not sleep.
    if (!type && !value.includes('SleepAnalysisAsleep')) return
    const from = this.starts.read(start)
    // When the clocks go back, a record can seem to end before it starts.
    const to = Math.max(from, this.ends.read(finish))
    if (!Number.isFinite(from) || !Number.isFinite(to) || to - from > 2 * minutesInDay) return
    this.records++
    const by = this.recorder(source, device)
    if (!type) return this.sleep(by, from, to)
    const amount = type === 'StepCount' ? Number(value) : Number(value) * (kilometres[unit] ?? NaN)
    if (amount > 0) this.spread(type === 'StepCount' ? by.steps : by.km, from, to, amount)
  }

  private recorder(source: string, device: string): Recorder {
    const id = `${source}\n${kindOf(source, device)}`
    let by = this.recorders.get(id)
    if (!by) {
      const kind = kindOf(source, device)
      this.recorders.set(id, (by = { name: plain(source) || 'Unknown', kind, steps: new Map(), km: new Map(), sleep: new Map() }))
    }
    return by
  }

  /** Divides an amount evenly over the time in which it was counted. */
  private spread(into: Map<number, Float32Array>, from: number, to: number, amount: number) {
    let slot = Math.floor(from / slotMinutes)
    const last = Math.max(slot, Math.ceil(to / slotMinutes) - 1)
    for (; slot <= last; slot++) {
      const day = Math.floor(slot / slots)
      let line = into.get(day)
      if (!line) into.set(day, (line = new Float32Array(slots)))
      const inside = Math.min(to, (slot + 1) * slotMinutes) - Math.max(from, slot * slotMinutes)
      line[slot - day * slots] += to > from ? (amount * inside) / (to - from) : amount
    }
  }

  private sleep(by: Recorder, from: number, to: number) {
    const night = Math.floor((to + nightShift) / minutesInDay)
    const start = night * minutesInDay - nightShift
    let line = by.sleep.get(night)
    if (!line) by.sleep.set(night, (line = new Uint8Array(minutesInDay)))
    line.fill(1, Math.max(0, Math.floor(from - start)), Math.floor(to - start))
  }

  /** The days, without the sources that were switched off. */
  finish(today: string, off: string[] = []): Found {
    const all = [...this.recorders].map(([id, by]) => ({
      id,
      by,
      steps: sum([...by.steps.values()].map(sum)),
    }))
    const used = all.filter((r) => !off.includes(r.id)).sort((a, b) => b.steps - a.steps)
    const ranked = (order: Source['kind'][]) =>
      [...used].sort((a, b) => order.indexOf(a.by.kind) - order.indexOf(b.by.kind)).map((r) => r.by)
    const days = new Days()
    const moving = ranked(['watch', 'phone', 'app'])
    for (const [metric, of] of [['steps', (r: Recorder) => r.steps], ['distance_km', (r: Recorder) => r.km]] as const) {
      for (const day of new Set(moving.flatMap((r) => [...of(r).keys()]))) {
        const lines = moving.map((r) => of(r).get(day)).filter((l) => l !== undefined)
        let total = 0
        for (let i = 0; i < slots; i++) total += lines.find((l) => l[i] > 0)?.[i] ?? 0
        days.add(dateOf(day), metric, total)
      }
    }
    // Two devices disagree about when someone was awake, so a night comes from one of them.
    const sleeping = ranked(['watch', 'app', 'phone'])
    for (const night of new Set(sleeping.flatMap((r) => [...r.sleep.keys()]))) {
      const line = sleeping.map((r) => r.sleep.get(night)).find((l) => l !== undefined)!
      days.add(dateOf(night), 'sleep_min', sum(line))
    }
    return {
      source: 'Apple Health',
      ...days.finish(today),
      sources: all
        .map(({ id, by, steps }) => {
          const seen = [...by.steps.keys(), ...by.km.keys(), ...by.sleep.keys()].sort((a, b) => a - b)
          return {
            id,
            name: by.name,
            kind: by.kind,
            steps: Math.round(steps),
            nights: by.sleep.size,
            from: dateOf(seen[0]),
            to: dateOf(seen.at(-1)!),
          }
        })
        .sort((a, b) => b.steps - a.steps || b.nights - a.nights),
    }
  }
}

function sum(values: ArrayLike<number>): number {
  let total = 0
  for (let i = 0; i < values.length; i++) total += values[i]
  return total
}
