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
/** Dates holds the day of each star, count how much was done and next the count that earns a star, or 0. */
export type Find = { id: FindId; dates: string[]; count: number; next: number }
export type HuntKind = keyof typeof huntKinds
/** The treasure hunt of the week that begins on the Monday `week`. */
export type Hunt = { week: string; kind: HuntKind; target: number; amount: number; done: string; opened: boolean; find: FindId | '' }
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
  hunts: Hunt[]
  /** The person's exercises that count for the newest hunt, if it asks for a type of exercise. */
  counts: string[]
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
 * To add a find: a line here (`more` is what the next star takes), its drawing in wonders.ts, and its rule in findAll, milestones and
 * possible of the server. On land it takes the next free one of `sites`, in the sea a place in
 * `sea`; at the coast and in the sky there is always room. The order of what is already there
 * must stay, so that no island changes except for the new find. Like everything else it
 * follows from the days, so whoever earned it earlier gets it with that day's date.
 */
export const finds = {
  rainbow: { name: 'Rainbow', how: 'Be active again after three or more quiet days', more: 'more comeback' },
  turtle: { name: 'Sea turtle', how: 'Be active every day from a Monday to a Sunday', more: 'more full week' },
  whale: { name: 'Whale', how: 'Walk more steps in a day than ever before', more: 'more step record' },
  dolphins: { name: 'Dolphins', how: 'Run further than ever before', more: 'more running record' },
  volcano: { name: 'Volcano', how: 'Beat your best day in an exercise', more: 'more exercise record' },
  gold: { name: 'Dragon’s gold', how: 'Keep a streak for 30 days', more: 'more 30-day streak' },
  deer: { name: 'Deer', how: 'Exercise on 25 days', more: 'more exercise day' },
  stones: { name: 'Stone circle', how: 'Be active on 30 days', more: 'more active day' },
  balloon: { name: 'Hot-air balloon', how: 'Walk 300,000 steps', more: 'more step' },
  serpent: { name: 'Sea serpent', how: 'Run a half marathon in one go', more: 'more half marathon' },
  statue: { name: 'Golden statue', how: 'Walk a tenth of your step goal for the year', more: '' },
} as const
export type FindId = keyof typeof finds
/** What a find is with one star, and what it grows to with more. */
export const rarities = [
  { name: 'Common', stars: 1 },
  { name: 'Rare', stars: 3 },
  { name: 'Epic', stars: 6 },
  { name: 'Legendary', stars: 10 },
] as const
/** The size of a find from 1 to 4, or 0 without a star. */
export const rarityOf = (stars: number) => rarities.filter((r) => r.stars <= stars).length
export const starsOn = (f: Find, date: string) => f.dates.filter((d) => d <= date).length

export const huntKinds = { steps: 'Steps', exercise: 'Exercise', big: 'One big day', active: 'Active days', run: 'Running', strength: 'Strength', core: 'Core', cardio: 'Cardio', stretch: 'Stretching and balance' } as const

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
  hunts: i.hunts.filter((h) => h.kind in huntKinds && (!h.find || h.find in finds)),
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

/** The island is seen from the side and above, so its depth looks shorter. */
export const flat = 0.6
/** How big things are drawn on an island of a size. They grow more slowly than the land. */
export const bigness = (size: number) => Math.min(1.5, (size / 150) ** 0.35)
/** How big things are next to each other. Small enough that the land is what one sees. */
export const shown = { plant: 0.62, building: 0.66, find: 0.76 }

/** The room of something in the picture: to each side, up and down from where it stands. */
export type Room = { side: number; up: number; down: number }
const room = (side: number, up: number, down: number, scale: number): Room => ({ side: side * scale, up: up * scale, down: down * scale })
/** Enough for nearly every building and find at its biggest. */
const rooms = { building: room(56, 90, 15, shown.building), find: room(42, 78, 14, shown.find), flag: room(20, 40, 6, shown.building), grove: { side: 25, up: 34, down: 11 } }
/** Places for buildings and for finds on land. Two of the latter are for finds that come later. */
export const [plots, sites] = [12, 5]
/** Where the mountains stand, and how far others keep away. */
export const range = { x: 0.04, y: -0.3, wide: 0.5, deep: 0.2 }

