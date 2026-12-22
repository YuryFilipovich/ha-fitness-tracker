import { describe, expect, test } from 'vitest'
import { read } from './read'
import { parseCSV } from './tables'

const today = '2027-03-10'
const options = { today, timeZone: 'Europe/Warsaw' }
const file = (name: string, content: string | Uint8Array<ArrayBuffer>) => new File([content], name)
const load = async (files: File[], off: string[] = []) => (await read(files, options))(off)

type Field = [size: 2 | 4 | 8, value: number]

/** Numbers as they stand in a zip file, lowest byte first. */
function numbers(fields: Field[]): Uint8Array<ArrayBuffer> {
  const view = new DataView(new ArrayBuffer(fields.reduce((a, [size]) => a + size, 0)))
  let at = 0
  for (const [size, value] of fields) {
    if (size === 2) view.setUint16(at, value, true)
    else if (size === 4) view.setUint32(at, value, true)
    else view.setBigUint64(at, BigInt(value), true)
    at += size
  }
  return new Uint8Array(view.buffer)
}

/** A small zip file; `large` writes it the way files above 4 GB are written. Checksums stay 0, the app does not look at them. */
async function zip(files: Record<string, string>, { large = false } = {}): Promise<Uint8Array<ArrayBuffer>> {
  const parts: Uint8Array<ArrayBuffer>[] = []
  const list: Uint8Array<ArrayBuffer>[] = []
  const length = (all: Uint8Array[]) => all.reduce((a, b) => a + b.length, 0)
  const max = 0xffffffff
  for (const [name, content] of Object.entries(files)) {
    const title = new TextEncoder().encode(name)
    const plain = new Blob([content])
    const packed = new Uint8Array(await new Response(plain.stream().pipeThrough(new CompressionStream('deflate-raw'))).arrayBuffer())
    const at = length(parts)
    const extra = large ? numbers([[2, 1], [2, 24], [8, plain.size], [8, packed.length], [8, at]]) : numbers([])
    // The file's own header has extras that the list does not have.
    parts.push(numbers([[4, 0x04034b50], [2, 20], [2, 0], [2, 8], [4, 0], [4, 0], [4, 0], [4, 0], [2, title.length], [2, 6]]), title, numbers([[2, 9], [2, 2], [2, 0]]), packed)
    list.push(
      numbers([[4, 0x02014b50], [2, 20], [2, 20], [2, 0], [2, 8], [4, 0], [4, 0], [4, large ? max : packed.length], [4, large ? max : plain.size],
        [2, title.length], [2, extra.length], [2, 0], [2, 0], [2, 0], [4, 0], [4, large ? max : at]]),
      title,
      extra,
    )
  }
  const count = Object.keys(files).length
  const start = length(parts)
  const size = length(list)
  const end: Field[] = large
    ? [[4, 0x06064b50], [8, 44], [2, 45], [2, 45], [4, 0], [4, 0], [8, count], [8, count], [8, size], [8, start], [4, 0x07064b50], [4, 0], [8, start + size], [4, 1]]
    : []
  end.push([4, 0x06054b50], [2, 0], [2, 0], [2, large ? 0xffff : count], [2, large ? 0xffff : count], [4, large ? max : size], [4, large ? max : start], [2, 0])
  return new Uint8Array(await new Blob([...parts, ...list, numbers(end)]).arrayBuffer())
}

const watch = `sourceName="Ann’s Apple\u00a0Watch" sourceVersion="12.1" device="&lt;&lt;HKDevice: 0x1&gt;, name:Apple Watch, manufacturer:Apple Inc., model:Watch, hardware:Watch6,1&gt;"`
const phone = `sourceName="Ann&apos;s iPhone" sourceVersion="19.1" device="&lt;&lt;HKDevice: 0x2&gt;, name:iPhone, manufacturer:Apple Inc., model:iPhone, hardware:iPhone14,2&gt;"`
const steps = (by: string, from: string, to: string, value: number) =>
  ` <Record type="HKQuantityTypeIdentifierStepCount" ${by} unit="count" creationDate="${to} +0100" startDate="${from} +0100" endDate="${to} +0100" value="${value}"/>\n`
