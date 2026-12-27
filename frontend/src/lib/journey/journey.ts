import { api } from '../api'
import { scenes, type Scene } from '../passport/names'
import { plural, shortDate } from '../progress'
import { daysBetween } from '../running/running'
import { distance } from '../units.svelte'

export type Walker = {
  person_id: number
  status: 'invited' | 'walking' | 'left'
  metres: number
  today: number
  finished: string | null
  /** Days on which they walked, and the longest of them. */
  days: number
  best: number
  best_day: string
  /** Days on which they walked more than anyone else. Not in a race. */
  most: number
}
export type Journey = {
  id: number
  route: string
  kind: 'solo' | 'household' | 'race'
  /** By bike: only logged rides count. Otherwise only what people walk. */
  ride: boolean
  from: string
  state: 'upcoming' | 'walking' | 'finished'
  status: 'invited' | 'walking' | 'left'
  created_by: number | null
  metres: number
  today: number
  finished: string | null
  /** The day of each stop passed, without the start. */
  reached: string[]
  /** The day half of the way was done. */
  halfway: string | null
  /** The last day that counted for someone who left. */
  left: string | null
  usual: number
  arrival: string | null
  /** Metres more today that bring the arrival one day closer. */
  sooner: number
  /** Days on which anyone walked, and the longest of them. */
  days: number
  best: number
  best_day: string
  people: Walker[]
  others: number
}
export type Journeys = {
  today: string
  on: boolean
  may_change: boolean
  step: { mm: number; source: 'typed' | 'measured' | 'assumed' | ''; used: boolean }
  usual: number
  /** The same for rides. */
  usual_ride: number
  members: { id: number; name: string; colour: string }[]
  journeys: Journey[]
  /** Made by people themselves. */
  routes: Route[]
  /** The servers outside the home that find places and ways. Empty if that is turned off. */
  search: string[]
}
/** Without a scene, the postcard shows one that fits what is written about the place. */
export type Stop = { name: string; at: number; about: string; scene?: Scene }
export type Route = {
  id: string
  name: string
  about: string
  length: number
  shape: [number, number][]
  stops: Stop[]
  /** Made by someone in the app, by the person who asks, and on a journey. */
  own?: boolean
  mine?: boolean
  used?: boolean
}

/** Numbers as the server keeps them: x and y, each as the difference to the point before. */
type Packed = number[]
type PackedMap = { land: Packed[][]; lakes: Packed[][]; rivers: Packed[]; borders: Packed[] }
type PackedWay = {
  points: Packed // x, y and metres from the start
  /** The points that are reached by ship from the point before. */
  ships?: number[]
  /** The detailed map along the way, which own routes do not have. */
  cell?: [number, number]
  cells?: string[]
  box: [number, number, number, number]
  /** Without these the route is shown on the map of the world. */
  map?: PackedMap & { countries: [string, number, number][] }
  cities?: [number, number, string][]
}
type PackedWorld = PackedMap & { step: number; cells: string[]; countries: [string, number, number][]; cities: [number, number, string, number][] }
type PackedArea = PackedMap & { cities: [number, number, string, number][] }
type PackedPiece = Record<'edge' | 'rivers' | 'main' | 'primary' | 'secondary', Packed[]> &
  Record<'forest' | 'town' | 'water', Packed[][]> & { places: [number, number, string, number, number][] }

/** A name on the map. The lower the rank, the more important. */
export type Label = { x: number; y: number; name: string; rank: number }
export type Base = { land: Path2D; lakes: Path2D; rivers: Path2D; borders: Path2D; cities: Label[] }
export type Way = Omit<Base, 'cities'> & {
  x: Float64Array
  y: Float64Array
  /** Metres from the start to each point, measured along the real roads. */
  at: Float64Array
  ships: number[]
  cell: [number, number]
  cells: string[]
  box: { left: number; right: number; bottom: number; top: number }
  /** Set if the map is the one of the whole world, which repeats to the east and west. */
  world: World | null
  countries: Label[]
  cities: Label[]
}
/** A closer look at the world, in squares of `step` degrees. */
export type World = { step: number; cells: string[] }
export type Piece = Record<'edge' | 'forest' | 'town' | 'water' | 'rivers' | 'main' | 'primary' | 'secondary', Path2D> & {
  places: Label[]
}

const EARTH = 6_371_009
const rad = Math.PI / 180

