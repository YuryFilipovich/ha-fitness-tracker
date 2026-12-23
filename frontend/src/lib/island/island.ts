import { addDays } from '../exercises/log'

/** What a day was mostly made of. Empty: nothing was recorded, so nothing grows. */
export type Kind = '' | 'walk' | 'run' | 'strength' | 'rest'
export type IslandDay = {
  steps: number
  /** Metres of the logged runs. */
  run: number
  /** Points for exercises: one for a repetition or for two seconds. */
  strength: number
  kind: Kind
  active: boolean
}
export type Level = { at: number; date: string | null }
export type Building = {
  exercise: number
  name: string
  unit: 'reps' | 'seconds' | 'metres' | 'kilometres' | 'weight'
  count_name: string
  look: Look
  /** Whether the person chose the look. */
  chosen: boolean
  amount: number
  since: string
  /** The first level is reached with the first entry. */
  levels: Level[]
}
export type Tower = { from: string; to: string; days: number; standing: boolean }
export type Find = { id: FindId; dates: string[] }
export type Voyage = { date: string; name: string }
export type Title = { month: string; trait: Trait; land: Land }
export type Island = {
  on: boolean
  may_change: boolean
  today: string
  year: number
  years: number[]
  state: 'waiting' | 'growing' | 'finished'
  seed: number
  days: IslandDay[]
  buildings: Building[]
  towers: Tower[]
  finds: Find[]
  voyages: Voyage[]
  titles: Title[]
  /** What this person can find. Without running, nothing asks for a run. */
  possible: FindId[]
}

export const looks = {
  fortress: 'Fortress',
  windmill: 'Windmill',
  bridge: 'Stone bridge',
  tower: 'Leaning tower',
  mushrooms: 'Mushroom village',
  roses: 'Rose garden',
  temple: 'Stone temple',
  aqueduct: 'Aqueduct',
  observatory: 'Observatory',
  clock: 'Clock tower',
  forge: 'Forge',
  baths: 'Baths',
  train: 'Little railway',
} as const
export type Look = keyof typeof looks

/**
 * To add a find: a line here, its drawing in wonders.ts, and its rule in findAll and possible
 * of the server. On land it takes the next free one of `sites` in plan, in the sea a place in
 * `sea`; at the coast and in the sky there is always room. The order of what is already there
 * must stay, so that no island changes except for the new find. Like everything else it
 * follows from the days, so whoever earned it earlier gets it with that day's date.
 */
export const finds = {
  rainbow: { name: 'Rainbow', how: 'Be active again after three or more quiet days' },
  turtle: { name: 'Sea turtle', how: 'Be active every day from a Monday to a Sunday' },
  whale: { name: 'Whale', how: 'Walk more steps in a day than ever before' },
  dolphins: { name: 'Dolphins', how: 'Run further than ever before' },
  volcano: { name: 'Volcano', how: 'Beat your best day in an exercise' },
  chest: { name: 'Treasure chest', how: 'Keep a streak for 30 days' },
  deer: { name: 'Deer', how: 'Exercise on 50 days' },
  stones: { name: 'Stone circle', how: 'Be active on 100 days' },
  balloon: { name: 'Hot-air balloon', how: 'Walk a million steps' },
  serpent: { name: 'Sea serpent', how: 'Run a half marathon in one go' },
  statue: { name: 'Golden statue', how: 'Reach your step goal for the year' },
} as const
export type FindId = keyof typeof finds

const traits = {
  unbroken: ['Unbroken', 'You were active every single day.'],
  record: ['Soaring', 'You set a personal record.'],
  rising: ['Rising', 'You did much more than the month before.'],
  weekend: ['Weekend', 'Saturdays and Sundays were your big days.'],
  steady: ['Steady', 'Your days were much alike.'],
  stormy: ['Stormy', 'Quiet days took turns with very big ones.'],
  quiet: ['Quiet', 'A calm month. Everything you built is still there.'],
  calm: ['Calm', 'A month with room to breathe.'],
  bright: ['Bright', 'A good month, with a bit of everything.'],
} as const
export type Trait = keyof typeof traits
const lands = {
  walk: [['Forest', 'Meadows', 'Wildwood', 'Grove', 'Glade', 'Orchard'], 'Walking shaped it most.'],
  run: [['Shore', 'Tides', 'Long Beach', 'Coast', 'Sands', 'Lagoon'], 'Running shaped it most.'],
  strength: [['Peaks', 'Stronghold', 'Summit', 'Crags', 'Highlands', 'Citadel'], 'Your exercises shaped it most.'],
  mixed: [['Archipelago', 'Harbour', 'Haven', 'Isles', 'Bay', 'Refuge'], 'No single activity took the lead.'],
} as const
export type Land = keyof typeof lands