const sleep = (by: string, from: string, to: string, value: string) =>
  ` <Record type="HKCategoryTypeIdentifierSleepAnalysis" ${by} startDate="${from} +0100" endDate="${to} +0100" value="HKCategoryValueSleepAnalysis${value}">\n  <MetadataEntry key="HKTimeZone" value="Europe/Warsaw"/>\n </Record>\n`
const health = (records: string) =>
  `<?xml version="1.0" encoding="UTF-8"?>\n<!DOCTYPE HealthData [\n<!ELEMENT HealthData (ExportDate,Me,(Record|Workout)*)>\n]>\n<HealthData locale="pl_PL">\n <Record type="HKQuantityTypeIdentifierHeartRate" sourceName="x" unit="count/min" startDate="2027-03-01 08:00:00 +0100" endDate="2027-03-01 08:00:00 +0100" value="61"/>\n${records}</HealthData>\n`

describe('Apple Health', () => {
  const walk =
    steps(watch, '2027-03-01 08:00:00', '2027-03-01 08:10:00', 1000) +
    // The same walk on the iPhone, and a later one without the watch.
    steps(phone, '2027-03-01 08:01:00', '2027-03-01 08:09:00', 950) +
    steps(phone, '2027-03-01 18:00:00', '2027-03-01 18:10:00', 700) +
    steps(phone, '2027-03-01 23:55:00', '2027-03-02 00:05:00', 200) +
    steps(phone, today + ' 08:00:00', today + ' 08:10:00', 999)

  test('counts a walk once that the watch and the iPhone both recorded', async () => {
    const found = await load([file('export.xml', health(walk))])
    expect(found.source).toBe('Apple Health')
    expect(found.days.map((d) => [d.date, d.steps])).toEqual([['2027-03-01', 1800], ['2027-03-02', 100]])
    expect(found.sources.map((s) => [s.name, s.kind, s.steps])).toEqual([["Ann's iPhone", 'phone', 2849], ['Ann’s Apple Watch', 'watch', 1000]])
    const off = found.sources.find((s) => s.kind === 'watch')!.id
    expect((await load([file('export.xml', health(walk))], [off])).days[0].steps).toBe(1750)
  })

  test('is found in a zip file by its content, whatever its name', async () => {
    const files = { 'apple_health_export/export_cda.xml': '<ClinicalDocument/>', 'apple_health_export/eksport danych.xml': health(walk) }
    expect((await load([file('eksport.zip', await zip(files))])).days).toHaveLength(2)
    expect((await load([file('eksport.zip', await zip(files, { large: true }))])).days).toHaveLength(2)
  })

  test('gives the same days however the file is cut into pieces', async () => {
    const { AppleHealth } = await import('./apple')
    const xml = health(walk + sleep(watch, '2027-03-01 23:00:00', '2027-03-02 06:30:00', 'AsleepCore'))
    const whole = new AppleHealth()
    whole.push(xml)
    for (const size of [1, 7, 100, 333]) {
      const pieces = new AppleHealth()
      for (let i = 0; i < xml.length; i += size) pieces.push(xml.slice(i, i + size))
      expect(pieces.finish(today)).toEqual(whole.finish(today))
    }
  })

  test('counts sleep for the morning, without time awake or in bed, from one device', async () => {
    const night =
      sleep(watch, '2027-03-01 23:00:00', '2027-03-02 03:00:00', 'AsleepCore') +
      sleep(watch, '2027-03-02 03:00:00', '2027-03-02 03:20:00', 'Awake') +
      sleep(watch, '2027-03-02 03:20:00', '2027-03-02 06:20:00', 'AsleepREM') +
      sleep(phone, '2027-03-01 22:00:00', '2027-03-02 07:00:00', 'InBed') +
      sleep(phone, '2027-03-01 22:30:00', '2027-03-02 06:50:00', 'AsleepUnspecified') +
      sleep(phone, '2027-03-03 22:30:00', '2027-03-03 23:30:00', 'Asleep')
    const found = await load([file('export.xml', health(night))])
    expect(found.days.map((d) => [d.date, d.sleep_min])).toEqual([['2027-03-02', 420], ['2027-03-04', 60]])
  })

  test('reads distances in kilometres and miles', async () => {
    const far = (unit: string, day: string) =>
      steps(phone, `${day} 08:00:00`, `${day} 09:00:00`, 5).replace('StepCount', 'DistanceWalkingRunning').replace('"count"', `"${unit}"`)
    const found = await load([file('export.xml', health(far('km', '2027-03-01') + far('mi', '2027-03-02')))])
    expect(found.days.map((d) => d.distance_km)).toEqual([5, 8.047])
  })

  test('says so if there is nothing to read', async () => {
    await expect(load([file('export.xml', health(''))])).rejects.toThrow('holds no steps')
  })
})

