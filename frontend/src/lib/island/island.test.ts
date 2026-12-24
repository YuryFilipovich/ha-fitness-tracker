import { expect, test } from 'vitest'
import { corners, known, plan, plantOf, titleOf, type Island, type IslandDay, type Kind, type Trait, type Land, type Find, type FindId, random, bigness, finds, flat, levelOn, looks, plots, rarityOf, shown, starsOn, type Hunt, type Look } from './island'
import { daylight, isSouth, scene } from './scene'
import { season } from './nature'
import { buildingText, countsText, huntsNow, huntText, nextStar, starsText } from './words'
import { building as drawBuilding } from './buildings'
import { extentOf } from './extent'
import { extents, flagExtent, type Extent } from './extents'
import { wonder } from './wonders'

const kinds: Kind[] = ['walk', 'walk', 'run', 'strength', 'rest', '']
/** A year of invented days. The first ones are the same, however many are asked for. */
function days(count: number, seed = 1): IslandDay[] {
  const rnd = random(seed)
  return Array.from({ length: count }, () => {
    const kind = kinds[Math.floor(rnd() * kinds.length)]
    const [a, b, c] = [rnd(), rnd(), rnd()]
    return {
      kind,
      steps: kind === '' ? 0 : Math.round(a * 22_000),
      run: kind === 'run' ? Math.round(3000 + b * 12_000) : 0,
      strength: kind === 'strength' ? Math.round(20 + c * 400) : 0,
      active: kind !== '' && kind !== 'rest',
    }
  })
}
const building = (exercise: number, since: string) => ({
  exercise, since, name: 'Squats', unit: 'reps' as const, count_name: '', look: 'temple' as const, chosen: false, amount: 10,
  levels: [{ at: 1, date: since }, { at: 250, date: null }],
})
const island = (count: number, more: Partial<Island> = {}): Island => ({
  on: true, may_change: true, today: '2027-06-01', year: 2027, years: [2027], state: 'growing', seed: 77, days: days(count),
  buildings: [], towers: [], finds: [], voyages: [], hunts: [], counts: [], titles: [], possible: [], ...more,
})
const found = (id: FindId, ...dates: string[]): Find => ({ id, dates, count: dates.length, next: 0 })
const place = (p: ReturnType<typeof plan>, before: number) => p.things.filter((t) => t.day < before).map((t) => [t.type, t.day, t.x, t.y, ...(t.type === 'plant' ? [t.dx, t.dy] : [])])

test('what is there keeps its place while days, buildings and finds are added', () => {
  const early = plan(island(40, { buildings: [building(7, '2027-01-03')] }))
  const later = plan(island(200, {
    buildings: [building(7, '2027-01-03'), building(1, '2027-02-20'), building(3, '2027-04-01')],
    finds: [found('deer', '2027-03-10'), found('volcano', '2027-04-10')],
    towers: [{ from: '2027-02-01', to: '2027-02-20', days: 20, standing: false }],
  }))
  expect(place(early, 40).length).toBeGreaterThan(20)
  expect(place(later, 40)).toEqual(place(early, 40))
  expect(later.riders.filter((r) => r.type === 'plant' && r.day < 40)).toEqual(early.riders.filter((r) => r.type === 'plant'))
})

test('a find on land or in the sea changes nothing else, whenever it is earned', () => {
  const [building1, voyages] = [building(7, '2027-01-03'), Array.from({ length: 12 }, (_, i) => ({ date: '2027-02-10', name: String(i) }))]
  for (const seed of [77, 5, 1234]) {
    const without = plan(island(300, { seed, buildings: [building1], voyages }))
    for (const date of ['2027-01-01', '2027-03-10', '2027-10-20']) {
      const finds = (['deer', 'stones', 'statue', 'whale', 'dolphins', 'volcano'] as const).map((id) => found(id, date))
      const now = plan(island(300, { seed, buildings: [building1], voyages, finds }))
      expect(now.things.filter((t) => t.type !== 'find')).toEqual(without.things)
      expect(now.riders.filter((t) => t.type !== 'find')).toEqual(without.riders)
    }
  }
})

test('finds stand on the land also on the first day', () => {
  for (let seed = 0; seed < 300; seed++) {
    const p = plan(island(1, { seed, finds: (['deer', 'stones', 'statue'] as const).map((id) => found(id, '2027-01-01')) }))
    const { edge, beach } = p.coast(0)
    for (const t of p.things.filter((t) => t.type === 'find')) {
      const i = Math.floor(((Math.atan2(t.y, t.x) / (Math.PI * 2) + 1) % 1) * corners)
      expect(Math.hypot(t.x, t.y) * p.size(0)).toBeLessThan(edge[i] - beach[i])
    }
  }
})