/**
 * The name of a finished month. Where in the list it begins depends on the island, so that two
 * people with much the same month seldom get the same name.
 */
export function titleOf(t: Title, seed: number): { name: string; why: string } {
  const [trait, why] = traits[t.trait]
  const [names, land] = lands[t.land]
  return { name: `The ${trait} ${names[(Number(t.month.slice(5)) - 1 + seed) % names.length]}`, why: `${why} ${land}` }
}

/** The steps at which the plant of a walked day gets bigger. */
export const plantSteps = [0, 3000, 7000, 12_000, 20_000]
export const plantNames = ['Flowers', 'A bush', 'A tree', 'A tall tree', 'A small wood'] as const

/**
 * An island without what this page cannot draw: a page that stays open during an update can
 * get finds, buildings or names that only the next version knows.
 */
export const known = (i: Island): Island => ({
  ...i,
  finds: i.finds.filter((f) => f.id in finds),
  possible: i.possible.filter((id) => id in finds),
  buildings: i.buildings.filter((b) => b.look in looks),
  titles: i.titles.filter((t) => t.trait in traits && t.land in lands),
})

/** What a day planted, and how big from 0 to 4. */
export function plantOf(d: IslandDay): { sort: 'flowers' | 'leafy' | 'palm' | 'pine'; size: number; name: string } | null {
  if (d.kind === 'run') {
    const size = d.run < 5000 ? 1 : d.run < 10_000 ? 2 : 3
    return { sort: 'palm', size, name: ['', 'Something for the beach', 'A palm', 'Two palms'][size] }
  }
  if (d.kind === 'strength') {
    const size = d.strength < 100 ? 1 : d.strength < 250 ? 2 : 3
    return { sort: 'pine', size, name: ['', 'A young pine', 'A pine', 'A tall pine'][size] }
  }
  if (d.kind === 'walk') {
    const size = plantSteps.findLastIndex((at) => d.steps >= at)
    return { sort: size ? 'leafy' : 'flowers', size, name: plantNames[size] }
  }
  return d.kind === 'rest' ? { sort: 'flowers', size: 0, name: 'Flowers' } : null
}

export function random(seed: number): () => number {
  let a = seed >>> 0
  return () => {
    a = (a + 0x6d2b79f5) >>> 0
    let t = Math.imul(a ^ (a >>> 15), 1 | a)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 2 ** 32
  }
}

/** Points at which the coast is worked out. */
export const corners = 240
const turn = Math.PI * 2

/**
 * Something on the island. Its place is a share of the island's size, so everything
 * keeps its place while the island grows, and the gaps between things only widen.
 */
export type Thing =
  /** The plants of a week stand together: x and y are the place of their grove, dx and dy how far each stands from it. */
  | { type: 'plant'; day: number; x: number; y: number; dx: number; dy: number; sort: 'flowers' | 'leafy' | 'pine'; size: number; look: number }
  | { type: 'building'; day: number; x: number; y: number; building: Building }
  | { type: 'find'; day: number; x: number; y: number; find: Find }
  | { type: 'flag'; day: number; x: number; y: number }

/** Something that stays at the coast, or off it, while the coast moves out. */
export type Rider =
  | { type: 'tower'; day: number; angle: number; off: number; tower: Tower; end: number }
  | { type: 'plant'; day: number; angle: number; off: number; sort: 'palm'; size: number; look: number }
  | { type: 'find'; day: number; angle: number; off: number; find: Find }
  | { type: 'ship'; day: number; angle: number; off: number; voyage: Voyage }

export type Plan = {
  island: Island
  /** The date of each day in `island.days`, and its angle on the coast. */
  date: (day: number) => string
  angle: (day: number) => number
  /** The size of the island without its bays and capes. `day` can lie between two days. */
  size: (day: number) => number
  /** How far the coast is from the middle in each direction, and how wide the beach is there. */
  coast: (day: number) => { edge: Float64Array; beach: Float64Array }
  strength: (day: number) => number
  running: (day: number) => number
  things: Thing[]
  riders: Rider[]
}