/** The Mercator projection, as most maps on the web use it, in degrees: x is the longitude. */
export const mercator = (lat: number) => Math.log(Math.tan(Math.PI / 4 + (lat * rad) / 2)) / rad
export const latitude = (y: number) => (2 * Math.atan(Math.exp(y * rad)) - Math.PI / 2) / rad
/** How many metres one unit on the map is at a height of the map. */
export const metresPerUnit = (y: number) => EARTH * rad * Math.cos(latitude(y) * rad)

/** Adds up the differences and projects: [x, y, x, y, …]. */
export function unpack(packed: Packed, scale: number): Float64Array {
  const out = new Float64Array(packed.length)
  let x = 0
  let y = 0
  for (let i = 0; i < packed.length; i += 2) {
    out[i] = (x += packed[i]) / scale
    out[i + 1] = mercator((y += packed[i + 1]) / scale)
  }
  return out
}

function draw(lines: Packed[], scale: number, closed: boolean, path = new Path2D()): Path2D {
  for (const line of lines) {
    const p = unpack(line, scale)
    path.moveTo(p[0], p[1])
    for (let i = 2; i < p.length; i += 2) path.lineTo(p[i], p[i + 1])
    if (closed) path.closePath()
  }
  return path
}
function areas(list: Packed[][], scale: number): Path2D {
  const path = new Path2D()
  for (const rings of list) draw(rings, scale, true, path)
  return path
}

/** The way itself: where each point is and how far along. */
export function unpackWay(points: Packed): Pick<Way, 'x' | 'y' | 'at'> {
  const n = points.length / 3
  const way = { x: new Float64Array(n), y: new Float64Array(n), at: new Float64Array(n) }
  let [x, y, at] = [0, 0, 0]
  for (let i = 0; i < n; i++) {
    way.x[i] = (x += points[3 * i]) / 1e5
    way.y[i] = mercator((y += points[3 * i + 1]) / 1e5)
    way.at[i] = at += points[3 * i + 2]
  }
  return way
}

/** The last point that is at most `metres` from the start. */
export function pointBefore(at: Float64Array, metres: number): number {
  let low = 0
  let high = at.length - 1
  while (low < high) {
    const middle = (low + high + 1) >> 1
    if (at[middle] <= metres) low = middle
    else high = middle - 1
  }
  return low
}

/** The place on the map after a number of metres along the way. */
export function place(way: Pick<Way, 'x' | 'y' | 'at'>, metres: number): { x: number; y: number } {
  const i = pointBefore(way.at, metres)
  if (i === way.at.length - 1 || metres <= 0) return { x: way.x[i], y: way.y[i] }
  const share = (metres - way.at[i]) / (way.at[i + 1] - way.at[i])
  return { x: way.x[i] + (way.x[i + 1] - way.x[i]) * share, y: way.y[i] + (way.y[i + 1] - way.y[i]) * share }
}

/** The part of the way between two distances. Points closer than `gap` metres are left out. Crossings are not drawn. */
export function stretch(way: Pick<Way, 'x' | 'y' | 'at' | 'ships'>, from: number, to: number, gap = 0): Path2D {
  const path = new Path2D()
  const [a, b] = [place(way, from), place(way, to)]
  path.moveTo(a.x, a.y)
  let last = from
  const ships = new Set(way.ships)
  for (let i = pointBefore(way.at, from) + 1; i < way.at.length && way.at[i] <= to; i++) {
    if (ships.has(i)) {
      path.lineTo(way.x[i - 1], way.y[i - 1])
      path.moveTo(way.x[i], way.y[i])
      last = way.at[i]
      continue
    }
    if (way.at[i] - last < gap) continue
    path.lineTo(way.x[i], way.y[i])
    last = way.at[i]
  }
  path.lineTo(b.x, b.y)
  return path
}

/** The crossings. */
export function crossings(way: Pick<Way, 'x' | 'y' | 'ships'>): Path2D {
  const path = new Path2D()
  for (const i of way.ships) {
    path.moveTo(way.x[i - 1], way.y[i - 1])
    path.lineTo(way.x[i], way.y[i])
  }
  return path
}

/** Whether a stop is reached by ship from the one before, without walking. */
export const byShip = (way: Pick<Way, 'at' | 'ships'>, stops: Stop[], index: number) =>
  index > 0 && stops[index].at === stops[index - 1].at && way.ships.some((i) => Math.abs(way.at[i] - stops[index].at) < 1)