test('a page from before an update leaves out what it does not know', () => {
  const newer = island(3, {
    finds: [{ id: 'phoenix', dates: ['2027-01-02'] }, { id: 'deer', dates: ['2027-01-02'] }] as unknown as Island['finds'],
    possible: ['phoenix', 'deer'] as unknown as Island['possible'],
    buildings: [{ ...building(1, '2027-01-01'), look: 'pagoda' }, building(2, '2027-01-01')] as unknown as Island['buildings'],
    titles: [{ month: '2027-01', trait: 'golden', land: 'walk' }] as unknown as Island['titles'],
  })
  const shown = known(newer)
  expect([shown.finds.length, shown.possible.length, shown.buildings.length, shown.titles.length]).toEqual([1, 1, 1, 0])
})

test('what a building still needs is told in words that fit its measure', () => {
  const plank = (amount: number) => buildingText({ ...building(3, '2027-01-01'), unit: 'seconds', amount, levels: [{ at: 1, date: '2027-01-01' }, { at: 14_400, date: null }] }, '2027-01-02')
  expect(plank(14_400 - 186)).toBe('Size 1 of 2. 3 min 6 s more for the next.')
  expect(plank(14_400 - 7622)).toBe('Size 1 of 2. 2 h 8 min more for the next.')
})

test('the land only grows, also on quiet days', () => {
  const p = plan(island(120))
  let before = p.coast(-1).edge
  for (let day = 0; day < 120; day += 0.5) {
    const now = p.coast(day).edge
    for (let i = 0; i < corners; i++) expect(now[i]).toBeGreaterThanOrEqual(before[i] - 1e-9)
    before = now
  }
})

test('everything stands on the land of its own day', () => {
  for (const seed of [1, 2, 3, 4]) {
    const p = plan(island(365, { seed: seed * 999, days: days(365, seed) }))
    for (const t of p.things) {
      for (const day of [t.day, 364]) {
        const [dx, dy] = t.type === 'plant' ? [t.dx * 1.45, t.dy * 1.45] : [0, 0]
        const [x, y] = [t.x * p.size(day) + dx, t.y * p.size(day) + dy]
        const i = Math.floor(((Math.atan2(y, x) / (Math.PI * 2) + 1) % 1) * corners)
        expect(Math.hypot(x, y)).toBeLessThan(p.coast(day).edge[i])
      }
    }
  }
})

test('every day with a record plants exactly one thing', () => {
  const p = plan(island(365))
  const planted = [...p.things, ...p.riders].filter((t) => t.type === 'plant').map((t) => t.day).sort((a, b) => a - b)
  expect(planted).toEqual(p.island.days.flatMap((d, i) => (d.kind ? [i] : [])))
})

test('two people with the same days get different islands', () => {
  const [a, b] = [plan(island(60)), plan(island(60, { seed: 78 }))]
  expect([...a.coast(59).edge]).not.toEqual([...b.coast(59).edge])
  // The same days on another person's island are not a copy, but the size is the same.
  expect(a.size(59)).toBe(b.size(59))
})

test('a lighthouse does not hide what its first day left on the beach', () => {
  const run: IslandDay = { steps: 4000, run: 4000, strength: 0, kind: 'run', active: true }
  for (let seed = 0; seed < 20; seed++) {
    const p = plan(island(1, { seed, days: [run], towers: [{ from: '2027-01-01', to: '2027-01-01', days: 1, standing: true }] }))
    const [tower, plant] = [p.riders.find((r) => r.type === 'tower')!, p.riders.find((r) => r.type === 'plant')!]
    expect(Math.abs(tower.angle - plant.angle) * p.size(0)).toBeGreaterThan(18)
    expect(Math.sin(tower.angle)).toBeLessThan(Math.sin(plant.angle) + 0.05) // behind it, not in front
  }
})

test('the first tree does not grow out of sight behind the mountains', () => {
  const strong: IslandDay = { steps: 0, run: 0, strength: 200, kind: 'strength', active: true }
  for (let seed = 0; seed < 200; seed++) {
    const tree = plan(island(1, { seed, days: [strong] })).things.find((t) => t.type === 'plant')!
    expect(tree.y > -0.3 || Math.abs(tree.x) >= 0.24).toBe(true)
  }
})

test('an island without any day yet can be drawn', () => {
  const p = plan(island(0, { state: 'waiting' }))
  expect([...p.coast(-1).edge].every((r) => r > 50)).toBe(true)
})

test('more exercises than plots all get a place', () => {
  const p = plan(island(30, { buildings: Array.from({ length: 16 }, (_, i) => building(i + 1, '2027-01-02')) }))
  expect(p.things.filter((t) => t.type === 'building')).toHaveLength(16)
})