/** Places for buildings, as shares of the island's size. The mountains need the back. */
const plots: [number, number][] = [
  [0.02, 0.4], [-0.36, 0.3], [0.38, 0.26], [-0.62, 0.02], [0.63, -0.02], [-0.2, 0.68],
  [0.24, 0.7], [-0.6, 0.45], [0.62, 0.47], [-0.72, -0.34], [0.72, -0.36],
]
/** Places for finds on land, all kept free from the first day. Nothing stands on the last five yet: they are for finds that come later. */
const sites: [number, number][] = [
  [-0.3, -0.07], [0.33, -0.09], [-0.17, 0.15], [0.02, 0.61], [-0.4, 0.51], [0.41, 0.48], [-0.46, -0.32], [0.46, -0.36],
]
/** Where the mountains stand, and how far others keep away. */
export const range = { x: 0, y: -0.3, wide: 0.42, deep: 0.26 }

const between = (from: string, to: string) => Math.round((Date.parse(to) - Date.parse(from)) / 86_400_000)

export function plan(island: Island): Plan {
  const { days, year, seed } = island
  const start = `${year}-01-01`
  const count = between(start, `${year + 1}-01-01`)
  const index = (date: string) => between(start, date)
  const rnd = random(seed ^ Math.imul(year, 7919))
  const first = rnd() * turn
  const angle = (day: number) => first + (day / count) * turn

  // The running totals after each day, with the time before the first day in front.
  const [land, points, metres] = [[0], [0], [0]]
  const push = days.map((d) =>
    d.kind === '' ? 0 : Math.max(0.25, Math.min(2, Math.max(d.steps, d.run * 1.2) / 10_000 + Math.min(0.5, d.strength / 500))),
  )
  days.forEach((d, i) => {
    land.push(land[i] + Math.sqrt(push[i]))
    points.push(points[i] + d.strength)
    metres.push(metres[i] + d.run)
  })
  const at = (sums: number[]) => (day: number) => {
    const t = Math.min(Math.max(day + 1, 0), days.length)
    const i = Math.min(Math.floor(t), days.length - 1)
    return days.length ? sums[i] + (sums[i + 1] - sums[i]) * (t - i) : 0
  }
  const grown = at(land)
  const size = (day: number) => 135 + 278 * (grown(day) / 365) ** 0.55

  // Every island has waves in its coast of its own, on top of what the days add.
  const waves = [2, 3, 5, 8, 13].map((n) => ({ n, a: (0.16 * (0.4 + rnd())) / Math.sqrt(n), p: rnd() * turn }))
  const own = Array.from({ length: corners }, (_, i) => {
    const angle = (i / corners) * turn
    return waves.reduce((sum, w) => sum + w.a * Math.sin(w.n * angle + w.p), 1)
  })
  // How much each day pushes each piece of the coast: most in its own direction.
  const near: { day: number; weight: number }[][] = Array.from({ length: corners }, () => [])
  days.forEach((_, day) => {
    const centre = (angle(day) / turn) * corners
    for (let i = Math.floor(centre) - 8; i <= centre + 9; i++) {
      const away = ((i - centre) / corners) * count
      near[((i % corners) + corners) % corners].push({ day, weight: Math.exp(-((away / 3.2) ** 2)) / 5.67 })
    }
  })
  const coast = (day: number) => {
    const middle = size(day)
    const edge = new Float64Array(corners)
    const beach = new Float64Array(corners)
    for (let i = 0; i < corners; i++) {
      let [walked, ran] = [0, 0]
      for (const n of near[i]) {
        const share = Math.min(1, Math.max(0, day + 1 - n.day)) * n.weight
        walked += push[n.day] * share
        ran += days[n.day].run * share
      }
      edge[i] = middle * own[i] + (middle / 380) * 105 * walked
      beach[i] = Math.min(9 + middle * 0.03 + Math.min(54, ran / 55) * (middle / 380) ** 0.5, edge[i] * 0.3)
    }
    return { edge, beach }
  }

  const things: Thing[] = [{ type: 'flag', day: 0, x: 0.06, y: 0.12 }]
  const riders: Rider[] = []

  // Buildings take the best free plots in the order in which they were started.
  const order = plots.map((_, i) => i).sort((a, b) => Math.floor(a / 3) - Math.floor(b / 3) || (own[a * 7] < own[b * 7] ? -1 : 1))
  const buildings = [...island.buildings].sort((a, b) => a.since.localeCompare(b.since) || a.exercise - b.exercise)
  const extra: Building[] = buildings.slice(plots.length)
  const plot = (i: number) => ({ x: plots[order[i]][0] + (own[i * 11] - 1) * 0.12, y: plots[order[i]][1] + (own[i * 13] - 1) * 0.12 })
  buildings.slice(0, plots.length).forEach((building, i) => things.push({ type: 'building', day: index(building.since), ...plot(i), building }))

  island.towers.forEach((tower) => {
    const day = index(tower.from)
    // Beside the place of its first day and further back, or it would hide what that day left on the beach.
    const aside = Math.cos(angle(day)) < 0 ? 16 : -16
    riders.push({ type: 'tower', day, angle: angle(day + aside), off: 0, tower, end: index(tower.to) })
  })
  // Sea creatures and ships keep to the front and the sides, where they are seen. First come
  // three finds, then the ships, and the last two are free for finds that come later.
  const sea = [48, 128, 152, 12, 88, 196, 344, 28, 108, 172, 68, 358, 186].map((d) => ((d + (rnd() - 0.5) * 14) / 360) * turn)
  const volcano = ((236 + rnd() * 20) / 360) * turn
  const berths = 8
  const inSea: Partial<Record<FindId, number>> = { whale: 0, dolphins: 1, serpent: 2, volcano: 2 }
  const onLand: Partial<Record<FindId, number>> = { deer: 0, stones: 1, statue: 2 }
  const site = (i: number) => ({ x: sites[i][0] + (own[i * 17 + 5] - 1) * 0.12, y: sites[i][1] + (own[i * 19 + 5] - 1) * 0.12 })
  for (const find of island.finds) {
    const day = index(find.dates[0])
    const place = inSea[find.id]
    if (place !== undefined) riders.push({ type: 'find', day, angle: find.id === 'volcano' ? volcano : sea[place], off: find.id === 'volcano' ? 78 : 72, find })
    else if (find.id === 'turtle' || find.id === 'chest') riders.push({ type: 'find', day, angle: angle(day + 2), off: -13, find })
    else things.push({ type: 'find', day, ...(find.id in onLand ? site(onLand[find.id]!) : { x: 0, y: 0 }), find })
  }
  island.voyages.forEach((voyage, i) =>
    riders.push({ type: 'ship', day: Math.max(0, index(voyage.date)), angle: sea[3 + (i % berths)], off: 58 + 34 * Math.floor(i / berths), voyage }),
  )

  // While there are hardly any mountains, their place is a meadow like the rest.
  const hillsAt = (day: number) => 0.4 + 0.6 * Math.min(1, points[day + 1] / 12_000)
  const beachAt = (day: number) => Math.floor((((angle(day) / turn) % 1) + 1) * corners) % corners

  // The rest grows day by day. Each thing looks for a free place on the land that is
  // there on its day, near the piece of coast that the same day made.
  // Every plot and site is kept free from the start, so that a building or a find that comes
  // later moves nothing that is already there.
  const placed: { x: number; y: number; room: number; front?: boolean }[] = [
    { x: things[0].x, y: things[0].y, room: 10 },
    ...plots.map((_, i) => ({ ...plot(i), room: 27, front: true })),
    ...sites.map((_, i) => ({ ...site(i), room: 20, front: true })),
  ]
  const settle = (day: number, seed: number, needs: number, wish: (r: () => number, edge: Float64Array, middle: number) => [number, number]) => {
    const rnd = random(seed)
    const middle = size(day)
    const { edge, beach } = coast(day)
    const hills = hillsAt(day)
    let [x, y] = [0, 0]
    for (let tight = 1; tight > 0.02; tight *= 0.8) {
      for (let tries = 0; tries < 14; tries++) {
        ;[x, y] = wish(rnd, edge, middle)
        const far = Math.hypot(x, y)
        const i = Math.floor(((Math.atan2(y, x) / turn + 1) % 1) * corners)
        if (far * middle > edge[i] - beach[i] - 12 * Math.sqrt(tight)) continue
        if (((x - range.x) / range.wide) ** 2 + ((y - range.y) / range.deep) ** 2 < hills ** 2) continue
        // Behind the mountains nobody would see it.
        if (tight > 0.2 && y < range.y && Math.abs(x - range.x) < 0.24) continue
        // What stands in front of a building would hide it, so there it needs more room.
        if (placed.every((p) => Math.hypot(p.x - x, (p.y + (p.front ? 14 / middle : 0) - y) * 0.85) * middle > (p.room + needs) * tight)) {
          placed.push({ x, y, room: needs })
          return { x, y }
        }
      }
    }
    placed.push({ x, y, room: needs })
    return { x, y }
  }
  const anywhere = (r: () => number): [number, number] => {
    const [a, d] = [r() * turn, Math.sqrt(r()) * 0.8]
    return [Math.cos(a) * d, Math.abs(Math.sin(a)) * d] // not behind the mountains
  }
  const mix = (n: number) => Math.imul(seed + n * 2654435761, 1597334677) >>> 0
  let grove = { week: -1, x: 0, y: 0, trees: 0, turned: 0 }
  days.forEach((d, day) => {
    for (const building of extra)
      if (index(building.since) === day) things.push({ type: 'building', day, ...settle(day, mix(day + 1000), 27, anywhere), building })
    const plant = plantOf(d)
    if (!plant) return
    const look = random(mix(day + 500))()
    if (plant.sort === 'palm') {
      riders.push({ type: 'plant', day, angle: angle(day), off: -(6 + look * Math.max(6, coast(day).beach[beachAt(day)] - 12)), sort: 'palm', size: plant.size, look })
      return
    }
    // The first plant of a week looks for a place for its grove. Half of the groves that
    // begin with a pine are at the mountains, the others near the coast of their day.
    const week = Math.floor(day / 7)
    if (grove.week !== week) {
      const mountain = plant.sort === 'pine' && look < 0.5
      const at = settle(day, mix(day), 21, (r, edge, middle) => {
        if (mountain) {
          const [a, d] = [r() * turn, hillsAt(day) + 0.08 + r() ** 1.4 * 1.1]
          return [range.x + Math.cos(a) * range.wide * d, range.y + Math.sin(a) * range.deep * d * 1.25]
        }
        const a = angle(day) + (r() - 0.5) * 1.1
        const i = Math.floor((((a / turn) % 1) + 1) * corners) % corners
        const d = (edge[i] / middle) * (0.86 - r() ** 1.2 * 0.62)
        return [Math.cos(a) * d, Math.sin(a) * d]
      })
      grove = { week, ...at, trees: 0, turned: look * turn }
    }
    // Inside a grove the plants fill a round spot from the middle, like seeds in a sunflower.
    // Where the coast is close they move together, also for when they are drawn bigger later.
    const way = grove.turned + grove.trees * 2.4
    let far = 7.5 * Math.sqrt(grove.trees)
    const { edge, beach } = coast(day)
    const [gx, gy] = [grove.x * size(day), grove.y * size(day)]
    for (; far > 0.5; far *= 0.7) {
      const [x, y] = [gx + Math.cos(way) * far * 1.5, gy + Math.sin(way) * far * 1.5]
      const i = Math.floor(((Math.atan2(y, x) / turn + 1) % 1) * corners)
      if (Math.hypot(x, y) < edge[i] - beach[i] - 5) break
    }
    grove.trees++
    things.push({ type: 'plant', day, x: grove.x, y: grove.y, dx: Math.cos(way) * far, dy: Math.sin(way) * far, sort: plant.sort, size: plant.size, look })
  })

  return {
    island, things, riders, angle, size, coast,
    date: (day) => addDays(start, day),
    strength: at(points),
    running: at(metres),
  }
}

/** The level of a building on a date, from 1. 0: not started yet. */
export const levelOn = (b: Building, date: string) => b.levels.filter((l) => l.date !== null && l.date <= date).length

/** The weeks a lighthouse has stood for after a day: one floor each. */
export function floorsOn(plan: Plan, t: { day: number; end: number }, day: number): number {
  let active = 0
  for (let i = t.day; i <= Math.min(day, t.end); i++) if (plan.island.days[i]?.active) active++
  return Math.floor(active / 7)
}