type Spot = { x: number; y: number; room: Room }
/** Whether one thing would cover a part of the other. `unit` is the length 1 of the drawings, as a share of the island's size. */
const covers = (a: Spot, b: Spot, unit: number) =>
  Math.abs(a.x - b.x) < (a.room.side + b.room.side) * unit &&
  (a.y - b.y) * flat < (a.room.up + b.room.down) * unit &&
  (b.y - a.y) * flat < (b.room.up + a.room.down) * unit
const unitAt = (size: number) => bigness(size) / size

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
  const size = (day: number) => 240 + 375 * (grown(day) / 365) ** 0.55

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

  // Every place for a building or a find is chosen before the first day and kept free from then
  // on, so that whatever comes later moves nothing that is already there. The village grows
  // around the flag, and the finds are spread over the land.
  const flag: Spot = { x: 0.03, y: 0.1, room: rooms.flag }
  const kept: Spot[] = [flag]
  const inland = (x: number, y: number) => own[Math.floor(((Math.atan2(y, x) / turn + 1) % 1) * corners)] - Math.hypot(x, y) * 1.3
  const keep = (room: Room, village: boolean): Spot => {
    let best: Spot = flag
    for (let tight = 1; best === flag; tight *= 0.93) {
      const unit = unitAt(590) * tight
      let nearest = Infinity
      for (let tries = 0; tries < 120; tries++) {
        const [a, d, wish] = [rnd() * turn, Math.sqrt(rnd()), rnd()]
        const spot = { x: Math.cos(a) * d, y: Math.sin(a) * d, room }
        const side = room.side * unit
        if (Math.min(inland(spot.x - side, spot.y), inland(spot.x + side, spot.y), inland(spot.x, spot.y + (room.down * unit) / flat)) < 0) continue
        // Beside the mountains there is land too, but behind them nobody would see it.
        if (spot.y - (room.up * unit * 0.5) / flat < range.y + 0.1 && Math.abs(spot.x - range.x) < range.wide + side) continue
        if (kept.some((k) => covers(k, spot, unit))) continue
        const far = village ? Math.hypot(spot.x - flag.x, (spot.y - flag.y) * 0.8) + wish * 0.15 : wish
        if (far < nearest) [nearest, best] = [far, spot]
      }
    }
    kept.push(best)
    return best
  }
  const plot = Array.from({ length: plots }, () => keep(rooms.building, true))
  const site = Array.from({ length: sites }, () => keep(rooms.find, false))

  const things: Thing[] = [{ type: 'flag', day: 0, x: flag.x, y: flag.y }]
  const riders: Rider[] = []
  // Buildings take the plots in the order in which they were started.
  const buildings = [...island.buildings].sort((a, b) => a.since.localeCompare(b.since) || a.exercise - b.exercise)
  const extra: Building[] = buildings.slice(plots)
  buildings.slice(0, plots).forEach((building, i) => things.push({ type: 'building', day: index(building.since), x: plot[i].x, y: plot[i].y, building }))

  island.towers.forEach((tower) => {
    const day = index(tower.from)
    // Beside the place of its first day and further back, or it would hide what that day left on the beach.
    const aside = Math.cos(angle(day)) < 0 ? 16 : -16
    riders.push({ type: 'tower', day, angle: angle(day + aside), off: 0, tower, end: index(tower.to) })
  })
  // Sea creatures keep to the front, where they are seen, and ships to the sides. A find that
  // comes later can take a place between them.
  const about = (degrees: number, wide: number) => ((degrees + (rnd() - 0.5) * wide) / 360) * turn
  const inSea: Partial<Record<FindId, number>> = {
    whale: about(48, 8), dolphins: about(132, 8), turtle: about(70, 8), serpent: about(111, 8), gold: about(91, 6), volcano: about(246, 16),
  }
  const berths = [14, 166, 28, 152, 352, 188, 338, 202].map((d) => about(d, 5))
  const onLand: Partial<Record<FindId, number>> = { deer: 0, stones: 1, statue: 2 }
  for (const find of island.finds) {
    const day = index(find.dates[0])
    const angle = inSea[find.id]
    if (angle !== undefined) riders.push({ type: 'find', day, angle, off: find.id === 'volcano' ? 100 : 84, find })
    else {
      const { x, y } = site[onLand[find.id] ?? 0]
      things.push({ type: 'find', day, x, y, find })
    }
  }
  island.voyages.forEach((voyage, i) =>
    riders.push({ type: 'ship', day: Math.max(0, index(voyage.date)), angle: berths[i % berths.length], off: 76 + 40 * Math.floor(i / berths.length), voyage }),
  )

  // While there are hardly any mountains, their place is a meadow like the rest.
  const hillsAt = (day: number) => 0.4 + 0.6 * Math.min(1, points[day + 1] / 12_000)
  const beachAt = (day: number) => Math.floor((((angle(day) / turn) % 1) + 1) * corners) % corners

  // The rest grows day by day. Each grove looks for a free place on the land that is
  // there on its day, near the piece of coast that the same day made.
  const placed: Spot[] = []
  const settle = (day: number, seed: number, room: Room, wish: (r: () => number, edge: Float64Array, middle: number) => [number, number]) => {
    const rnd = random(seed)
    const middle = size(day)
    const { edge, beach } = coast(day)
    const hills = hillsAt(day)
    // On a small island the kept places are for buildings that are small as well.
    const [now, later] = [unitAt(middle), unitAt(Math.max(middle, 420))]
    let spot: Spot = { x: 0, y: 0, room }
    for (let tight = 1; tight > 0.02; tight *= 0.85) {
      for (let tries = 0; tries < 24; tries++) {
        const [x, y] = wish(rnd, edge, middle)
        spot = { x, y, room }
        const far = Math.hypot(x, y)
        const i = Math.floor(((Math.atan2(y, x) / turn + 1) % 1) * corners)
        if (far * middle > edge[i] - beach[i] - 14 * Math.sqrt(tight)) continue
        if (((x - range.x) / range.wide) ** 2 + ((y - range.y) / range.deep) ** 2 < hills ** 2) continue
        // Behind the mountains nobody would see it.
        if (tight > 0.2 && y < range.y && Math.abs(x - range.x) < 0.4) continue
        // Trees may stand close to other trees, but not over a building or a find.
        if (kept.some((k) => covers(k, spot, later * Math.min(1, tight * 1.6)))) continue
        if (placed.every((p) => Math.hypot(p.x - x, (p.y - y) * 0.85) > (p.room.side + room.side) * now * tight)) {
          placed.push(spot)
          return spot
        }
      }
    }
    placed.push(spot)
    return spot
  }
  const anywhere = (r: () => number): [number, number] => {
    const [a, d] = [r() * turn, Math.sqrt(r()) * 0.8]
    return [Math.cos(a) * d, Math.abs(Math.sin(a)) * d] // not behind the mountains
  }
  const mix = (n: number) => Math.imul(seed + n * 2654435761, 1597334677) >>> 0
  let grove = { week: -1, x: 0, y: 0, trees: 0, turned: 0 }
  days.forEach((d, day) => {
    for (const building of extra)
      if (index(building.since) === day) {
        const { x, y, room } = settle(day, mix(day + building.exercise * 1000), rooms.building, anywhere)
        kept.push({ x, y, room })
        things.push({ type: 'building', day, x, y, building })
      }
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
      const { x, y } = settle(day, mix(day), rooms.grove, (r, edge, middle) => {
        if (mountain) {
          const [a, d] = [r() * turn, hillsAt(day) + 0.08 + r() ** 1.4 * 1.1]
          return [range.x + Math.cos(a) * range.wide * d, range.y + Math.sin(a) * range.deep * d * 1.25]
        }
        const a = angle(day) + (r() - 0.5) * 1.1
        const i = Math.floor((((a / turn) % 1) + 1) * corners) % corners
        const d = (edge[i] / middle) * (0.86 - r() ** 1.2 * 0.62)
        return [Math.cos(a) * d, Math.sin(a) * d]
      })
      grove = { week, x, y, trees: 0, turned: look * turn }
    }
    // Inside a grove the plants fill a round spot from the middle, like seeds in a sunflower.
    // Where the coast is close they move together, also for when they are drawn bigger later.
    const way = grove.turned + grove.trees * 2.4
    let far = 6.5 * Math.sqrt(grove.trees)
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
