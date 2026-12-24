import { building } from './buildings'
import { extents, flagExtent, type Extent } from './extents'
import { bigness, corners, flat, floorsOn, levelOn, random, range, rarityOf, shown, starsOn, type Find, type FindId, type Plan, type Rider, type Thing } from './island'
import { flowers, leafy, mountain, palm, pine, season } from './nature'
import { circle, ink, mix, Pen, rect } from './pen'
import { lighthouse, rainbow, ruin, ship, towerHeight, wonder } from './wonders'

const turn = Math.PI * 2
const { plant: plants, building: houses, find: wonders } = shown

export type Light = {
  /** 1 by day and 0 at night. */
  day: number
  south: boolean
}
export type View = {
  /** Pixels of the page. */
  width: number
  height: number
  /** 1 shows the whole island. */
  zoom: number
  /** Moves the picture, in units of the island. */
  x: number
  y: number
}
/** Something that can be tapped, where it is drawn. */
export type Spot = { of: Thing | Rider | { type: 'mountains'; day: number }; x: number; y: number; r: number }

/** How light it is at an hour from 0 to 24, on a day of the year. Close to the truth in the middle latitudes. */
export function daylight(day: number, hour: number, south: boolean): number {
  const summer = Math.cos(((day - 171) / 365) * turn) * (south ? -1 : 1)
  const half = 6.1 + 2.1 * summer
  const noon = 12.3 + 0.7 * Math.max(0, summer)
  return Math.min(1, Math.max(0, (half + 0.55 - Math.abs(hour - noon)) / 1.1))
}

/** Whether a time zone lies south of the equator, where January is summer. */
export const isSouth = (zone: string) =>
  /^(Australia|Antarctica)\/|^Pacific\/(Auckland|Chatham|Fiji|Tongatapu|Apia|Noumea|Port_Moresby|Efate|Tahiti|Rarotonga|Easter)$|^America\/(Argentina\/.+|Buenos_Aires|Sao_Paulo|Bahia|Fortaleza|Recife|Campo_Grande|Cuiaba|Porto_Velho|Rio_Branco|Araguaina|Maceio|Santiago|Punta_Arenas|Montevideo|Asuncion|La_Paz|Lima)$|^Africa\/(Johannesburg|Harare|Maputo|Lusaka|Windhoek|Gaborone|Maseru|Mbabane|Luanda|Lubumbashi|Blantyre|Dar_es_Salaam)$|^Indian\/(Antananarivo|Mauritius|Reunion|Mayotte|Comoro)$|^Asia\/(Jakarta|Makassar|Jayapura|Dili)$/.test(zone)

const smooth = (points: [number, number][]) => {
  const p = new Path2D()
  const last = points[points.length - 1]
  p.moveTo((last[0] + points[0][0]) / 2, (last[1] + points[0][1]) / 2)
  points.forEach((a, i) => {
    const b = points[(i + 1) % points.length]
    p.quadraticCurveTo(a[0], a[1], (a[0] + b[0]) / 2, (a[1] + b[1]) / 2)
  })
  p.closePath()
  return p
}

/** Peaks of the mountains: place, height, width, and the points between which they grow. */
const peaks = [
  { x: -0.06, y: 0.05, h: 118, w: 150, from: 0, to: 6000 },
  { x: 0.2, y: -0.02, h: 100, w: 140, from: 3000, to: 16_000 },
  { x: -0.25, y: -0.03, h: 128, w: 150, from: 9000, to: 30_000 },
  { x: 0.05, y: -0.12, h: 186, w: 190, from: 18_000, to: 52_000 },
  { x: 0.33, y: -0.1, h: 126, w: 150, from: 36_000, to: 80_000 },
]
const peak = (p: (typeof peaks)[number], points: number) => Math.min(1, Math.max(0, (points - p.from) / (p.to - p.from))) ** 0.5

