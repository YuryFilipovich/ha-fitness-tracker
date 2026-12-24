import { Pen } from './pen'

/** Left, right, up and down from the point where something stands. */
export type Extent = [number, number, number, number]

/** Works out how far a drawing reaches, without a screen. Light and shadows do not count. Only the tests need it. */
export function extentOf(draw: (p: Pen) => void): Extent {
  let m = [1, 0, 0, 1, 0, 0]
  const kept: number[][] = []
  const box = [0, 0, 0, 0]
  const add = (x: number, y: number, w: number) => {
    const [px, py] = [m[0] * x + m[2] * y + m[4], m[1] * x + m[3] * y + m[5]]
    const r = w * Math.hypot(m[0], m[1])
    box[0] = Math.max(box[0], r - px)
    box[1] = Math.max(box[1], px + r)
    box[2] = Math.max(box[2], r - py)
    box[3] = Math.max(box[3], py + r)
  }
  const times = ([a, b, c, d, e, f]: number[]) =>
    (m = [m[0] * a + m[2] * b, m[1] * a + m[3] * b, m[0] * c + m[2] * d, m[1] * c + m[3] * d, m[0] * e + m[2] * f + m[4], m[1] * e + m[3] * f + m[5]])
  const g = {
    lineWidth: 0,
    save: () => kept.push(m),
    restore: () => (m = kept.pop()!),
    translate: (x: number, y: number) => times([1, 0, 0, 1, x, y]),
    scale: (x: number, y: number) => times([x, 0, 0, y, 0, 0]),
    rotate: (a: number) => times([Math.cos(a), Math.sin(a), -Math.sin(a), Math.cos(a), 0, 0]),
    fill: (d?: { d: string }) => d && walk(d.d, (x, y) => add(x, y, 0)),
    stroke: (d?: { d: string }) => d && walk(d.d, (x, y) => add(x, y, g.lineWidth / 2)),
    beginPath() {}, ellipse() {}, fillRect() {}, createRadialGradient: () => ({ addColorStop() {} }),
  }
  const before = globalThis.Path2D
  globalThis.Path2D = class { constructor(readonly d: string) {} } as unknown as typeof Path2D
  try {
    draw(new Pen(g as unknown as CanvasRenderingContext2D, 1, 0, 1.9))
  } finally {
    globalThis.Path2D = before
  }
  return box as Extent
}

/** Goes along a path in small steps. */
function walk(d: string, at: (x: number, y: number) => void) {
  let [x, y, sx, sy, cx, cy] = [0, 0, 0, 0, 0, 0]
  let before = ''
  const curve = (points: number[]) => {
    for (let i = 1; i <= 12; i++) {
      let list = [x, y, ...points]
      const t = i / 12
      while (list.length > 2) list = list.slice(2).map((v, j) => list[j] + (v - list[j]) * t)
      at(list[0], list[1])
    }
    ;[cx, cy, x, y] = points.slice(-4)
  }
  for (const [, letter, rest] of d.matchAll(/([a-df-z])([^a-df-z]*)/gi)) {
    const n = (rest.match(/-?(\d+\.?\d*|\.\d+)(e-?\d+)?/g) ?? []).map(Number)
    const kind = letter.toUpperCase()
    const own = letter !== kind
    const size = { M: 2, L: 2, H: 1, V: 1, Q: 4, T: 2, C: 6, S: 4, A: 7, Z: 0 }[kind]!
    if (kind === 'Z') [x, y] = [sx, sy]
    for (let i = 0; size && i < n.length; i += size) {
      const [ox, oy] = own ? [x, y] : [0, 0]
      const v = n.slice(i, i + size).map((c, j) => c + (kind === 'A' ? 0 : j % 2 ? oy : ox))
      const mirrored = (after: string) => (after.includes(before) ? [2 * x - cx, 2 * y - cy] : [x, y])
      if (kind === 'M' || kind === 'L') {
        ;[x, y] = v
        if (kind === 'M' && i === 0) [sx, sy] = v
      } else if (kind === 'H') x = n[i] + ox
      else if (kind === 'V') y = n[i] + oy
      else if (kind === 'Q' || kind === 'C') curve(v)
      else if (kind === 'T') curve([...mirrored('QT'), ...v])
      else if (kind === 'S') curve([...mirrored('CS'), ...v])
      else if (kind === 'A') {
        // All arcs here are close to half an ellipse, so its middle lies between the ends.
        const [ex, ey] = [v[5] + ox, v[6] + oy]
        const [mx, my] = [(x + ex) / 2, (y + ey) / 2]
        const up = (v[4] === 1) === ex > x ? -1 : 1
        for (let a = 0; a <= 12; a++) at(mx + v[0] * Math.cos((a / 12) * Math.PI), my + up * v[1] * Math.sin((a / 12) * Math.PI))
        ;[x, y] = [ex, ey]
      }
      at(x, y)
      before = kind
    }
  }
}