test('plants follow the steps, runs and exercises of a day', () => {
  const day = (d: Partial<IslandDay>): IslandDay => ({ steps: 0, run: 0, strength: 0, kind: '', active: false, ...d })
  expect(plantOf(day({}))).toBeNull()
  expect(plantOf(day({ kind: 'walk', steps: 2999 }))).toMatchObject({ sort: 'flowers', size: 0 })
  expect(plantOf(day({ kind: 'walk', steps: 3000 }))).toMatchObject({ sort: 'leafy', size: 1 })
  expect(plantOf(day({ kind: 'walk', steps: 20_000 }))).toMatchObject({ sort: 'leafy', size: 4 })
  expect(plantOf(day({ kind: 'run', run: 10_000 }))).toMatchObject({ sort: 'palm', size: 3 })
  expect(plantOf(day({ kind: 'strength', strength: 100 }))).toMatchObject({ sort: 'pine', size: 2 })
  expect(plantOf(day({ kind: 'rest' }))).toMatchObject({ sort: 'flowers' })
})

test('titles have a name for every trait, land and month', () => {
  for (const trait of ['unbroken', 'record', 'rising', 'weekend', 'steady', 'stormy', 'quiet', 'calm', 'bright'] as Trait[])
    for (const land of ['walk', 'run', 'strength', 'mixed'] as Land[])
      for (const month of ['2027-01', '2027-12']) expect(titleOf({ month, trait, land }, 77).name).toMatch(/^The \w+ \w/)
})

test('two people with the same month rarely share its name', () => {
  const names = Array.from({ length: 6 }, (_, seed) => titleOf({ month: '2027-03', trait: 'bright', land: 'walk' }, seed).name)
  expect(new Set(names).size).toBe(6)
})