/** Works out the picture after a day, and returns how to draw it. */
export function scene(plan: Plan, day: number, view: View, light: Light, colour: string) {
  const { island } = plan
  const size = plan.size(day)
  const { edge, beach } = plan.coast(day)
  const wide = Math.max(...edge)
  const k = bigness(size)
  const date = plan.date(Math.floor(day))
  const s = season(Math.max(0, day), light.south)
  const horizon = -(wide * flat * 1.05 + 30 * k)
  const above = -horizon + Math.max(100 * k, wide * 0.24)
  const below = wide * flat + 66 * k
  const fit = Math.min(view.width / (2 * (wide + 50 * k)), view.height / (above + below))
  const scale = fit * view.zoom
  // What is left over in height goes to the sea and the sky.
  const rest = view.height / fit - above - below
  const middle = { x: view.width / 2, y: (above + rest * 0.45) * fit }
  const ox = middle.x - view.x * scale
  const oy = view.height / 2 + (middle.y - view.height / 2) * view.zoom - view.y * scale
  const toPage = (x: number, y: number) => ({ x: ox + x * scale, y: oy + y * scale })
  const [left, right, top, bottom] = [-ox / scale, (view.width - ox) / scale, -oy / scale, (view.height - oy) / scale]

  const corner = (angle: number) => {
    const at = (((angle / turn) % 1) + 1) % 1 * corners
    const i = Math.floor(at) % corners
    return edge[i] + (edge[(i + 1) % corners] - edge[i]) * (at - Math.floor(at))
  }
  const ring = (away: (i: number) => number, down = 0) =>
    smooth(Array.from({ length: corners }, (_, i): [number, number] => {
      const [a, r] = [(i / corners) * turn, edge[i] + away(i)]
      return [Math.cos(a) * r, Math.sin(a) * r * flat + down]
    }))

  const rarity = (f: Find) => rarityOf(starsOn(f, date))

  // Buildings and finds are drawn a little smaller while one of them would cover another. That
  // happens when much is built in the first weeks, while the island is still small.
  const standing: { x: number; y: number; extent: Extent }[] = plan.things.flatMap((t) => {
    if (t.day > day || t.type === 'plant' || (t.type === 'find' && (t.find.id === 'rainbow' || t.find.id === 'balloon'))) return []
    const [extent, share] =
      t.type === 'building' ? [extents[t.building.look][Math.max(1, levelOn(t.building, date)) - 1], houses]
      : t.type === 'find' ? [extents[t.find.id as keyof typeof extents][rarity(t.find) - 1], wonders]
      : [flagExtent, houses]
    return [{ x: t.x * size, y: t.y * size * flat, extent: extent.map((v) => v * share) as unknown as Extent }]
  })
  /** Where the lighthouse of a streak stands, or its ruin. A short streak that is over leaves nothing. */
  const towerAt = (r: Extract<Rider, { type: 'tower' }>) => {
    const whole = r.tower.standing || day < r.end + 1
    if (r.day > day || (!whole && r.tower.days < 7)) return null
    const far = corner(r.angle) - 18 * k
    const floors = floorsOn(plan, r, day)
    return { x: Math.cos(r.angle) * far, y: Math.sin(r.angle) * far * flat, floors, whole }
  }
  const inland = standing.length
  for (const r of plan.riders) {
    const at = r.type === 'tower' && towerAt(r)
    if (at) standing.push({ x: at.x, y: at.y, extent: [17, 17, (at.whole ? towerHeight(at.floors) + 26 : 46) * houses, 6] })
  }
  let town = k
  standing.forEach((a, i) => {
    for (const b of standing.slice(0, Math.min(i, inland))) {
      const [l, r] = a.x < b.x ? [a, b] : [b, a]
      const [back, front] = a.y < b.y ? [a, b] : [b, a]
      town = Math.min(town, Math.max((r.x - l.x) / (l.extent[1] + r.extent[0]), (front.y - back.y) / (back.extent[3] + front.extent[2])))
    }
  })
  town = Math.max(town, k * 0.5)

  type Item = { y: number; draw: (p: Pen) => void; spot?: Spot }
  const items: Item[] = []
  const behind: Item[] = []
  const floating: (Item & { x: number })[] = []
  const birth = (from: number) => {
    const t = Math.min(1, Math.max(0, (day - from + 1) / 1.6))
    return t >= 1 ? 1 : 1 - (1 - t) ** 3 * Math.cos(t * 5)
  }

  const points = plan.strength(day)
  for (const [i, m] of peaks.entries()) {
    const share = peak(m, points)
    if (share <= 0) continue
    const [x, y] = [(range.x + m.x) * size, (range.y + m.y) * size * flat]
    const [h, w] = [(12 + m.h * share) * k, (48 + m.w * share) * k]
    items.push({
      y,
      draw: (p) => p.at(x, y, 1, () => mountain(p, h, w, random(island.seed + i)(), s)),
      spot: { of: { type: 'mountains', day: 0 }, x, y: y - h * 0.4, r: w * 0.3 },
    })
  }

  const drawPlant = (p: Pen, t: { sort: string; size: number; look: number }) => {
    if (t.sort === 'leafy') leafy(p, t.size, t.look, s)
    else if (t.sort === 'pine') pine(p, t.size, t.look, s)
    else if (t.sort === 'palm') palm(p, t.size, t.look, s)
    else flowers(p, t.look, s)
  }
  for (const t of plan.things) {
    if (t.day > day || (t.type === 'find' && (t.find.id === 'rainbow' || t.find.id === 'balloon'))) continue
    const [dx, dy] = t.type === 'plant' ? [t.dx * k, t.dy * k] : [0, 0]
    const [x, y] = [t.x * size + dx, (t.y * size + dy) * flat]
    const near = t.type === 'plant' ? k : town
    const grow = near * birth(t.day) * (t.type === 'plant' ? plants : t.type === 'building' ? houses : wonders)
    if (t.type === 'building') {
      const level = levelOn(t.building, date)
      items.push({ y, draw: (p) => p.at(x, y, grow, () => { p.shadow(60, 0, 1); building(p, t.building.look, level, colour) }), spot: { of: t, x, y: y - 13 * town, r: 19 * town } })
    } else if (t.type === 'plant') {
      items.push({ y, draw: (p) => p.at(x, y, grow, () => drawPlant(p, t), 0, t.look * 10 % 1 > 0.5), spot: { of: t, x, y: y - 5.5 * k, r: 6 * k } })
    } else if (t.type === 'flag') {
      items.push({ y, draw: (p) => p.at(x, y, town * houses, () => {
        p.shape(circle(0, 0, 6, 3), '#cfc4b8', 1.2)
        p.stroke('M0 0V-30', ink, 3)
        p.shape('M1.500 -30q8 -4 14 0t11 0v12q-6 3 -11 0t-14 0z', colour, 1.4)
      }) })
    } else {
      const id = t.find.id as Exclude<FindId, 'rainbow'>
      items.push({ y, draw: (p) => p.at(x, y, grow, () => wonder(p, id, rarity(t.find), colour)), spot: { of: t, x, y: y - 10 * town, r: 16 * town } })
    }
  }
  const lamps: { x: number; y: number }[] = []
  for (const r of plan.riders) {
    if (r.day > day) continue
    const grow = k * birth(r.day) * (r.type === 'plant' ? plants * 0.82 : r.type === 'tower' ? houses : wonders)
    if (r.type === 'tower') {
      const at = towerAt(r)
      if (!at) continue
      const { x, y, floors, whole } = at
      const h = towerHeight(floors) * town * houses
      if (whole) lamps.push({ x, y: y - h - 6.5 * town })
      items.push({
        y,
        draw: (p) => p.at(x, y, (grow / k) * town, () => (whole ? lighthouse(p, floors, colour) : ruin(p, floors, colour))),
        spot: { of: r, x, y: y - (whole ? h * 0.5 : 11 * town), r: (whole ? 14 + h * 0.12 : 13) * town },
      })
      continue
    }
    const far = corner(r.angle) + r.off * k
    const [x, y] = [Math.cos(r.angle) * far, Math.sin(r.angle) * far * flat]
    const spot = { of: r, x, y: y - 8 * k, r: (r.type === 'plant' ? 7 : 19) * k }
    if (r.type === 'plant') items.push({ y, draw: (p) => p.at(x, y, grow, () => drawPlant(p, r), 0, Math.cos(r.angle) < 0), spot })
    else {
      const draw = (p: Pen) => p.at(x, y, grow, () => (r.type === 'ship' ? ship(p, random(r.day + 3)()) : wonder(p, r.find.id as Exclude<FindId, 'rainbow'>, rarity(r.find), colour)), 0, Math.cos(r.angle) < 0 && r.type !== 'ship')
      if (r.off < 0) items.push({ y, draw, spot })
      else if (y < 0 || (r.type === 'find' && r.find.id === 'volcano')) behind.push({ y, draw, spot })
      else floating.push({ x, y, draw, spot })
    }
  }
  items.sort((a, b) => a.y - b.y)
  behind.sort((a, b) => a.y - b.y)
  floating.sort((a, b) => a.y - b.y)
  const has = (id: FindId) => plan.things.find((t) => t.type === 'find' && t.find.id === id && t.day <= day) as Extract<Thing, { type: 'find' }> | undefined
  const balloon = has('balloon')
  const arc = has('rainbow')
  const inAir = { x: wide * 0.66, y: horizon - 6 }

  const spots = [...behind, ...items, ...floating].flatMap((i) => (i.spot ? [i.spot] : []))
  if (balloon) spots.push({ of: balloon, x: inAir.x, y: inAir.y - 40 * k, r: 34 * k })

  const setUp = (g: CanvasRenderingContext2D, ratio: number) => g.setTransform(scale * ratio, 0, 0, scale * ratio, ox * ratio, oy * ratio)
  const dusk = Math.max(0, 1 - Math.abs(light.day - 0.5) * 2)

  function paint(g: CanvasRenderingContext2D, ratio: number) {
    setUp(g, ratio)
    const p = new Pen(g, light.day, s.snow, 1.9)
    const seeded = random(island.seed)
    const [w, h] = [right - left, bottom - top]

    const sky = g.createLinearGradient(0, Math.min(top, horizon - 200), 0, horizon)
    sky.addColorStop(0, mix(p.tone('#6cc3ee'), '#5a4a9a', dusk * 0.5))
    sky.addColorStop(1, mix(p.tone(s.snow > 0.5 ? '#e3f0f7' : '#d8f1fa'), '#ffb27a', dusk * 0.85))
    g.fillStyle = sky
    g.fillRect(left, top, w, h)
    const over = horizon - top
    if (light.day < 0.4) {
      g.fillStyle = `rgb(255 250 220 / ${0.9 * (1 - light.day / 0.4)})`
      for (let i = 0; i < 90; i++) {
        const [x, y, r] = [left + seeded() * w, horizon - 6 - seeded() * Math.max(0, horizon - top), (0.7 + seeded() * 1.3) * k]
        g.beginPath()
        g.arc(x, y, r, 0, 7)
        g.fill()
      }
    }
    if (over > 0) {
      const at = { x: -wide * 0.82, y: horizon - Math.min(over * 0.55, wide * 0.42) }
      if (light.day > 0.3) {
        p.glow(at.x, at.y, 74 * k, '#fff0a8', 0.75)
        g.fillStyle = mix('#ffe066', '#ff9b5c', dusk)
        g.strokeStyle = ink
        g.lineWidth = 0
        g.beginPath()
        g.arc(at.x, at.y, 21 * k, 0, 7)
        g.fill()
      } else {
        p.glow(at.x, at.y, 70 * k, '#dfe6ff', 0.4)
        p.at(at.x, at.y, k, () => p.bright('M6 -19A20 20 0 1 0 19 8A16 16 0 0 1 6 -19z', '#fff7d6'))
      }
      if (arc && light.day > 0.3) p.at(-wide * 0.1, horizon + 8, 1, () => rainbow(p, Math.max(60, Math.min(wide * 0.62, over * 0.9)), rarity(arc.find)))
      // Far islands, so that the sea has an end.
      for (const [x, r] of [[-wide * 1.25, 90], [wide * 1.45, 120], [wide * 2.4, 80], [-wide * 2.3, 130]])
        p.fill(`M${x - r * k} ${horizon + 1}q${r * 0.5 * k} ${-26 * k} ${r * k} ${-12 * k}t${r * k} ${12 * k}z`, mix('#8fbccb', '#d8f1fa', 0.35))
    }
    const water = g.createLinearGradient(0, horizon, 0, Math.max(bottom, wide * flat + 100))
    water.addColorStop(0, mix(p.tone('#8fd8ea'), '#ff9fa0', dusk * 0.7))
    water.addColorStop(0.35, mix(p.tone('#45b4d8'), '#8a7fc8', dusk * 0.45))
    water.addColorStop(1, p.tone('#2b87bd'))
    g.fillStyle = water
    g.fillRect(left, horizon, w, bottom - horizon)

    for (const i of behind) i.draw(p)

    if (island.state === 'waiting') shallows(p)
    else {
      p.fill(ring(() => 34 * k), '#5fc6e0')
      p.fill(ring(() => 17 * k), '#8adfe9')
      p.stroke(ring(() => 7 * k), '#ffffff', 3 * k)
      const sand = [['#f6dfa2', '#e6c57f'], ['#f9e9c4', '#e9d09b'], ['#f3cfa6', '#dfb082']][Math.floor(random(island.seed + 5)() * 3)]
      const shore = ring(() => 0)
      p.shape(shore, mix(sand[0], '#f4f7f8', s.snow * 0.45), 1.9 * k)
      p.stroke(ring((i) => -beach[i] * 0.45), mix(sand[1], '#f4f7f8', s.snow * 0.45), 1.6 * k)
      // Exercises lift the land out of the sea.
      const lift = (5 + 11 * Math.min(1, points / 30_000)) * k
      const inner = (i: number) => -beach[i]
      p.stroke(ring(inner, lift), ink, 3.8 * k)
      p.fill(ring(inner, lift), mix('#b07a4e', '#8d8499', Math.min(0.8, points / 25_000)))
      p.stroke(ring(inner, lift * 0.55), mix('#8f5f3d', '#75697f', Math.min(0.8, points / 25_000)), 1.6 * k)
      const meadow = ring(inner)
      p.shape(meadow, s.grass, 1.9 * k)
      g.save()
      g.clip(meadow)
      for (let i = 0; i < 16; i++) {
        const [a, d, r] = [seeded() * turn, Math.sqrt(seeded()) * wide * 0.95, (0.08 + seeded() * 0.13) * wide]
        p.fill(circle(Math.cos(a) * d, Math.sin(a) * d * flat, r * 1.5, r * 0.62), s.meadow)
      }
      road(p)
      paths(p)
      g.fillStyle = p.tone(mix(s.grass, ink, 0.32))
      for (let i = 0; i < 70; i++) {
        const [a, d] = [seeded() * turn, Math.sqrt(seeded()) * wide * 0.92]
        const [x, y] = [Math.cos(a) * d, Math.sin(a) * d * flat]
        p.stroke(`M${x - 2 * k} ${y}l${-1.4 * k} ${-4 * k}M${x} ${y}v${-5 * k}M${x + 2 * k} ${y}l${1.4 * k} ${-4 * k}`, mix(s.grass, '#2f6b45', 0.45), 1.1 * k)
      }
      g.restore()
      p.stroke(meadow, ink, 1.6 * k)
      for (const i of items) i.draw(p)
    }
  }

  /** Before the first day: something stirs below the water, and there is a message in a bottle. */
  function shallows(p: Pen) {
    const under = (away: number) => ring((i) => edge[i] * away)
    p.fill(under(0.1), '#3fa9cf')
    p.fill(under(-0.2), '#55bcd8')
    p.fill(under(-0.5), '#79d0de')
  }
  function bottle(p: Pen, time: number) {
    p.at(-4, 16 + Math.sin(time * 1.2) * 2.5, 1.5, () => {
      p.shape('M-24 -7Q-26 -7 -26 0T-24 7H6Q12 6 14 3H24V-3H14Q12 -6 6 -7z', '#bfe8d8')
      p.shape(rect(-17, -4, 18, 8), '#fff4dc', 1.2)
      p.stroke('M-13 -1h10M-13 2h7', '#a86f45', 1.1)
      p.shape(rect(23, -4, 6, 8), '#b87a45', 1.2)
      p.fill('M-22 -5h22v2h-22z', '#e9fbf4')
    }, -0.32 + Math.sin(time * 0.9) * 0.06)
    p.stroke(`M-52 34q8 -6 16 0t16 0t16 0t16 0t16 0`, '#ffffff', 2.6)
  }

  /** Runs build a road along the coast. After 300 km it goes all the way round. */
  function road(p: Pen) {
    const km = plan.running(day) / 1000
    if (km < 1) return
    const share = Math.min(1, km / 300)
    const from = plan.angle(0)
    const line = new Path2D()
    const inner = edge.map((r, i) => r - beach[i] - 9 * k)
    // Wide curves: a road does not follow every bay, but it never leaves the land.
    const bend = inner.map((_, i) => {
      const around = Array.from({ length: 13 }, (_, j) => inner[(i + j - 6 + corners) % corners])
      return Math.min(inner[i], around.reduce((a, b) => a + b) / 13)
    })
    const count = Math.max(6, Math.round(corners * share))
    for (let j = 0; j <= count; j++) {
      const a = from + (j / count) * share * turn
      const at = (((a / turn) % 1) + 1) * corners
      const i = Math.floor(at)
      const r = bend[i % corners] + (bend[(i + 1) % corners] - bend[i % corners]) * (at - i)
      line.lineTo(Math.cos(a) * r, Math.sin(a) * r * flat)
    }
    p.stroke(line, ink, 6.6 * k)
    p.stroke(line, '#7d7689', 4.8 * k)
    p.g.setLineDash([4 * k, 5 * k])
    p.stroke(line, '#fff6d8', 0.9 * k)
    p.g.setLineDash([])
  }

  /** Footpaths from the flag to every building. */
  function paths(p: Pen) {
    const flag = plan.things[0]
    const line = new Path2D()
    for (const t of plan.things) {
      if (t.type !== 'building' || t.day > day) continue
      const [x0, y0, x1, y1] = [flag.x * size, flag.y * size * flat, t.x * size, t.y * size * flat + 3 * k]
      line.moveTo(x0, y0)
      line.quadraticCurveTo((x0 + x1) / 2 + (y1 - y0) * 0.35, (y0 + y1) / 2 + Math.abs(x1 - x0) * 0.12, x1, y1)
    }
    p.stroke(line, mix(s.grass, '#8a5a3c', 0.55), 4.6 * k)
    p.stroke(line, mix('#ecd3a0', '#f4f7f8', s.snow * 0.5), 3.2 * k)
  }

  /** What moves is drawn on its own, over the picture. */
  function alive(g: CanvasRenderingContext2D, ratio: number, time: number) {
    setUp(g, ratio)
    const p = new Pen(g, light.day, s.snow, 1.9)
    const seeded = random(island.seed + 9)
    // Waves, only where there is water.
    for (let i = 0; i < 46; i++) {
      const [u, v, phase, long] = [seeded(), seeded(), seeded() * turn, (7 + seeded() * 9) * k]
      const x = (u - 0.5) * wide * 5 + Math.sin(time * 0.25 + phase) * 9 * k
      const y = horizon + 14 * k + v * (wide * flat * 2 + 190 * k)
      const inside = island.state !== 'waiting' && Math.hypot(x, y / flat) < corner(Math.atan2(y / flat, x)) + 44 * k
      const show = 0.35 + 0.4 * Math.sin(time * 0.6 + phase)
      if (inside || show <= 0) continue
      g.globalAlpha = show
      p.stroke(`M${x - long} ${y}q${long / 2} ${-3.500 * k} ${long} 0t${long} 0`, '#ffffff', 1.8 * k)
    }
    g.globalAlpha = 1
    if (island.state === 'waiting') bottle(p, time)
    for (const [i, f] of floating.entries()) {
      g.save()
      g.translate(0, Math.sin(time * 1.1 + i * 2) * 1.8 * k)
      f.draw(p)
      g.restore()
    }
    if (balloon) p.at(inAir.x + Math.sin(time * 0.12) * 14 * k, inAir.y + Math.sin(time * 0.4) * 3 * k, k * 0.95, () => wonder(p, 'balloon', rarity(balloon.find), colour))
    const smoke = (x: number, y: number, r: number, c: string) => {
      for (let i = 0; i < 4; i++) {
        const t = (time * 0.16 + i / 4) % 1
        g.globalAlpha = (1 - t) * 0.6
        p.fill(circle(x + Math.sin(t * 5 + i) * 3 * k + t * 12 * k, y - t * 34 * k, (r + t * r * 1.6) * k), c)
      }
      g.globalAlpha = 1
    }
    for (const t of plan.things)
      if (t.type === 'building' && t.day <= day && t.building.look === 'forge' && levelOn(t.building, date) >= 2) {
        const l = levelOn(t.building, date)
        smoke((t.x * size) + ((30 + l * 4) * 0.16 + 6) * houses * town, t.y * size * flat - (38 + l * 5) * houses * town, 3, '#e6e0ea')
      }
    for (const r of plan.riders)
      if (r.type === 'find' && r.find.id === 'volcano' && r.day <= day) {
        const far = corner(r.angle) + r.off * k
        smoke(Math.cos(r.angle) * far, Math.sin(r.angle) * far * flat - [0, 34, 56, 63, 104][rarity(r.find)] * wonders * k, 5, '#cfc3cf')
      }
    // The lamp of the lighthouse goes round.
    if (light.day < 0.35)
      for (const l of lamps) {
        const across = Math.cos(time * 0.5)
        const long = (150 + 20 * Math.min(12, island.towers.length)) * k * (0.35 + 0.65 * Math.abs(across))
        const beam = g.createLinearGradient(l.x, 0, l.x + long * Math.sign(across), 0)
        beam.addColorStop(0, 'rgb(255 240 170 / 0.75)')
        beam.addColorStop(1, 'rgb(255 240 170 / 0)')
        g.fillStyle = beam
        g.beginPath()
        g.moveTo(l.x, l.y - 2 * k)
        g.lineTo(l.x + long * Math.sign(across), l.y - 24 * k)
        g.lineTo(l.x + long * Math.sign(across), l.y + 24 * k)
        g.lineTo(l.x, l.y + 2 * k)
        g.fill()
      }
    const white = mix('#ffffff', '#ffc9a3', dusk * 0.7)
    for (let i = 0; i < 5; i++) {
      const [u, high, big] = [seeded(), seeded(), (0.7 + seeded() * 0.7) * k]
      const across = wide * 5.5
      const x = ((((u + time * 0.0022 * (1 + high)) % 1) + 1) % 1 - 0.5) * across
      const y = horizon - (34 + high * 90) * k
      g.globalAlpha = 0.9
      p.at(x, y, big, () => p.fill('M-34 8Q-46 6 -42 -4Q-38 -12 -26 -9Q-22 -24 -6 -21Q8 -28 16 -14Q30 -18 34 -6Q46 -4 42 6Q40 9 34 8z', white))
      g.globalAlpha = 1
    }
    if (light.day > 0.4)
      for (let i = 0; i < 3; i++) {
        const t = time * 0.12 + i * 0.35
        const [x, y] = [Math.sin(t) * wide * 0.8 + i * 12 * k, horizon - 6 * k + Math.cos(t * 1.7) * 14 * k - i * 9 * k]
        const wing = Math.sin(time * 5 + i) * 2.5
        p.at(x, y, k, () => p.stroke(`M-7 ${-wing}Q-3 -4 0 0Q3 -4 7 ${-wing}`, ink, 1.8))
      }
    if (s.snow > 0.6) {
      g.fillStyle = 'rgb(255 255 255 / 0.85)'
      for (let i = 0; i < 70; i++) {
        const [u, v, r, speed] = [seeded(), seeded(), 0.8 + seeded() * 1.3, 0.03 + seeded() * 0.03]
        const y = top + ((v + time * speed) % 1) * (bottom - top)
        const x = left + ((u + Math.sin(time * 0.3 + i) * 0.012 + 1) % 1) * (right - left)
        g.beginPath()
        g.arc(x, y, (r * k) / view.zoom ** 0.5, 0, 7)
        g.fill()
      }
    }
  }

  /** The view with another zoom that keeps the point at (px, py) where it is. */
  function zoomed(zoom: number, px: number, py: number): View {
    const next = fit * zoom
    const [x, y] = [(px - ox) / scale, (py - oy) / scale]
    return within({ ...view, zoom, x: (middle.x - px) / next + x, y: (view.height / 2 + (middle.y - view.height / 2) * zoom - py) / next + y })
  }
  /** Keeps the picture from being moved out of its frame. */
  function within(v: View): View {
    const [w, h] = [(v.width / 2 / fit) * (1 - 1 / v.zoom), (v.height / 2 / fit) * (1 - 1 / v.zoom)]
    return { ...v, x: Math.min(w, Math.max(-w, v.x)), y: Math.min(h, Math.max(-h, v.y)) }
  }

  return { spots, scale, toPage, zoomed, within, paint, alive, size, k, town }
}
export type Drawn = ReturnType<typeof scene>
