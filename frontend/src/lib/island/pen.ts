/** The dark outline that makes everything look drawn. */
export const ink = '#3a2b45'

const known = new Map<string, Path2D>()
const path = (d: string | Path2D) => {
  if (typeof d !== 'string') return d
  let p = known.get(d)
  if (!p) known.set(d, (p = new Path2D(d)))
  return p
}

const channels = (hex: string) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16))
export function mix(a: string, b: string, share: number): string {
  const [x, y] = [channels(a), channels(b)]
  return '#' + x.map((v, i) => Math.round(v + (y[i] - v) * share).toString(16).padStart(2, '0')).join('')
}

/** Draws with outlines, in the light of the hour. Lengths are in the units of the island. */
export class Pen {
  private lit = new Map<string, string>()
  constructor(
    readonly g: CanvasRenderingContext2D,
    /** 1 at noon, 0 at night. */
    readonly light: number,
    /** From 0 to 1. */
    readonly snow = 0,
    readonly line = 2.2,
  ) {
    g.lineCap = g.lineJoin = 'round'
  }

  get night() {
    return this.light < 0.35
  }

  /** A colour as it looks at this hour. */
  tone(colour: string): string {
    let c = this.lit.get(colour)
    if (!c) {
      const [r, g, b] = channels(colour)
      const dark = [r * 0.36 + 8, g * 0.42 + 14, b * 0.56 + 38]
      c = '#' + [r, g, b].map((v, i) => Math.round(Math.min(255, dark[i] + (v - dark[i]) * this.light)).toString(16).padStart(2, '0')).join('')
      this.lit.set(colour, c)
    }
    return c
  }

  at(x: number, y: number, scale: number, draw: () => void, turn = 0, flip = false) {
    const { g } = this
    g.save()
    g.translate(x, y)
    if (turn) g.rotate(turn)
    g.scale(flip ? -scale : scale, scale)
    draw()
    g.restore()
  }

  fill(d: string | Path2D, colour: string) {
    this.g.fillStyle = this.tone(colour)
    this.g.fill(path(d))
  }
  stroke(d: string | Path2D, colour = ink, width = this.line) {
    this.g.strokeStyle = this.tone(colour)
    this.g.lineWidth = width
    this.g.stroke(path(d))
  }
  /** A filled shape with an outline. */
  shape(d: string | Path2D, colour: string, width = this.line) {
    this.stroke(d, ink, width * 2)
    this.fill(d, colour)
  }

  /** Several shapes that share one outline, such as the crown of a tree. */
  union(list: string[], colour: string, width = this.line) {
    for (const d of list) this.stroke(d, ink, width * 2)
    for (const d of list) this.fill(d, colour)
  }

  /** Light that does not get darker at night. */
  glow(x: number, y: number, r: number, colour: string, strength = 0.6) {
    const { g } = this
    const light = g.createRadialGradient(x, y, 0, x, y, r)
    const [red, green, blue] = channels(colour)
    light.addColorStop(0, `rgb(${red} ${green} ${blue} / ${strength})`)
    light.addColorStop(1, `rgb(${red} ${green} ${blue} / 0)`)
    g.fillStyle = light
    g.fillRect(x - r, y - r, r * 2, r * 2)
  }
  bright(d: string, colour: string) {
    this.g.fillStyle = colour
    this.g.fill(path(d))
  }

  /** A window: dark glass by day, warm light at night. */
  window(x: number, y: number, w: number, h: number, round = true) {
    const d = round ? arch(x, y, w, h) : rect(x, y, w, h)
    if (this.night) {
      this.glow(x + w / 2, y + h / 2, w * 2.4, '#ffc34d', 0.5)
      this.stroke(d, ink, this.line)
      this.bright(d, '#ffd76a')
    } else {
      this.stroke(d, ink, this.line)
      this.fill(d, '#5b6b8c')
    }
  }
  shadow(w: number, x = 0, y = 0) {
    const { g } = this
    g.fillStyle = 'rgb(35 25 60 / 0.2)'
    g.beginPath()
    g.ellipse(x + w * 0.12, y, w * 0.62, w * 0.2, 0, 0, 7)
    g.fill()
  }
}

const n = (v: number) => Math.round(v * 100) / 100
export const rect = (x: number, y: number, w: number, h: number) => `M${n(x)} ${n(y)}h${n(w)}v${n(h)}h${n(-w)}z`
export const circle = (x: number, y: number, r: number, ry = r) =>
  `M${n(x - r)} ${n(y)}a${n(r)} ${n(ry)} 0 1 0 ${n(2 * r)} 0a${n(r)} ${n(ry)} 0 1 0 ${n(-2 * r)} 0z`
/** A door or a window with a round top. (x, y) is the top left corner. */
export const arch = (x: number, y: number, w: number, h: number) =>
  `M${n(x)} ${n(y + h)}v${n(w / 2 - h)}a${n(w / 2)} ${n(w / 2)} 0 0 1 ${n(w)} 0v${n(h - w / 2)}z`
export const shape = (...points: [number, number][]) => 'M' + points.map(([x, y]) => `${n(x)} ${n(y)}`).join('L') + 'z'