/** The place at a distance. A port has the same distance as the one across the water, and this is the port on the near side. */
export function nearSide(way: Pick<Way, 'x' | 'y' | 'at' | 'ships'>, metres: number): { x: number; y: number } {
  const ship = way.ships.find((i) => Math.abs(way.at[i] - metres) < 1)
  return ship === undefined ? place(way, metres) : { x: way.x[ship - 1], y: way.y[ship - 1] }
}

/** Where a stop is on the map, on its own side of the water. */
export function stopPlace(way: Pick<Way, 'x' | 'y' | 'at' | 'ships'>, stops: Stop[], index: number): { x: number; y: number } {
  return byShip(way, stops, index) ? place(way, stops[index].at) : nearSide(way, stops[index].at)
}

/**
 * Kept until the page is closed, or the last `limit` of them. A failed answer is asked for
 * again next time.
 */
export function once<T>(load: (key: string) => Promise<T>, limit = Infinity) {
  const kept = new Map<string, Promise<T>>()
  return (key: string): Promise<T> => {
    let answer = kept.get(key)
    if (!answer) {
      answer = load(key)
      kept.set(key, answer)
      if (kept.size > limit) kept.delete(kept.keys().next().value!)
      answer.catch(() => kept.delete(key))
    }
    return answer
  }
}

const all = once(() => api<Route[]>('api/journey-routes'))
export const loadRoutes = () => all('')

const base = (map: PackedMap): Omit<Base, 'cities'> => ({
  land: areas(map.land, 1000),
  lakes: areas(map.lakes, 1000),
  rivers: draw(map.rivers, 1000, false),
  borders: draw(map.borders, 1000, false),
})
const named = (list: [string, number, number][]) => list.map(([name, x, y]) => ({ x, y: mercator(y), name, rank: 0 }))
/** The largest city first, whatever part of the map it comes from. */
const cities = (list: [number, number, string, number][]) => list.map(([x, y, name, people]) => ({ x, y: mercator(y), name, rank: -people }))

const world = once(async () => {
  const w = await api<PackedWorld>('api/journey-routes/world/way')
  return { ...base(w), world: { step: w.step, cells: w.cells }, countries: named(w.countries), cities: cities(w.cities) }
})
/** A piece of the world by its name, such as "1_5". */
export const loadArea = once(async (name: string): Promise<Base> => {
  const a = await api<PackedArea>(`api/journey-routes/world/${name}`)
  return { ...base(a), cities: cities(a.cities) }
})

/** The map around a route that has none of its own: enough for any shape of screen. */
export function room([left, bottom, right, top]: [number, number, number, number]): Way['box'] {
  const [low, high] = [mercator(bottom), mercator(top)]
  const [w, h] = [right - left, high - low]
  const size = Math.max(w, h) * 1.15 + 0.15
  // Around the world a second copy of everything would only confuse.
  const x = w > 180 ? w * 0.55 : Math.max(size, w * 0.9, 1.4 * h)
  const y = w > 180 ? w * 1.2 : Math.max(h * 0.8, w * 1.65, size * 0.8)
  return { left: (left + right) / 2 - x, right: (left + right) / 2 + x, bottom: (low + high) / 2 - y, top: (low + high) / 2 + y }
}

/** Where the way of a route is found. Own routes are only shown to those who may see them. */
export const wayPath = (route: string, person: number) =>
  route.startsWith('own-') ? `api/people/${person}/journey-routes/${route.slice(4)}/way` : `api/journey-routes/${route}/way`

export const loadWay = once(async (path: string): Promise<Way> => {
  const w = await api<PackedWay>(path)
  const way = { ...unpackWay(w.points), ships: w.ships ?? [], cell: w.cell ?? [1, 1], cells: w.cells ?? [] }
  if (!w.map) return { ...way, box: room(w.box), ...(await world('')) }
  const [left, bottom, right, top] = w.box
  return {
    ...way,
    box: { left, right, bottom: mercator(bottom), top: mercator(top) },
    ...base(w.map),
    world: null,
    countries: named(w.map.countries),
    cities: (w.cities ?? []).map(([x, y, name], rank) => ({ x, y: mercator(y), name, rank })),
  }
})