test('Samsung Health takes the total of all devices and joins a split night', async () => {
  const at = (date: string) => Date.parse(`${date}T00:00:00Z`)
  const found = await load([
    file(
      'samsung.zip',
      await zip({
        'samsunghealth_ann/com.samsung.shealth.tracker.pedometer_day_summary.20270305.csv':
          'com.samsung.shealth.tracker.pedometer_day_summary,6312002,5\n' +
          'step_count,binning_data,source_package_name,distance,deviceuuid,day_time,\n' +
          `6000,a.json,x,4100.5,phone,${at('2027-03-01')},\n7100,b.json,x,5000,watch,${at('2027-03-01')},\n8000,c.json,x,5600,all,${at('2027-03-01')},\n3000,,x,2000,all,2027-03-02 00:00:00.000,\n`,
        'samsunghealth_ann/com.samsung.shealth.sleep.20270305.csv':
          'com.samsung.shealth.sleep,6312002,5\n' +
          'sleep_duration,com.samsung.health.sleep.start_time,com.samsung.health.sleep.end_time,com.samsung.health.sleep.time_offset,\n' +
          '180,2027-03-01 21:30:00.000,2027-03-02 00:30:00.000,UTC+0100,\n200,2027-03-02 01:30:00.000,2027-03-02 05:00:00.000,UTC+0100,\n' +
          '150,2027-03-01 22:00:00.000,2027-03-02 00:30:00.000,UTC+0100,\n',
        'samsunghealth_ann/com.samsung.shealth.sleep_stage.20270305.csv': 'other',
      }),
    ),
  ])
  expect(found.source).toBe('Samsung Health')
  expect(found.days).toEqual([
    { date: '2027-03-01', steps: 8000, distance_km: 5.6, sleep_min: null },
    { date: '2027-03-02', steps: 3000, distance_km: 2, sleep_min: 380 },
  ])
})

test('Garmin', async () => {
  const found = await load([
    file(
      'garmin.zip',
      await zip({
        'DI_CONNECT/DI-Connect-Aggregator/UDSFile_2027-01-01_2027-04-01_1.json': JSON.stringify([
          { calendarDate: '2027-03-01', totalSteps: 9000, totalDistanceMeters: 7012 },
          { calendarDate: '2027-03-02' },
        ]),
        'DI_CONNECT/DI-Connect-Wellness/2027-01-01_2027-04-01_1_sleepData.json': JSON.stringify([
          { calendarDate: '2027-03-01', deepSleepSeconds: 3600, lightSleepSeconds: 14400, remSleepSeconds: 5400, awakeSleepSeconds: 900 },
        ]),
      }),
    ),
  ])
  expect(found.source).toBe('Garmin')
  expect(found.days).toEqual([{ date: '2027-03-01', steps: 9000, distance_km: 7.012, sleep_min: 390 }])
})