test('seasons and daylight follow the hemisphere', () => {
  expect(season(15, false).snow).toBeGreaterThan(0.9)
  expect(season(15, true).snow).toBe(0)
  expect(season(197, true).snow).toBeGreaterThan(0.9)
  for (let day = 0; day < 366; day++) expect(season(day, false).grass).toMatch(/^#[0-9a-f]{6}$/)
  expect(daylight(171, 20, false)).toBeGreaterThan(0.5)
  expect(daylight(355, 17.5, false)).toBe(0)
  expect(daylight(355, 12, false)).toBe(1)
  expect(isSouth('Europe/Warsaw')).toBe(false)
  expect(isSouth('Australia/Sydney')).toBe(true)
})

test('the table of sizes fits the drawings', () => {
  for (const [id, sizes] of Object.entries(extents)) {
    const find = id in finds
    expect(sizes).toHaveLength(find ? 4 : 5)
    sizes.forEach((size, i) => {
      const real = extentOf((p) => (find ? wonder(p, id as 'whale', i + 1, '#e5483d') : drawBuilding(p, id as Look, i + 1, '#e5483d')))
      real.forEach((v, side) => expect(Math.abs(size[side] - v), `${id} ${i + 1}`).toBeLessThanOrEqual(1.01))
    })
  }
})

// The worst case: every building and find, some of them at their biggest after a few weeks.
test('no building and no find covers another, on any day', () => {
  globalThis.Path2D ??= class { moveTo() {} quadraticCurveTo() {} closePath() {} } as unknown as typeof Path2D
  const names = Object.keys(looks) as Look[]
  for (let seed = 1; seed <= 40; seed++) {
    const fast = seed % 2 ? 1 : 4
    const on = (day: number) => new Date(Date.UTC(2027, 0, 1 + Math.round(day))).toISOString().slice(0, 10)
    const p = plan(island(365, {
      seed: seed * 7919, days: days(365, seed),
      buildings: Array.from({ length: plots }, (_, i) => ({
        ...building(i + 1, on(i)), look: names[(i * 5 + seed) % names.length],
        levels: [0, 20, 60, 130, 240].map((d) => ({ at: 1, date: on(i + d / fast) })),
      })),
      finds: (['deer', 'stones', 'statue'] as const).map((id, i) => found(id, ...Array.from({ length: 10 }, (_, n) => on(5 + i * 3 + (n * 25) / fast)))),
    }))
    for (const day of [0, 6, 25, 60, 120, 364]) {
      const size = p.size(day)
      const { town } = scene(p, day, { width: 900, height: 560, zoom: 1, x: 0, y: 0 }, { day: 1, south: false }, '#e5483d')
      expect(town / bigness(size)).toBeGreaterThan(0.5)
      const boxes = p.things.flatMap((t) => {
        if (t.day > day || t.type === 'plant') return []
        const [e, scale]: [Extent, number] =
          t.type === 'building' ? [extents[t.building.look][levelOn(t.building, p.date(day)) - 1], shown.building]
          : t.type === 'find' ? [extents[t.find.id as 'deer'][rarityOf(starsOn(t.find, p.date(day))) - 1], shown.find]
          : [flagExtent, shown.building]
        const [x, y, s] = [t.x * size, t.y * size * flat, scale * town * 0.999]
        return [[x - e[0] * s, x + e[1] * s, y - e[2] * s, y + e[3] * s]]
      })
      boxes.forEach((a, i) => boxes.slice(0, i).forEach((b) => expect(a[0] >= b[1] || b[0] >= a[1] || a[2] >= b[3] || b[2] >= a[3], `island ${seed}, day ${day}`).toBe(true)))
    }
  }
})

test('every place for a building or a find is on the land from the first day on', () => {
  for (let seed = 0; seed < 150; seed++) {
    const many = Array.from({ length: plots }, (_, i) => building(i + 1, '2027-01-01'))
    const p = plan(island(1, { seed: seed * 31, buildings: many, finds: (['deer', 'stones', 'statue'] as const).map((id) => found(id, '2027-01-01')) }))
    const { edge, beach } = p.coast(0)
    for (const t of p.things.filter((t) => t.type !== 'plant')) {
      const i = Math.floor(((Math.atan2(t.y, t.x) / (Math.PI * 2) + 1) % 1) * corners)
      expect(Math.hypot(t.x, t.y) * p.size(0)).toBeLessThan(edge[i] - beach[i])
    }
  }
})

test('stars make a find rarer', () => {
  expect([0, 1, 2, 3, 5, 6, 9, 10, 12].map(rarityOf)).toEqual([0, 1, 1, 2, 2, 3, 3, 4, 4])
  expect(starsText(1)).toBe('1 star, 2 more for rare')
  expect(starsText(6)).toBe('6 stars, 4 more for legendary')
  expect(starsText(10)).toBe('all 10 stars')
  expect(nextStar({ id: 'deer', dates: ['2027-02-01'], count: 26, next: 50 })).toBe('24 more exercise days for the next star.')
  expect(nextStar({ id: 'statue', dates: ['2027-02-01'], count: 12, next: 18 })).toContain('at 12%')
  expect(nextStar({ id: 'whale', dates: [], count: 12, next: 0 })).toBe('It is as rare as it gets.')
})

test('the hunt of this week and the treasures that wait', () => {
  const hunt = (week: string, more: Partial<Hunt> = {}): Hunt => ({ week, kind: 'steps', target: 50_000, amount: 20_000, done: '', opened: false, find: '', ...more })
  expect(huntsNow(island(2, { today: '2027-01-02' }))).toEqual({ now: undefined, ready: [], next: '2027-01-04' })
  expect(huntsNow(island(2, { year: 2029, today: '2029-01-01' })).next).toBe('2029-01-01')
  const list = [hunt('2027-01-04', { done: '2027-01-08' }), hunt('2027-01-11', { done: '2027-01-12', opened: true, find: 'whale' }), hunt('2027-01-18')]
  const s = huntsNow(island(18, { today: '2027-01-24', hunts: list }))
  expect([s.now, s.ready, s.next]).toEqual([list[2], [list[0]], '2027-01-25'])
  // The last full week of 2027 begins on 20 December.
  expect(huntsNow(island(360, { today: '2027-12-26', hunts: [hunt('2027-12-20')] })).next).toBe('')
  expect(huntsNow(island(362, { today: '2027-12-28', hunts: [hunt('2027-12-20')] })).now).toBeUndefined()
  expect(huntText(list[2])).toEqual({ task: 'Walk 50,000 steps this week', so: '20,000 steps so far, 30,000 steps to go' })
  expect(huntText(hunt('2027-01-04', { kind: 'exercise', target: 3, amount: 1 })).so).toBe('1 of 3 days so far')
  expect(huntText(hunt('2027-01-04', { kind: 'exercise', target: 3, amount: 1 })).task).toBe('Exercise or run on 3 days')
  expect(huntText(hunt('2027-01-04', { kind: 'exercise', target: 3, amount: 1 }), false).task).toBe('Exercise on 3 days')
  expect(huntText(hunt('2027-01-04', { kind: 'cardio', target: 1, amount: 0 }))).toEqual({ task: 'Do cardio on 1 day', so: '0 of 1 day so far' })
  expect([[], ['Squats'], ['A', 'B'], ['A', 'B', 'C', 'D'], ['A', 'B', 'C', 'D', 'E']].map(countsText)).toEqual(['', 'Squats counts.', 'A and B count.', 'A, B, C and D count.', 'A, B, C and 2 more count.'])
})