/** `key` is a route and the name of a piece, such as "warsaw-lisbon/42_149". */
export const loadPiece = once(async (key: string): Promise<Piece> => {
  const p = await api<PackedPiece>(`api/journey-routes/${key}`)
  const scale = 1e4
  return {
    edge: draw(p.edge, scale, true),
    forest: areas(p.forest, scale),
    town: areas(p.town, scale),
    water: areas(p.water, scale),
    rivers: draw(p.rivers, scale, false),
    main: draw(p.main, scale, false),
    primary: draw(p.primary, scale, false),
    secondary: draw(p.secondary, scale, false),
    places: p.places.map(([x, y, name, kind, people]) => ({ x, y: mercator(y), name, rank: kind * 100 - Math.log10(people + 1) })),
  }
}, 50)

/** A longitude between -180 and 180 degrees. Around the world they go on. */
export const wrap = (x: number) => x - 360 * Math.floor((x + 180) / 360)

export const pieceAt = (way: Pick<Way, 'cell'>, x: number, y: number) =>
  `${Math.floor(wrap(x) / way.cell[0])}_${Math.floor(latitude(y) / way.cell[1])}`

/** The nearest city, town or village within 4 km. A town counts from a little further than a village. */
export function nearby(places: Label[], at: { x: number; y: number }): string | null {
  const unit = metresPerUnit(at.y)
  let best = 4000
  let name = null
  for (const p of places) {
    const metres = Math.hypot(wrap(p.x - at.x), p.y - at.y) * unit * (p.rank < 100 ? 0.4 : p.rank < 200 ? 0.6 : 1)
    if (metres < best) {
      best = metres
      name = p.name
    }
  }
  return name
}

/** The stops around a distance. `next` is null at the end. */
export function between(stops: Stop[], metres: number): { last: Stop; next: Stop | null; index: number } {
  let index = 0
  while (index + 1 < stops.length && stops[index + 1].at <= metres) index++
  return { last: stops[index], next: stops[index + 1] ?? null, index }
}

/** The people in a race, the first one first. Whoever arrives on the same day shares a place. */
export function ranking(people: Walker[]): (Walker & { rank: number })[] {
  const order = (a: Walker, b: Walker) =>
    a.finished && b.finished ? a.finished.localeCompare(b.finished) : a.finished ? -1 : b.finished ? 1 : b.metres - a.metres
  const list = people.filter((p) => p.status !== 'invited').toSorted(order)
  return list.map((p) => ({ ...p, rank: list.findIndex((q) => order(p, q) === 0) + 1 }))
}

/**
 * How far each pin on the map turns, in degrees. Pins at the same place lean to the sides,
 * so that each can be seen. The own pin is the first and stays upright, and the next one
 * leans away from it, because towards it would hide it.
 */
export function lean(pins: { x: number; y: number }[]): { x: number; y: number; turn: number }[] {
  return pins.map((p, i) => {
    const beside = pins.slice(0, i).filter((q) => Math.hypot(q.x - p.x, q.y - p.y) < 30).length
    const away = p.x < pins[0].x ? -1 : 1
    return { ...p, turn: beside ? (beside % 2 ? away : -away) * 38 * Math.ceil(beside / 2) : 0 }
  })
}
export const ordinal = (n: number) => `${n}${n % 10 === 1 && n !== 11 ? 'st' : n % 10 === 2 && n !== 12 ? 'nd' : n % 10 === 3 && n !== 13 ? 'rd' : 'th'}`

export type Pass = { km: number; lat: number; lon: number }
/** The question for a language model. It names places by where they are, because it knows that better than distances along a way. */
export function prompt(start: string, end: string, length: number, along: Pass[], ride = false): string {
  const count = Math.min(25, Math.max(4, Math.round(length / 40_000)))
  return `I am ${ride ? 'cycling a virtual journey' : 'walking a virtual journey on foot'} from ${start} to ${end}. The route is ${Math.round(length / 1000)} km long and passes these points (kilometres from the start: latitude, longitude):
${along.map((p) => `${p.km} km: ${p.lat}, ${p.lon}`).join('\n')}

Suggest about ${count} milestones for me, in the order I reach them. They can be towns, sights or natural places. Each one must lie on this route or at most a few kilometres from it, and they should be spread evenly. Leave out the start and the end.

For each milestone give its name, its latitude and longitude in decimal degrees, and one or two short sentences in English, at most 200 characters, with something interesting about it. Use only facts you are sure of. Also choose the one word that describes how the place looks, for the picture on a postcard: ${Object.keys(scenes).join(', ')}.

Answer only with JSON in exactly this form, without any other text:
[{"name": "Example", "lat": 50.12, "lon": 19.34, "about": "What is interesting here.", "scene": "river"}]`
}