test('Fitbit minutes in UTC land on the local day', async () => {
  const found = await load([
    file(
      'takeout.zip',
      await zip({
        'Takeout/Fitbit/Global Export Data/steps-2027-02-20.json': JSON.stringify([
          { dateTime: '03/01/27 22:59:00', value: '40' },
          { dateTime: '03/01/27 23:00:00', value: '60' },
          { dateTime: '03/02/27 08:00:00', value: '100' },
        ]),
        'Takeout/Fitbit/Global Export Data/distance-2027-02-20.json': JSON.stringify([{ dateTime: '03/02/27 08:00:00', value: '7500' }]),
        'Takeout/Fitbit/Global Export Data/sleep-2027-02-20.json': JSON.stringify([
          { dateOfSleep: '2027-03-02', minutesAsleep: 400 },
          { dateOfSleep: '2027-03-02', minutesAsleep: 25 },
        ]),
      }),
    ),
  ])
  expect(found.days).toEqual([
    { date: '2027-03-01', steps: 40, distance_km: null, sleep_min: null },
    { date: '2027-03-02', steps: 160, distance_km: 0.075, sleep_min: 425 },
  ])
})

test('Google Fit', async () => {
  const found = await load([
    file(
      'takeout.zip',
      await zip({
        'Takeout/Fit/Daily activity metrics/2027-03-01.csv': 'Start time,End time,Step count\n',
        'Takeout/Fit/Daily activity metrics/Daily activity metrics.csv':
          'Date,Move Minutes count,Calories (kcal),Distance (m),Heart Points,Step count\n2027-03-01,72,1800.5,4210.8837890625,31,5234\n2027-03-02,,1700.1,,,\n',
      }),
    ),
  ])
  expect(found).toMatchObject({ source: 'Google Fit', days: [{ date: '2027-03-01', steps: 5234, distance_km: 4.211 }] })
})

describe('CSV', () => {
  const csv = (content: string) => load([file('mine.csv', content)])

  test('understands Excel in other languages, and the download of this app', async () => {
    const day = { date: '2027-03-01', steps: 7000, distance_km: 5.2, sleep_min: 450 }
    expect((await csv('date;steps;distance_km;sleep_hours\r\n01.03.2027;7.000;5,2;7,5\r\n')).days).toEqual([day])
    expect((await csv('\ufeffDate,Steps,"Distance (km)",Sleep minutes\n2027-03-01,"7,000",5.2,450\n')).days).toEqual([day])
    const own = await load([file('Fitness.zip', await zip({ 'days.csv': 'date,steps,distance_km,sleep_minutes,corrected_by_hand\n2027-03-01,7000,5.2,450,no\n', 'runs.csv': 'date\n' }))])
    expect(own).toMatchObject({ source: 'Fitness Tracker', days: [day] })
  })

  test('works out slashed dates or asks', async () => {
    expect((await csv('date,steps\n02/13/2027,1\n03/01/2027,2\n')).days.map((d) => d.date)).toEqual(['2027-02-13', '2027-03-01'])
    expect((await csv('date,steps\n13/02/2027,1\n01/03/2027,2\n')).days.map((d) => d.date)).toEqual(['2027-02-13', '2027-03-01'])
    await expect(csv('date,steps\n01/03/2027,2\n')).rejects.toThrow('not clear')
  })

  test('names what is wrong', async () => {
    await expect(csv('when,what\n1,2\n')).rejects.toThrow('first line')
    await expect(csv('date,steps\n2027-02-30,2\n')).rejects.toThrow('Line 2')
    await expect(csv('date,steps\n2027-03-01,2\n2027-03-01,3\n')).rejects.toThrow('more than once')
    await expect(csv('date,steps\n2027-03-01,many\n')).rejects.toThrow('"many" is not a number')
    await expect(load([file('photo.jpg', 'x')])).rejects.toThrow('Nothing here')
    await expect(load([file('a.zip', new Uint8Array([0x50, 0x4b, 3, 4, 0, 0]))])).rejects.toThrow('incomplete')
  })

  test('leaves out today, zeros and impossible values', async () => {
    const found = await csv(`date,steps,distance_km\n2027-03-01,500000,3\n2027-03-02,0,0\n${today},5,5\n`)
    expect(found.days).toEqual([{ date: '2027-03-01', steps: null, distance_km: 3, sleep_min: null }])
    expect(found.impossible).toBe(1)
  })

  test('quotes', () => {
    expect(parseCSV('a,"b ""c"", d"\n"x\ny",z')).toEqual([['a', 'b "c", d'], ['x\ny', 'z']])
  })
})
