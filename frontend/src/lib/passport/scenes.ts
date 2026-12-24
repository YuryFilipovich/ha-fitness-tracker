/**
 * The pictures on the postcards. Each is a landscape of its own kind, not a portrait of
 * the place, so that every route can have them. The name of the place decides the light
 * and the details: two towns by a river look alike, but never the same.
 *
 * The words are also asked from an AI assistant and checked in
 * backend/internal/journey/milestones.go; keep both lists the same.
 */
export const scenes = {
  mountains: 'Mountains',
  hills: 'Hills',
  fields: 'Fields',
  vineyard: 'Vineyard',
  forest: 'Forest',
  lake: 'Lake',
  river: 'River',
  sea: 'Sea',
  harbour: 'Harbour',
  oldtown: 'Old town',
  city: 'Big city',
  castle: 'Castle',
  church: 'Church',
  ruins: 'Ancient ruins',
  desert: 'Desert',
  steppe: 'Steppe',
  temple: 'Temple',
  mosque: 'Mosque',
} as const
export type Scene = keyof typeof scenes
export const isScene = (word: string | undefined): word is Scene => !!word && Object.hasOwn(scenes, word)

export const WIDTH = 600
export const HEIGHT = 400

export type Random = () => number
/** The same numbers for the same text, everywhere and always. */
export function random(text: string): Random {
  let a = 2166136261
  for (const c of text) a = Math.imul(a ^ c.codePointAt(0)!, 16777619)
  return () => {
    a = (a + 0x6d2b79f5) | 0
    let t = Math.imul(a ^ (a >>> 15), 1 | a)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

type Light = {
  sky: [string, string, string]
  sun: string
  /** Land from the horizon to the front. */
  land: [string, string, string, string]
  rock: [string, string]
  snow: string
  water: [string, string]
  walls: string[]
  roofs: string[]
  dark: string
  window: string
  night?: boolean
}
const lights: Light[] = [
  {
    sky: ['#3f9fc4', '#9fd6d8', '#fdeec4'], sun: '#fff6d6', land: ['#8fc0ae', '#5fa27f', '#3c8062', '#205546'], rock: ['#6e93a8', '#4d7189'], snow: '#f8fbf6',
    water: ['#2f8fae', '#a9dfdc'], walls: ['#f7e3bd', '#f0c48a', '#e9a27c', '#f5efe0', '#d9d3b8'], roofs: ['#c8502f', '#a83d2c', '#d9713a'], dark: '#1c3b41', window: '#36606b',
  },
  {
    sky: ['#e98b73', '#f8bd8d', '#fff0cd'], sun: '#fffbe6', land: ['#d99a86', '#a97b7a', '#6f6a6c', '#3c4a52'], rock: ['#b77d80', '#8d6275'], snow: '#fff2e2',
    water: ['#c9807a', '#ffd9ac'], walls: ['#ffe6c4', '#f3b88f', '#d98973', '#fbeedc', '#e7cfae'], roofs: ['#93413f', '#74384a', '#b45a45'], dark: '#33323f', window: '#5e4a5c',
  },
  {
    sky: ['#3d3470', '#d8596a', '#ffbe64'], sun: '#ffe7a3', land: ['#a4517a', '#6f3f72', '#46305e', '#261f42'], rock: ['#8c4a78', '#5c3868'], snow: '#ffd3ac',
    water: ['#6b3b74', '#ffac66'], walls: ['#f2a977', '#d9776a', '#b3566a', '#ffc98d', '#c4697b'], roofs: ['#4b2650', '#6a2d50', '#3a2148'], dark: '#201838', window: '#ffe08a',
  },
  {
    sky: ['#0e1a40', '#27407a', '#6f86b0'], sun: '#fdf6d3', land: ['#3c5a86', '#29466f', '#1b3355', '#0e1f38'], rock: ['#466391', '#304b78'], snow: '#d5e2f3',
    water: ['#1c3a68', '#8fa9cf'], walls: ['#5a6d96', '#4a5b86', '#6b7aa0', '#3f5079', '#7785a6'], roofs: ['#1d2c50', '#253560', '#182444'], dark: '#0a1429', window: '#ffd977', night: true,
  },
]

const f = (v: number) => String(Math.round(v * 10) / 10)
const area = (d: string, colour: string, more = '') => `<path d="${d}" fill="${colour}"${more}/>`
const line = (d: string, colour: string, width: number, more = '') => `<path d="${d}" fill="none" stroke="${colour}" stroke-width="${width}" stroke-linecap="round"${more}/>`
const box = (x: number, y: number, w: number, h: number, colour: string, more = '') => `<rect x="${f(x)}" y="${f(y)}" width="${f(w)}" height="${f(h)}" fill="${colour}"${more}/>`
const dot = (x: number, y: number, r: number, colour: string, more = '') => `<circle cx="${f(x)}" cy="${f(y)}" r="${f(r)}" fill="${colour}"${more}/>`
const shape = (...p: number[]) => {
  let d = ''
  for (let i = 0; i < p.length; i += 2) d += `${i ? 'L' : 'M'}${f(p[i])} ${f(p[i + 1])}`
  return d + 'z'
}
const faint = (share: number) => ` opacity="${share}"`
const count = (n: number) => Array.from({ length: n }, (_, i) => i)

/** What draws with one light and one row of chance. */
function brush(p: Light, r: Random) {
  const between = (a: number, b: number) => a + (b - a) * r()
  const pick = <T,>(list: readonly T[]) => list[Math.floor(r() * list.length)]

  /** Soft land across the whole card. */
  const ground = (y: number, wave: number, colour: string) => {
    const n = 3
    const ys = count(n + 1).map(() => y + between(-wave, wave))
    let d = `M0 ${f(ys[0])}`
    for (const i of count(n)) {
      const [a, b] = [(i * WIDTH) / n, ((i + 1) * WIDTH) / n]
      d += `C${f(a + 80)} ${f(ys[i])} ${f(b - 80)} ${f(ys[i + 1])} ${f(b)} ${f(ys[i + 1])}`
    }
    return area(`${d}V${HEIGHT}H0z`, colour)
  }
  const peak = (x: number, base: number, w: number, h: number, colour: string, shade: string, snow = true) => {
    const top = base - h
    const lean = between(-0.08, 0.08) * w
    const cx = x + lean
    const cap = 0.34
    const [lx, rx] = [cx + (x - w / 2 - cx) * cap, cx + (x + w / 2 - cx) * cap]
    const cy = top + h * cap
    return (
      area(shape(x - w / 2, base, cx, top, x + w / 2, base), colour) +
      area(shape(cx, top, x + w / 2, base, cx + w * 0.06, base, cx - w * 0.05, top + h * 0.55, cx + w * 0.05, top + h * 0.3), shade) +
      (snow
        ? area(shape(cx, top, rx, cy, cx + (rx - cx) * 0.55, cy - h * 0.06, cx + (rx - cx) * 0.2, cy + h * 0.07, cx + (lx - cx) * 0.25, cy - h * 0.05, cx + (lx - cx) * 0.6, cy + h * 0.06, lx, cy), p.snow)
        : '')
    )
  }
  const fir = (x: number, base: number, h: number, colour: string) => {
    const w = h * 0.42
    return area(
      count(3).map((i) => {
        const [top, low, half] = [base - h + i * h * 0.24, base - h + (i + 1.75) * h * 0.24, (w / 2) * (0.5 + i * 0.25)]
        return shape(x, top, x + half, low, x - half, low)
      }).join('') + shape(x - h * 0.03, base - h * 0.12, x + h * 0.03, base - h * 0.12, x + h * 0.03, base + 2, x - h * 0.03, base + 2),
      colour,
    )
  }
  const tree = (x: number, base: number, h: number, colour: string) =>
    box(x - h * 0.05, base - h * 0.45, h * 0.1, h * 0.47, p.dark) +
    area(`M${f(x - h * 0.3)} ${f(base - h * 0.45)}a${f(h * 0.22)} ${f(h * 0.22)} 0 0 1 ${f(h * 0.08)} -${f(h * 0.32)}a${f(h * 0.24)} ${f(h * 0.24)} 0 0 1 ${f(h * 0.44)} 0a${f(h * 0.22)} ${f(h * 0.22)} 0 0 1 ${f(h * 0.08)} ${f(h * 0.32)}z`, colour)
  const cypress = (x: number, base: number, h: number, colour = p.land[3]) =>
    area(`M${f(x)} ${f(base - h)}C${f(x + h * 0.16)} ${f(base - h * 0.5)} ${f(x + h * 0.13)} ${f(base)} ${f(x)} ${f(base)}C${f(x - h * 0.13)} ${f(base)} ${f(x - h * 0.16)} ${f(base - h * 0.5)} ${f(x)} ${f(base - h)}z`, colour)

  const window = (x: number, y: number, w: number, h: number) =>
    p.night && r() < 0.35 ? box(x, y, w, h, p.dark) : box(x, y, w, h, p.window)
  const windows = (x: number, y: number, w: number, h: number, across: number, down: number, size = 0.5) => {
    const [cw, ch] = [w / across, h / down]
    return count(down).flatMap((j) => count(across).map((i) => window(x + cw * (i + (1 - size) / 2), y + ch * (j + 0.22), cw * size, ch * 0.56))).join('')
  }
  /** A house seen from its side: the wall, a slanted roof and a chimney. */
  const cottage = (x: number, base: number, w: number, wall = pick(p.walls), roof = pick(p.roofs)) => {
    const [h, top] = [w * 0.42, w * 0.38]
    return (
      box(x + w * 0.68, base - h - top * 1.05, w * 0.09, top * 0.7, roof) +
      box(x, base - h, w, h, wall) +
      area(shape(x - w * 0.07, base - h, x + w * 0.16, base - h - top, x + w * 0.84, base - h - top, x + w * 1.07, base - h), roof) +
      windows(x + w * 0.06, base - h * 0.95, w * 0.5, h * 0.9, 2, 1, 0.45) +
      box(x + w * 0.68, base - h * 0.68, w * 0.15, h * 0.68, p.dark)
    )
  }
  /** A narrow town house with its gable to the street. */
  const gable = (x: number, base: number, w: number, h: number, wall = pick(p.walls)) => {
    const y = base - h
    const roof = pick(p.roofs)
    const kind = Math.floor(r() * 3)
    const s = w / 6
    const top =
      kind === 0
        ? area(shape(x - 2, y, x + w / 2, y - w * 0.75, x + w + 2, y), roof) + area(shape(x + w * 0.14, y, x + w / 2, y - w * 0.52, x + w * 0.86, y), wall)
        : kind === 1
          ? area(shape(x, y, x, y - s, x + s, y - s, x + s, y - 2.2 * s, x + 2 * s, y - 2.2 * s, x + 2 * s, y - 3.6 * s, x + 4 * s, y - 3.6 * s, x + 4 * s, y - 2.2 * s, x + 5 * s, y - 2.2 * s, x + 5 * s, y - s, x + w, y - s, x + w, y), wall)
          : area(`M${f(x)} ${f(y + 1)}C${f(x + w * 0.05)} ${f(y - w * 0.32)} ${f(x + w * 0.3)} ${f(y - w * 0.18)} ${f(x + w * 0.3)} ${f(y - w * 0.5)}A${f(w * 0.2)} ${f(w * 0.2)} 0 0 1 ${f(x + w * 0.7)} ${f(y - w * 0.5)}C${f(x + w * 0.7)} ${f(y - w * 0.18)} ${f(x + w * 0.95)} ${f(y - w * 0.32)} ${f(x + w)} ${f(y + 1)}z`, wall)
    const floors = Math.max(2, Math.round(h / 34))
    return (
      box(x, y, w, h, wall) + top + dot(x + w / 2, y - w * 0.16, w * 0.07, p.window) +
      windows(x + w * 0.08, y + h * 0.04, w * 0.84, (h * 0.96 * (floors - 1)) / floors, 3, floors - 1, 0.46) +
      box(x + w * 0.38, base - 24, w * 0.24, 24, p.dark) + window(x + w * 0.1, base - 22, w * 0.18, 12) + window(x + w * 0.72, base - 22, w * 0.18, 12) +
      box(x + w - 3, y, 3, h, p.dark, faint(0.14))
    )
  }
  const row = (from: number, to: number, base: number, low: number, high: number) => {
    let out = ''
    let last = ''
    for (let x = from; x < to; ) {
      const w = between(42, 58)
      let wall = pick(p.walls)
      if (wall === last) wall = p.walls[(p.walls.indexOf(wall) + 1) % p.walls.length]
      out += gable(x, base, w, between(low, high), (last = wall))
      x += w
    }
    return out
  }
  /** A tower with a pointed roof. */
  const tower = (x: number, base: number, w: number, h: number, spire: number, wall: string, roof: string) =>
    box(x, base - h, w, h, wall) + box(x + w * 0.62, base - h, w * 0.38, h, p.dark, faint(0.16)) +
    box(x - w * 0.08, base - h - 5, w * 1.16, 6, wall) +
    area(shape(x - w * 0.12, base - h - 4, x + w / 2, base - h - spire, x + w * 1.12, base - h - 4), roof) +
    area(`M${f(x + w * 0.36)} ${f(base - h * 0.72)}v-${f(h * 0.1)}a${f(w * 0.14)} ${f(w * 0.14)} 0 0 1 ${f(w * 0.28)} 0v${f(h * 0.1)}z`, p.window)
  const battlement = (x: number, base: number, w: number, h: number, wall: string) => {
    const n = Math.max(3, Math.round(w / 14)) | 1
    return box(x, base - h, w, h, wall) + count(n).map((i) => (i % 2 ? '' : box(x + (w / n) * i, base - h - 8, w / n, 9, wall))).join('')
  }
  const flag = (x: number, y: number) => line(`M${f(x)} ${f(y)}v-22`, p.dark, 2) + area(shape(x, y - 22, x + 20, y - 17, x, y - 11), p.roofs[0])

  const water = (y: number) =>
    box(0, y, WIDTH, HEIGHT - y, p.water[0]) +
    count(26).map(() => {
      const t = r()
      const w = 10 + t * 46
      return line(`M${f(between(-20, WIDTH))} ${f(y + 5 + t * (HEIGHT - y - 8))}h${f(w)}`, p.water[1], 1 + t * 2, faint(0.55))
    }).join('')
  const sail = (x: number, y: number, s: number, colour = p.snow) =>
    area(shape(x + 2 * s, y - 34 * s, x + 2 * s, y - 5 * s, x + 20 * s, y - 5 * s), colour) + area(shape(x - s, y - 29 * s, x - s, y - 5 * s, x - 14 * s, y - 5 * s), p.roofs[2]) +
    area(shape(x - 18 * s, y - 3 * s, x + 22 * s, y - 3 * s, x + 14 * s, y + 5 * s, x - 12 * s, y + 5 * s), p.dark)
  const birds = (x: number, y: number) =>
    count(3).map((i) => line(`M${f(x + i * 26)} ${f(y + between(-10, 10))}q5 -7 9 0q4 -7 9 0`, p.night ? p.water[1] : p.dark, 2, faint(0.7))).join('')
  const clouds = () =>
    count(3).map(() => {
      const [x, y, s] = [between(20, 520), between(40, 130), between(0.7, 1.3)]
      return area(`M${f(x)} ${f(y)}h${f(90 * s)}a${f(11 * s)} ${f(11 * s)} 0 0 0 0 -${f(20 * s)}a${f(20 * s)} ${f(20 * s)} 0 0 0 -${f(36 * s)} -${f(10 * s)}a${f(15 * s)} ${f(15 * s)} 0 0 0 -${f(28 * s)} ${f(10 * s)}h-${f(26 * s)}a${f(10 * s)} ${f(10 * s)} 0 0 0 0 ${f(20 * s)}z`, '#fff', faint(p.night ? 0.1 : 0.42))
    }).join('')

  return { between, pick, ground, peak, fir, tree, cypress, window, windows, cottage, gable, row, tower, battlement, flag, water, sail, birds, clouds }
}
type Brush = ReturnType<typeof brush>

const range = (b: Brush, p: Light, base: number, high: number) =>
  [90, 520, 300].map((x, i) => b.peak(x + b.between(-30, 30), base, b.between(260, 340), high * (i === 2 ? 1 : b.between(0.65, 0.85)), p.rock[0], p.rock[1])).join('')

const painters: Record<Scene, (b: Brush, p: Light) => string> = {
  mountains: (b, p) =>
    range(b, p, 292, 210) + b.ground(272, 14, p.land[0]) + b.ground(300, 12, p.land[1]) +
    count(13).map((i) => b.fir(i * 48 + b.between(-14, 14), 316 + b.between(-6, 10), b.between(34, 58), p.land[2])).join('') +
    b.ground(330, 8, p.land[2]) + b.cottage(b.between(340, 420), 352, 84) +
    [18, 62, 108, 540, 584].map((x) => b.fir(x, 398, b.between(96, 140), p.land[3])).join('') + b.ground(384, 6, p.land[3]),

  hills: (b, p) => {
    const x = b.between(230, 330)
    return (
      b.ground(236, 24, p.land[0]) + b.ground(272, 18, p.land[1]) +
      count(9).map((i) => b.tree(i * 70 + b.between(-10, 30), 290 + b.between(-6, 8), b.between(20, 32), p.land[2])).join('') +
      b.tower(x + 34, 318, 24, 74, 52, p.walls[3], p.roofs[0]) +
      [-96, -44, 66, 120].map((d) => b.cottage(x + d, 318 + b.between(-3, 5), b.between(44, 56))).join('') +
      b.ground(328, 9, p.land[2]) + area('M250 400C290 372 330 362 322 326L334 326C352 364 330 376 330 400z', p.walls[0], faint(0.75)) +
      b.tree(66, 384, 104, p.land[3]) + b.tree(546, 390, 88, p.land[3]) + b.ground(388, 5, p.land[3])
    )
  },

  fields: (b, p) => {
    const x = b.between(380, 450)
    const blades = count(4).map((i) => `<g transform="rotate(${f(20 + i * 90)} ${f(x)} 188)">${box(x - 2, 188, 4, 76, p.dark)}${box(x + 2, 200, 13, 62, p.snow, faint(0.9))}</g>`).join('')
    const stripes = count(9).map((i) => area(shape(300 + (i - 4) * 16, 286, 300 + (i - 4) * 16 + 8, 286, 300 + (i - 4) * 150 + 74, 400, 300 + (i - 4) * 150, 400), i % 2 ? p.walls[1] : p.land[3], faint(i % 2 ? 0.8 : 0.35))).join('')
    return (
      b.ground(262, 8, p.land[0]) + count(12).map((i) => b.tree(i * 54 + b.between(-10, 10), 278, b.between(16, 28), p.land[1])).join('') +
      box(0, 276, WIDTH, 124, p.land[1]) + stripes +
      area(shape(x - 26, 306, x - 16, 190, x + 16, 190, x + 26, 306), p.walls[3]) + area(shape(x + 4, 190, x + 16, 190, x + 26, 306, x + 8, 306), p.dark, faint(0.15)) +
      area(`M${f(x - 20)} 191a20 20 0 0 1 40 0z`, p.roofs[0]) + box(x - 7, 280, 14, 26, p.dark) + b.window(x - 5, 226, 10, 14) + blades + dot(x, 188, 5, p.dark) +
      b.cottage(110, 304, 74) + b.tree(84, 306, 58, p.land[2]) + b.tree(212, 304, 44, p.land[2])
    )
  },

  vineyard: (b, p) => {
    const rows = count(9).map((i) => {
      const t = i / 8
      return line(`M${f(-30 + t * 300)} ${f(400)}Q${f(170 + t * 190)} ${f(330 - t * 8)} ${f(270 + t * 260)} ${f(300 - t * 6)}`, i % 2 ? p.land[2] : p.land[3], 11 - t * 4, ` stroke-dasharray="1 ${f(14 - t * 4)}"`)
    }).join('')
    return (
      b.ground(222, 26, p.land[0]) + b.ground(262, 16, p.land[1]) +
      b.cottage(148, 268, 96, p.walls[1], p.roofs[2]) + b.tower(132, 268, 26, 62, 20, p.walls[0], p.roofs[2]) +
      [96, 112, 256, 274, 292].map((x) => b.cypress(x, 272, b.between(54, 76), p.land[3])).join('') +
      area('M0 300C160 262 420 330 600 274V400H0z', p.land[1]) + area('M0 330C200 280 420 320 600 280V400H0z', p.walls[1], faint(0.5)) + rows +
      [520, 548].map((x) => b.cypress(x, 306, b.between(84, 110))).join('')
    )
  },

  forest: (b, p) =>
    [0, 1, 2].map((layer) => {
      const base = 286 + layer * 40
      const w = 30 + layer * 14
      return count(Math.ceil(660 / w)).map((i) => {
        const x = i * w + b.between(-8, 8)
        // A clearing in the middle lets the light in.
        const clear = Math.abs(x - 300) / 300
        return layer && clear < 0.2 * layer ? '' : b.fir(x, base, b.between(70, 100) * (0.75 + layer * 0.35) * (0.72 + clear * 0.5), p.land[layer])
      }).join('') + b.ground(base - 3, 3, p.land[layer]) + (layer < 2 ? box(0, base - 54, WIDTH, 52, p.sky[2], faint(0.16)) : '')
    }).join('') +
    area('M262 400C290 372 316 366 296 336C288 324 296 316 302 310L310 311C306 320 306 326 316 336C346 366 344 376 352 400z', p.walls[0], faint(0.7)) +
    [22, 78, 524, 580].map((x) => b.fir(x, 402, b.between(190, 250), p.land[3])).join(''),

  lake: (b, p) =>
    range(b, p, 264, 170) + b.ground(252, 8, p.land[1]) + count(16).map((i) => b.fir(i * 40 + b.between(-8, 8), 264, b.between(18, 34), p.land[2])).join('') +
    b.water(264) + `<g transform="matrix(1 0 0 -0.45 0 384)" opacity="0.22">${b.peak(300, 264, 320, 170, p.rock[1], p.rock[1], false)}</g>` +
    b.sail(b.between(350, 450), 312, 1.3) + b.cottage(66, 274, 62) +
    area('M0 400V352C70 344 150 362 190 400z', p.land[3]) + line('M150 366h96M168 366v22M206 366v18M240 366v16', p.dark, 5) +
    count(9).map((i) => line(`M${f(14 + i * 13)} 372q${f(b.between(-6, 6))} -24 ${f(b.between(-8, 8))} -${f(b.between(34, 58))}`, p.land[2], 3)).join('') + b.fir(40, 384, 120, p.land[3]),

  river: (b, p) => {
    const arches = count(4).map((i) => `M${f(66 + i * 122)} 334v-18a50 44 0 0 1 100 0v18z`).join('')
    return (
      b.ground(226, 14, p.land[0]) + b.row(20, 250, 292, 40, 70) + b.tower(252, 292, 34, 118, 66, p.walls[3], p.roofs[0]) + b.row(292, 590, 292, 38, 72) +
      count(8).map((i) => b.tree(i * 86 + b.between(-14, 14), 297, b.between(22, 34), p.land[2])).join('') + box(0, 290, WIDTH, 8, p.land[3]) +
      b.water(296) + `<path d="M0 262C180 244 420 244 600 262V338H0z${arches}" fill="${p.walls[0]}" fill-rule="evenodd"/>` +
      `<path d="${arches}" fill="none" stroke="${p.dark}" stroke-opacity="0.35" stroke-width="5"/>` + line('M0 262C180 244 420 244 600 262', p.roofs[1], 7) +
      b.sail(b.between(250, 330), 376, 0.95) + area('M0 400V370C60 362 120 376 150 400z', p.land[3])
    )
  },

  sea: (b, p) => {
    const x = 116
    return (
      b.water(252) + b.sail(b.between(300, 350), 274, 0.7) + b.sail(b.between(430, 520), 300, 1.15) + b.birds(b.between(230, 330), 130) +
      area('M0 400V214C60 206 130 212 176 224C204 236 196 262 218 286C236 310 220 334 250 360L262 400z', p.land[2]) +
      area('M176 224C204 236 196 262 218 286C236 310 220 334 250 360L262 400H190C200 350 170 330 178 296C182 268 160 250 176 224z', p.walls[4], faint(0.55)) +
      area(shape(x - 20, 218, x - 13, 96, x + 13, 96, x + 20, 218), p.snow) + [118, 158, 198].map((y, i) => area(shape(x - 14.5 - i * 2.2, y, x + 14.5 + i * 2.2, y, x + 15.6 + i * 2.2, y + 19, x - 15.6 - i * 2.2, y + 19), p.roofs[0])).join('') +
      box(x - 18, 91, 36, 6, p.dark) + box(x - 10, 70, 20, 21, p.night ? p.window : '#ffe9a6') + area(shape(x - 14, 71, x, 54, x + 14, 71), p.roofs[0]) +
      (p.night ? area(shape(x + 10, 76, 600, 20, 600, 130, x + 10, 86), p.window, faint(0.22)) : '') + b.cottage(24, 220, 58) +
      area('M190 400C330 352 460 366 600 338V400z', p.walls[0]) + line('M214 392C340 348 460 360 600 332', p.snow, 5, faint(0.8))
    )
  },

  harbour: (b, p) => {
    const boat = (x: number, y: number, s: number, hull: string) =>
      line(`M${f(x)} ${f(y)}v-${f(52 * s)}M${f(x)} ${f(y - 48 * s)}l${f(28 * s)} ${f(42 * s)}`, p.dark, 2.5) + box(x - 20 * s, y - 14 * s, 20 * s, 14 * s, p.snow) + b.window(x - 16 * s, y - 11 * s, 11 * s, 6 * s) +
      area(shape(x - 36 * s, y, x + 38 * s, y, x + 26 * s, y + 15 * s, x - 28 * s, y + 15 * s), hull) + line(`M${f(x - 35 * s)} ${f(y + 1)}h${f(71 * s)}`, p.snow, 2)
    const x = b.between(385, 430)
    return (
      b.row(-10, x - 14, 290, 74, 118) +
      // An old wooden crane of the port, as once stood in every trading town.
      box(x, 178, 74, 112, p.walls[2]) + area(shape(x - 6, 180, x + 14, 84, x + 58, 84, x + 80, 180), p.roofs[1]) + area(shape(x + 8, 112, x - 40, 126, x - 40, 138, x + 4, 136), p.roofs[1]) + line(`M${f(x - 34)} 136v72`, p.dark, 2) +
      box(x + 20, 232, 34, 58, p.dark) + b.window(x + 28, 120, 16, 16) + b.window(x + 12, 196, 12, 16) + b.window(x + 50, 196, 12, 16) +
      b.row(x + 78, 610, 290, 70, 104) + box(0, 288, WIDTH, 16, p.land[3]) + b.water(302) + b.birds(b.between(90, 220), 96) +
      boat(b.between(110, 150), 330, 0.9, p.roofs[0]) + boat(b.between(290, 340), 356, 1.25, p.land[2]) + boat(b.between(490, 520), 336, 0.95, p.roofs[2])
    )
  },

  oldtown: (b, p) => {
    const x = b.between(250, 300)
    const wall = p.walls[2]
    return (
      b.row(-20, 640, 306, 84, 110) + box(0, 180, WIDTH, 126, p.sky[2], faint(0.25)) +
      box(x - 40, 218, 148, 114, p.walls[1]) + area(shape(x - 48, 220, x - 26, 176, x + 94, 176, x + 116, 220), p.roofs[0]) + b.windows(x - 34, 226, 136, 66, 7, 2) +
      count(5).map((i) => area(`M${f(x - 32 + i * 28)} 332v-18a10 10 0 0 1 20 0v18z`, p.dark)).join('') +
      b.tower(x + 14, 332, 40, 214, 74, wall, p.roofs[1]) + dot(x + 34, 146, 13, p.snow) + line(`M${f(x + 34)} 146v-8M${f(x + 34)} 146l5 3`, p.dark, 2.5) + b.flag(x + 34, 48) +
      b.row(-16, x - 70, 336, 92, 132) + b.row(x + 134, 620, 336, 92, 132) +
      box(0, 332, WIDTH, 68, p.walls[4]) + count(5).map((i) => line(`M0 ${f(342 + i * 13)}h600`, p.dark, 1.5, ` stroke-dasharray="${8 + i * 5} 5" opacity="0.22"`)).join('') +
      [70, 512].map((lx) => line(`M${lx} 378v-66`, p.dark, 4) + area(shape(lx - 8, 312, lx + 8, 312, lx + 5, 294, lx - 5, 294), p.night ? p.window : p.snow) + area(shape(lx - 9, 294, lx, 286, lx + 9, 294), p.dark)).join('') +
      b.birds(b.between(60, 140), 100)
    )
  },

  city: (b, p) => {
    const block = (x: number, base: number, w: number, h: number, wall: string, lit: boolean) => {
      const kind = Math.floor(b.between(0, 4))
      const y = base - h
      const roof = kind === 0 ? area(shape(x, y + 1, x + w, y - w * 0.5, x + w, y + 1), wall) : kind === 1 ? box(x + w * 0.2, y - 14, w * 0.6, 15, wall) + line(`M${f(x + w / 2)} ${f(y - 14)}v-30`, wall, 3) : kind === 2 ? area(`M${f(x)} ${f(y + 1)}a${f(w / 2)} ${f(w * 0.4)} 0 0 1 ${f(w)} 0z`, wall) : ''
      return box(x, y, w, h, wall) + roof + (lit ? b.windows(x + 4, y + 6, w - 8, h - 10, Math.max(2, Math.round(w / 13)), Math.round(h / 17), 0.56) + box(x + w * 0.8, y, w * 0.2, h, p.dark, faint(0.12)) : '')
    }
    const line1 = count(15).map((i) => block(i * 42 - 10, 310, b.between(34, 46), b.between(90, 190) * (1.15 - Math.abs(i - 7) / 14), p.land[0], false)).join('')
    const line2 = count(10).map((i) => block(i * 62 - 14, 326, b.between(44, 58), b.between(70, 170) * (1.2 - Math.abs(i - 4.5) / 9), b.pick(p.walls), true)).join('')
    return (
      line1 + line2 + box(0, 322, WIDTH, 12, p.land[3]) + count(11).map((i) => b.tree(i * 58 + b.between(0, 18), 332, b.between(22, 36), p.land[2])).join('') +
      b.water(332) + count(10).map((i) => box(i * 62, 336, 30, b.between(20, 50), b.pick(p.walls), faint(0.2))).join('') +
      area('M0 356C180 330 420 330 600 356V366C420 341 180 341 0 366z', p.roofs[0]) + [100, 200, 300, 400, 500].map((x) => line(`M${x} ${f(350 - 10 * Math.sin((x / 600) * Math.PI))}v40`, p.dark, 6)).join('')
    )
  },

  castle: (b, p) => {
    const [w1, w2] = [p.walls[2], p.walls[1]]
    return (
      b.ground(244, 18, p.land[0]) + b.ground(276, 10, p.land[1]) + area('M60 340C130 300 160 270 220 262H420C470 268 490 300 560 340z', p.land[2]) +
      b.tower(292, 268, 44, 158, 60, w2, p.roofs[0]) + b.flag(314, 52) + b.battlement(208, 270, 214, 66, w1) + b.windows(262, 220, 116, 26, 6, 1, 0.34) +
      b.tower(192, 274, 36, 112, 52, w2, p.roofs[1]) + b.tower(402, 274, 36, 104, 50, w2, p.roofs[1]) + b.tower(238, 268, 22, 92, 38, w1, p.roofs[0]) + b.tower(362, 268, 22, 86, 38, w1, p.roofs[0]) +
      area('M296 272v-26a18 18 0 0 1 36 0v26z', p.dark) + area('M302 272C300 300 270 306 262 340H330C322 310 330 296 326 272z', p.walls[0], faint(0.8)) +
      [150, 172, 462, 486, 96, 520].map((x) => b.tree(x, 316 + b.between(-8, 10), b.between(34, 50), p.land[3])).join('') +
      b.water(336) + `<g transform="matrix(1 0 0 -0.4 0 446)" opacity="0.18">${box(200, 200, 230, 80, p.dark)}${box(292, 110, 44, 100, p.dark)}${box(192, 160, 36, 60, p.dark)}${box(402, 160, 36, 60, p.dark)}</g>` +
      b.sail(b.between(90, 150), 372, 0.8) + area('M420 400C460 372 540 364 600 366V400z', p.land[3])
    )
  },

  church: (b, p) => {
    const [x, wall] = [300, p.walls[3]]
    const side = (tx: number) =>
      b.tower(tx, 330, 46, 176, 92, wall, p.roofs[1]) + [0, 1].map((i) => area(`M${f(tx + 15)} ${f(300 - i * 56)}v-24a8 8 0 0 1 16 0v24z`, p.window)).join('') + line(`M${f(tx + 23)} 62v-22M${f(tx + 17)} 48h12`, p.dark, 2.5)
    return (
      b.ground(262, 14, p.land[0]) + b.row(-10, 190, 316, 44, 66) + b.row(412, 610, 316, 44, 66) +
      box(x - 44, 200, 88, 130, wall) + area(shape(x - 50, 202, x, 138, x + 50, 202), p.roofs[0]) + area(shape(x - 34, 202, x, 158, x + 34, 202), wall) +
      dot(x, 220, 20, p.window) + count(8).map((i) => `<path d="M${x} 220v-19" stroke="${wall}" stroke-width="2.5" transform="rotate(${i * 45} ${x} 220)"/>`).join('') + dot(x, 220, 5, wall) +
      side(x - 90) + side(x + 44) + area(`M${x - 24} 332v-40a24 30 0 0 1 48 0v40z`, p.roofs[1]) + area(`M${x - 16} 332v-36a16 22 0 0 1 32 0v36z`, p.dark) +
      box(0, 330, WIDTH, 70, p.walls[4]) + area(shape(262, 332, 338, 332, 420, 400, 180, 400), p.walls[0]) + [344, 358, 376].map((y, i) => line(`M${246 - i * 22} ${y}h${108 + i * 44}`, p.dark, 2, faint(0.2))).join('') +
      b.tree(110, 356, 92, p.land[2]) + b.tree(494, 358, 98, p.land[2]) + b.tree(40, 376, 110, p.land[3]) + b.tree(566, 378, 106, p.land[3]) + b.birds(b.between(60, 110), 110)
    )
  },

  ruins: (b, p) => {
    const column = (x: number, h: number, whole: boolean) =>
      area(shape(x - 11, 330, x - 9, 330 - h, x + 9, 330 - h, x + 11, 330), p.walls[0]) + [-4, 2].map((d) => line(`M${f(x + d)} 326v-${f(h - 8)}`, p.dark, 1.5, faint(0.22))).join('') + box(x + 4, 330 - h, 6, h, p.dark, faint(0.12)) +
      box(x - 15, 326, 30, 8, p.walls[3]) + (whole ? box(x - 14, 324 - h, 28, 8, p.walls[3]) : area(shape(x - 9, 331 - h, x - 4, 322 - h, x + 2, 330 - h, x + 9, 326 - h, x + 9, 332 - h), p.walls[0]))
    const arches = count(8).map((i) => `M${f(i * 78 + 10)} 292v-34a26 28 0 0 1 52 0v34z`).join('')
    return (
      b.ground(226, 18, p.land[0]) + `<path d="M0 204H600V296H0z${arches}" fill="${p.walls[1]}" fill-rule="evenodd" opacity="0.9"/>` + `<path d="${count(16).map((i) => `M${f(i * 39 + 4)} 200v-12a13 13 0 0 1 26 0v12zM0 170h0`).join('')}M0 168H600V206H0z" fill="${p.walls[1]}" fill-rule="evenodd" opacity="0.9"/>` +
      b.ground(292, 6, p.land[1]) + [150, 208, 266, 324].map((x) => column(x, 150, true)).join('') + column(400, 96, false) + column(456, 60, false) +
      box(130, 160, 214, 15, p.walls[3]) + area(shape(124, 160, 237, 114, 350, 160), p.walls[0]) + area(shape(158, 154, 237, 124, 316, 154), p.walls[4]) +
      box(112, 334, 262, 10, p.walls[3]) + box(100, 344, 286, 10, p.walls[0]) + b.ground(352, 5, p.land[2]) +
      box(500, 338, 44, 18, p.walls[0], ' transform="rotate(-9 520 346)"') + [50, 72, 566].map((x) => b.cypress(x, 366, b.between(110, 150))).join('') + b.ground(386, 5, p.land[3])
    )
  },

  desert: (b, p) => {
    const mesa = (x: number, base: number, w: number, h: number) =>
      area(shape(x, base, x + w * 0.16, base - h * 0.45, x + w * 0.2, base - h, x + w * 0.74, base - h, x + w * 0.8, base - h * 0.45, x + w, base), p.roofs[2]) +
      area(shape(x + w * 0.56, base - h, x + w * 0.74, base - h, x + w * 0.8, base - h * 0.45, x + w, base, x + w * 0.62, base, x + w * 0.6, base - h * 0.45), p.roofs[1], faint(0.75)) +
      line(`M${f(x + w * 0.19)} ${f(base - h * 0.72)}H${f(x + w * 0.76)}`, p.walls[1], 4, faint(0.6))
    const cactus = (x: number, base: number, h: number) =>
      line(`M${f(x)} ${f(base)}v-${f(h)}`, p.land[3], h * 0.17) + line(`M${f(x)} ${f(base - h * 0.4)}h-${f(h * 0.24)}v-${f(h * 0.28)}M${f(x)} ${f(base - h * 0.3)}h${f(h * 0.24)}v-${f(h * 0.34)}`, p.land[3], h * 0.12, ' stroke-linejoin="round"')
    return (
      b.ground(262, 6, p.rock[0]) + mesa(b.between(20, 60), 296, 190, 130) + mesa(b.between(400, 430), 292, 170, 104) + mesa(b.between(250, 290), 288, 84, 88) +
      b.ground(290, 5, p.walls[2]) + b.ground(322, 7, p.walls[1]) +
      area(shape(294, 292, 306, 292, 440, 400, 150, 400), p.dark) + count(5).map((i) => { const y = 300 + i * i * 5 + i * 4; return area(shape(299.5 - i * 0.8, y, 300.5 + i * 0.8, y, 301 + i * 1.4, y + 5 + i * 3, 299 - i * 1.4, y + 5 + i * 3), p.walls[0]) }).join('') +
      cactus(94, 372, 92) + cactus(512, 360, 74) + cactus(222, 330, 30) + b.birds(b.between(230, 330), 110)
    )
  },

  steppe: (b, p) => {
    const yurt = (x: number, base: number, s: number) =>
      box(x - 42 * s, base - 34 * s, 84 * s, 34 * s, p.walls[3]) + area(`M${f(x - 48 * s)} ${f(base - 33 * s)}Q${f(x - 16 * s)} ${f(base - 60 * s)} ${f(x - 8 * s)} ${f(base - 66 * s)}H${f(x + 8 * s)}Q${f(x + 16 * s)} ${f(base - 60 * s)} ${f(x + 48 * s)} ${f(base - 33 * s)}z`, p.walls[0]) +
      box(x - 42 * s, base - 25 * s, 84 * s, 5 * s, p.roofs[0]) + box(x - 9 * s, base - 28 * s, 18 * s, 28 * s, p.roofs[1]) + box(x + 24 * s, base - 34 * s, 18 * s, 34 * s, p.dark, faint(0.12)) + line(`M${f(x + 5 * s)} ${f(base - 65 * s)}v-${f(12 * s)}`, p.dark, 3 * s)
    const horse = (x: number, y: number, s: number, way: number) =>
      `<g transform="translate(${f(x)} ${f(y)}) scale(${f(s * way)} ${f(s)})">${area('M-16 -16C-8 -20 6 -18 12 -18L20 -32L23 -33L32 -25L30 -21L24 -23L17 -8L16 0H13L11 -9H-9L-11 0H-14L-15 -9C-20 -12 -19 -4 -23 -2C-22 -10 -22 -15 -16 -16z', p.dark)}</g>`
    return (
      range(b, p, 256, 120) + b.ground(250, 5, p.land[0]) + b.ground(278, 7, p.walls[1]) + b.ground(312, 7, p.land[1]) +
      yurt(b.between(150, 190), 324, 0.9) + yurt(b.between(290, 330), 316, 0.62) + yurt(b.between(430, 470), 340, 1.25) +
      horse(70, 350, 1.2, 1) + horse(270, 352, 1.35, -1) + horse(230, 346, 1.1, 1) + b.birds(b.between(200, 300), 90) + b.ground(368, 7, p.land[2]) +
      count(26).map(() => line(`M${f(b.between(0, 600))} 400q${f(b.between(-6, 6))} -12 ${f(b.between(-8, 8))} -${f(b.between(14, 30))}`, p.land[3], 2.5)).join('')
    )
  },

  temple: (b, p) => {
    const x = b.between(410, 440)
    const levels = count(4).map((i) => {
      const [w, y] = [100 - i * 14, 312 - i * 46]
      return box(x - w * 0.3, y - 34, w * 0.6, 36, p.walls[3]) + box(x - w * 0.3, y - 34, 4, 36, p.roofs[0]) + box(x + w * 0.3 - 4, y - 34, 4, 36, p.roofs[0]) + b.window(x - 7, y - 24, 14, 22) +
        area(`M${f(x - w * 0.72)} ${f(y - 30)}Q${f(x - w * 0.4)} ${f(y - 36)} ${f(x - w * 0.26)} ${f(y - 50)}H${f(x + w * 0.26)}Q${f(x + w * 0.4)} ${f(y - 36)} ${f(x + w * 0.72)} ${f(y - 30)}L${f(x + w * 0.62)} ${f(y - 26)}H${f(x - w * 0.62)}z`, p.roofs[1])
    }).join('')
    const blossom = p.night ? '#8d7fb0' : '#f6b3b8'
    return (
      area('M20 300C130 250 172 150 214 118H262C304 150 340 250 460 300z', p.rock[0]) + area('M214 118H262C276 128 288 148 300 170L282 162L268 178L250 160L236 182L216 162L196 178L182 168C192 146 204 126 214 118z', p.snow) +
      b.ground(276, 9, p.land[0]) + b.ground(300, 6, p.land[1]) + line(`M${f(x)} 128v-46`, p.dark, 4) + [90, 100, 110].map((y) => line(`M${f(x - 7)} ${y}h14`, p.dark, 3)).join('') + levels + b.ground(320, 5, p.land[2]) +
      b.water(346) + [96, 184].map((g) => box(g, 246, 12, 126, p.roofs[0])).join('') + box(82, 268, 128, 10, p.roofs[0]) + area('M64 232Q146 246 228 232L224 248Q146 258 68 248z', p.roofs[0]) + area('M60 226Q146 242 232 226L229 234Q146 249 63 234z', p.dark) +
      line('M600 210C560 200 530 170 480 168M560 192C546 170 540 150 512 136', p.dark, 6) +
      count(34).map(() => dot(b.between(462, 606), b.between(118, 214), b.between(7, 15), blossom, faint(0.92))).join('') + count(9).map(() => dot(b.between(300, 560), b.between(230, 390), 2.6, blossom)).join('')
    )
  },

  mosque: (b, p) => {
    const [x, wall, dome] = [300, p.walls[3], p.night ? '#4f7fa8' : '#3f8f9a']
    const cap = (cx: number, base: number, w: number) =>
      area(`M${f(cx - w / 2)} ${f(base)}C${f(cx - w * 0.6)} ${f(base - w * 0.42)} ${f(cx - w * 0.2)} ${f(base - w * 0.56)} ${f(cx)} ${f(base - w * 0.78)}C${f(cx + w * 0.2)} ${f(base - w * 0.56)} ${f(cx + w * 0.6)} ${f(base - w * 0.42)} ${f(cx + w / 2)} ${f(base)}z`, dome) +
      area(`M${f(cx + w * 0.12)} ${f(base)}C${f(cx + w * 0.3)} ${f(base - w * 0.34)} ${f(cx + w * 0.12)} ${f(base - w * 0.6)} ${f(cx)} ${f(base - w * 0.78)}C${f(cx + w * 0.2)} ${f(base - w * 0.56)} ${f(cx + w * 0.6)} ${f(base - w * 0.42)} ${f(cx + w / 2)} ${f(base)}z`, p.dark, faint(0.18)) + line(`M${f(cx)} ${f(base - w * 0.76)}v-14`, p.walls[1], 3)
    const minaret = (mx: number, h: number) =>
      box(mx - 7, 332 - h, 14, h, wall) + box(mx + 2, 332 - h, 5, h, p.dark, faint(0.14)) + [0.42, 0.72].map((t) => box(mx - 12, 332 - h * t, 24, 7, p.walls[1])).join('') + area(shape(mx - 9, 333 - h, mx, 296 - h, mx + 9, 333 - h), dome)
    const door = (dx: number, w: number, h: number, colour: string) => area(`M${f(dx - w / 2)} 332v-${f(h * 0.62)}Q${f(dx - w / 2)} ${f(332 - h * 0.85)} ${f(dx)} ${f(332 - h)}Q${f(dx + w / 2)} ${f(332 - h * 0.85)} ${f(dx + w / 2)} ${f(332 - h * 0.62)}v${f(h * 0.62)}z`, colour)
    return (
      b.ground(256, 18, p.land[0]) + count(12).map((i) => box(i * 52 - 6, 300 - b.between(16, 40), 50, 50, b.pick(p.walls), faint(0.75))).join('') + b.ground(306, 5, p.land[1]) +
      minaret(142, 210) + minaret(458, 210) + minaret(206, 168) + minaret(394, 168) + box(x - 62, 196, 124, 60, wall) + count(7).map((i) => area(`M${f(x - 54 + i * 16)} 214v-7a5 5 0 0 1 10 0v7z`, p.window)).join('') + cap(x, 198, 132) +
      cap(222, 260, 58) + cap(378, 260, 58) + box(166, 256, 268, 76, wall) + box(166, 256, 268, 7, p.walls[1]) + box(x - 38, 226, 76, 106, p.walls[1]) + door(x, 56, 90, dome) + door(x, 38, 66, p.dark) +
      [190, 230, 370, 410].map((dx) => door(dx, 26, 50, p.window)).join('') + box(0, 330, WIDTH, 70, p.walls[0]) + area(shape(276, 336, 324, 336, 372, 400, 228, 400), p.water[0]) + count(4).map((i) => line(`M${264 - i * 7} ${352 + i * 13}h${f(40 + i * 12)}`, p.water[1], 2, faint(0.6))).join('') +
      [84, 112, 488, 516].map((t) => b.cypress(t, 352, b.between(80, 104))).join('')
    )
  },
}

/** The picture as the inside of an SVG of 600 by 400. `id` keeps the names in it apart on a page with several. */
export function paint(scene: Scene, name: string, id: string): string {
  const r = random(name)
  const night = r()
  // Three of four postcards show the day in one of its lights.
  const p = lights[night < 0.4 ? 0 : night < 0.62 ? 1 : night < 0.85 ? 2 : 3]
  const b = brush(p, r)
  const x = b.between(120, 480)
  const y = b.between(70, 130)
  const stars = p.night ? count(60).map(() => dot(b.between(0, 600), b.between(0, 210), b.between(0.6, 1.9), '#fff', faint(0.85))).join('') : ''
  return (
    `<defs><linearGradient id="${id}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${p.sky[0]}"/><stop offset="0.42" stop-color="${p.sky[1]}"/><stop offset="0.75" stop-color="${p.sky[2]}"/></linearGradient></defs>` +
    box(0, 0, WIDTH, HEIGHT, `url(#${id})`) + stars + dot(x, y, p.night ? 40 : 70, p.sun, faint(0.18)) + dot(x, y, p.night ? 24 : 36, p.sun) + (p.night ? dot(x + 10, y - 6, 20, p.sky[0], faint(0.35)) : '') +
    b.clouds() + painters[scene](b, p)
  )
}