export { percent } from '../progress'

/** Whole percentages of a sum that add up to 100. */
export function shares(parts: number[]): number[] {
  const sum = parts.reduce((a, b) => a + b, 0)
  if (!sum) return parts.map(() => 0)
  const exact = parts.map((p) => (p / sum) * 100)
  const whole = exact.map(Math.floor)
  const order = exact.map((_, i) => i).sort((a, b) => exact[b] - whole[b] - (exact[a] - whole[a]))
  const missing = 100 - whole.reduce((a, b) => a + b, 0)
  for (const i of order.slice(0, missing)) whole[i]++
  return whole
}

export type Fact = { label: string; value: string; note: string }
/** What is worth telling about a finished journey. */
export function facts(j: Journey, route: Route, nameOf: (id: number) => string): Fact[] {
  const days = daysBetween(j.from, j.finished!) + 1
  const list: Fact[] = [
    { label: 'On average', value: `${distance(route.length / days)} a day`, note: j.kind === 'household' ? 'together' : '' },
    { label: j.ride ? 'Days with a ride' : 'Days with a walk', value: `${j.days} of ${days}`, note: '' },
    { label: j.kind === 'household' ? 'Best day together' : 'Longest day', value: distance(j.best), note: shortDate(j.best_day) },
  ]
  if (j.kind === 'household') {
    const walked = j.people.filter((p) => p.days > 0)
    if (walked.length > 1) {
      const top = walked.reduce((a, b) => (b.best > a.best ? b : a))
      list.push({ label: 'Longest day of one person', value: distance(top.best), note: `${nameOf(top.person_id)}, ${shortDate(top.best_day)}` })
      const most = walked.toSorted((a, b) => b.most - a.most)
      if (most[0].most > most[1].most)
        list.push({ label: j.ride ? 'Cycled more than anyone' : 'Walked more than anyone', value: `${nameOf(most[0].person_id)}, on ${plural(most[0].most, 'day')}`, note: most.slice(1).filter((p) => p.most).map((p) => `${nameOf(p.person_id)} ${p.most}`).join(', ') })
    }
  }
  // The stretch between two milestones that took the most days.
  let slow = { days: 0, from: '', to: '' }
  j.reached.forEach((date, i) => {
    const took = daysBetween(i ? j.reached[i - 1] : j.from, date)
    if (took > slow.days) slow = { days: took, from: route.stops[i].name, to: route.stops[i + 1].name }
  })
  if (route.stops.length > 2) {
    list.push({ label: 'Milestones', value: String(route.stops.length - 2), note: 'on the way' })
    if (slow.days > 1) list.push({ label: 'Slowest stretch', value: plural(slow.days, 'day'), note: `${slow.from} to ${slow.to}` })
  }
  const marathons = Math.floor(route.length / 42_195)
  if (marathons && !j.ride) list.push({ label: 'As far as', value: plural(marathons, 'marathon'), note: '' })
  return list
}

/** "3 weeks", "5 months" or "1½ years" for a number of days. */
export function duration(days: number): string {
  if (days < 14) return `${days} day${days === 1 ? '' : 's'}`
  if (days < 60) return `${Math.round(days / 7)} weeks`
  if (days < 548) return `${Math.round(days / 30.4)} months`
  const halves = Math.round(days / 182.6)
  return `${Math.floor(halves / 2)}${halves % 2 ? '½' : ''} years`
}

const seenKey = (id: number) => `fitness-journey-${id}`
/** How far a journey was when this device last showed it, so that the marker walks on from there. */
export const seen = {
  get(id: number): number | null {
    try {
      const saved = localStorage.getItem(seenKey(id))
      return saved === null ? null : Number(saved)
    } catch {
      return null // local storage is not available
    }
  },
  set(id: number, metres: number) {
    try {
      localStorage.setItem(seenKey(id), String(metres))
    } catch {
      // The marker starts at its place next time.
    }
  },
}
