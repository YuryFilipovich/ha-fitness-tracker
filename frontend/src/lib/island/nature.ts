import { circle, ink, mix, rect, shape, type Pen } from './pen'

/** The look of nature on a day of the year. It changes a little every day. */
export type Season = { grass: string; meadow: string; leaf: string[]; blossom: number; snow: number; autumn: number }

const looks: { at: number; grass: string; meadow: string; leaf: string[]; blossom: number; snow: number; autumn: number }[] = [
  { at: 15, grass: '#e9f3f8', meadow: '#d3e6f0', leaf: ['#5f9f7c', '#84b07a', '#4f8f85'], blossom: 0, snow: 1, autumn: 0 },
  { at: 58, grass: '#b9d68e', meadow: '#a5c97f', leaf: ['#79ad62', '#8dbb68', '#6aa062'], blossom: 0.1, snow: 0.25, autumn: 0 },
  { at: 105, grass: '#a2db6c', meadow: '#8fce5d', leaf: ['#6cbf55', '#86cf5e', '#58b061'], blossom: 1, snow: 0, autumn: 0 },
  { at: 150, grass: '#8fd35f', meadow: '#7cc552', leaf: ['#4fab4f', '#6abb4e', '#3f9c57'], blossom: 0.25, snow: 0, autumn: 0 },
  { at: 215, grass: '#97cc55', meadow: '#b0cf58', leaf: ['#3f9b4b', '#5aac49', '#358c53'], blossom: 0, snow: 0, autumn: 0 },
  { at: 270, grass: '#b5c755', meadow: '#cdbb52', leaf: ['#d98a35', '#e2ab3c', '#8fa644'], blossom: 0, snow: 0, autumn: 0.7 },
  { at: 305, grass: '#c2b85c', meadow: '#cfa552', leaf: ['#d9662f', '#e59a35', '#b94e35'], blossom: 0, snow: 0, autumn: 1 },
  { at: 336, grass: '#c3cbb0', meadow: '#b5bd9c', leaf: ['#a08765', '#ab8d5f', '#8a8264'], blossom: 0, snow: 0.25, autumn: 0.3 },
  { at: 355, grass: '#e4eff3', meadow: '#cfe2ea', leaf: ['#5f9f7c', '#a3a56a', '#4f8f85'], blossom: 0, snow: 0.95, autumn: 0 },
]

/** `day` counts from 0. In the south it is summer in January. */
export function season(day: number, south: boolean): Season {
  const at = (day + (south ? 182 : 0)) % 365
  const i = looks.findLastIndex((l) => l.at <= at)
  const a = looks[(i + looks.length) % looks.length]
  const b = looks[(i + 1) % looks.length]
  const gap = (b.at - a.at + 365) % 365
  const share = ((at - a.at + 365) % 365) / gap
  const between = (x: number, y: number) => x + (y - x) * share
  return {
    grass: mix(a.grass, b.grass, share),
    meadow: mix(a.meadow, b.meadow, share),
    leaf: a.leaf.map((c, k) => mix(c, b.leaf[k], share)),
    blossom: between(a.blossom, b.blossom),
    snow: between(a.snow, b.snow),
    autumn: between(a.autumn, b.autumn),
  }
}

function crown(p: Pen, balls: [number, number, number][], colour: string, snow: number) {
  p.union(balls.map(([x, y, r]) => circle(x, y, r)), colour)
  for (const [x, y, r] of balls) p.fill(circle(x - r * 0.22, y - r * 0.26, r * 0.62), mix(colour, '#ffffff', 0.2))
  if (snow > 0.4) for (const [x, y, r] of balls) p.fill(`M${x - r * 0.86} ${y - r * 0.4}a${r * 0.95} ${r * 0.95} 0 0 1 ${r * 1.72} 0q${-r * 0.4} ${r * 0.42} ${-r * 0.8} ${r * 0.08}q${-r * 0.5} ${r * 0.34} ${-r * 0.92} ${-r * 0.08}z`, '#ffffff')
}

function trunk(p: Pen, h: number, w = 5) {
  p.shape(shape([-w / 2 - 1, 0], [-w / 2 + 0.5, -h], [w / 2 - 0.5, -h], [w / 2 + 1, 0]), '#8a5a3c')
}

export function leafy(p: Pen, size: number, look: number, s: Season) {
  const blossoms = s.blossom > 0.3 && look < 0.45 * s.blossom
  const colour = blossoms ? ['#f7a8c4', '#fbc4d4', '#f48fb1'][Math.floor(look * 40) % 3] : s.leaf[Math.floor(look * 97) % 3]
  if (size === 1) {
    p.shadow(20)
    crown(p, [[-6, -6, 6.5], [6, -6, 6], [0, -10, 7.5]], colour, s.snow)
    if (s.snow < 0.4 && look > 0.6) for (const [x, y] of [[-5, -6], [3, -10], [7, -5], [-1, -5]]) p.fill(circle(x, y, 1.5), s.autumn > 0.4 ? '#c22f3a' : '#fff3a8')
    return
  }
  if (size === 4) {
    p.at(-14, -5, 0.86, () => leafy(p, 3, (look + 0.31) % 1, s))
    p.at(14, -3, 0.8, () => leafy(p, 2, (look + 0.62) % 1, s))
    p.at(0, 3, 0.9, () => leafy(p, 2, look, s))
    return
  }
  const tall = size === 3
  p.shadow(tall ? 26 : 22)
  trunk(p, tall ? 18 : 12, tall ? 6 : 5)
  if (look > 0.7 && !blossoms) {
    // A slim one, like a poplar.
    const h = tall ? 40 : 28
    p.shape(`M0 ${-h - 10}c${h * 0.3} ${h * 0.35} ${h * 0.32} ${h * 0.85} 0 ${h * 0.98}c${-h * 0.32} ${-h * 0.13} ${-h * 0.3} ${-h * 0.63} 0 ${-h * 0.98}z`, colour)
    p.fill(`M-2 ${-h - 2}c${-h * 0.2} ${h * 0.3} ${-h * 0.2} ${h * 0.55} ${-h * 0.05} ${h * 0.7}c${h * 0.02} ${-h * 0.25} ${h * 0.03} ${-h * 0.4} ${h * 0.05} ${-h * 0.7}z`, mix(colour, '#ffffff', 0.25))
    if (s.snow > 0.4) p.fill(`M0 ${-h - 10}c${h * 0.14} ${h * 0.17} ${h * 0.2} ${h * 0.28} ${h * 0.22} ${h * 0.36}q${-h * 0.22} ${h * 0.12} ${-h * 0.44} 0c0 ${-h * 0.08} ${h * 0.08} ${-h * 0.19} ${h * 0.22} ${-h * 0.36}z`, '#ffffff')
    return
  }
  crown(p, tall ? [[-10, -22, 9.5], [10, -22, 9], [-5, -34, 10], [6, -33, 9.500], [0, -26, 11]] : [[-7.5, -16, 8], [7.5, -16, 7.5], [0, -23, 9.5]], colour, look * 13 % 1 < 0.62 ? s.snow : 0)
}

export function pine(p: Pen, size: number, look: number, s: Season) {
  const h = [0, 24, 34, 46][size] * (0.92 + look * 0.16)
  const w = h * 0.42
  const colour = mix(['#2f7d5c', '#3b8a58', '#2a6f60'][Math.floor(look * 97) % 3], '#9fb9b4', s.snow * 0.25)
  p.shadow(w * 1.5)
  trunk(p, 6, 4.5)
  const layers = size === 1 ? 2 : 3
  const list: string[] = []
  for (let i = 0; i < layers; i++) {
    const top = -4 - h + (i * h * 0.62) / layers
    const wide = w * (0.55 + (0.45 * (i + 1)) / layers)
    const low = -4 - h + ((i + 1.15) * h) / (layers + 0.15)
    list.unshift(`M0 ${top}L${wide} ${low}Q0 ${low + 4} ${-wide} ${low}z`)
  }
  for (const d of list) p.shape(d, colour)
  for (let i = 0; i < layers; i++) {
    const top = -4 - h + (i * h * 0.62) / layers
    const wide = w * (0.55 + (0.45 * (i + 1)) / layers)
    if (s.snow > 0.4 || i === 0) {
      const k = 0.42
      const low = top + h * 0.2
      p.fill(`M0 ${top + 1}L${wide * k} ${low}q${-wide * k * 0.5} 3 ${-wide * k} 0q${-wide * k * 0.5} 3 ${-wide * k} 0z`, s.snow > 0.4 ? '#ffffff' : mix(colour, '#ffffff', 0.22))
    }
  }
}

/** What short runs leave on the beach. */
function beachThing(p: Pen, look: number) {
  const colour = ['#ff6f61', '#2f9fd0', '#f0b429', '#c23f9a'][Math.floor(look * 53) % 4]
  const which = Math.floor(look * 17) % 5
  if (which === 0) {
    p.shadow(22)
    p.shape(circle(8, -1, 8, 2.500), '#fffaf0', 1.2)
    p.stroke('M-1 0L3 -24', ink, 2.6)
    p.shape('M-13 -17Q-8 -31 4 -28Q17 -26 18 -12Q2 -20 -13 -17z', colour)
    p.fill('M-3 -18.500Q-2 -26 4 -28Q8 -24 8 -16Q2 -18 -3 -18.500z', '#ffffff')
  } else if (which === 1) {
    p.shape('M-4 0Q-6 -20 0 -27Q6 -20 4 0z', colour)
    p.stroke('M0 -24V-2', '#ffffff', 1.8)
  } else if (which === 2) {
    p.shadow(24)
    p.shape(rect(-9, -15, 18, 15), '#fffaf0')
    p.stroke('M-4.500 -14v13M4.500 -14v13', colour, 3)
    p.shape(shape([-12, -14], [0, -25], [12, -14]), colour)
    p.shape(rect(-3, -9, 6, 9), '#6b4632', 1.1)
  } else if (which === 3) {
    p.shape(shape([-12, 0], [-10, -9], [-6, -9], [-6, -6], [-2, -6], [-2, -13], [2, -13], [2, -6], [6, -6], [6, -9], [10, -9], [12, 0]), '#eec987', 1.5)
    p.stroke('M0 -13v-8', ink, 1.6)
    p.fill('M0 -21l7 2.500l-7 2.500z', colour)
  } else {
    p.shape('M-15 -8Q0 -4 15 -8Q12 1 6 1H-6Q-12 1 -15 -8z', colour)
    p.fill('M-11 -6Q0 -3 11 -6Q0 -8 -11 -6z', '#6b4632')
  }
}

export function palm(p: Pen, size: number, look: number, _: Season) {
  if (size === 1 || (size === 2 && look > 0.35)) return beachThing(p, look)
  if (size === 3) {
    p.at(9, 1, 0.82, () => palm(p, 2, look * 0.4, _), 0, true)
    return p.at(-4, 0, 1, () => palm(p, 2, (look * 7 % 1) * 0.4, _))
  }
  const h = 34
  const lean = 6 + look * 6
  p.shadow(24)
  p.shape(`M-3 0Q${lean * 0.2} ${-h * 0.5} ${lean - 2} ${-h}L${lean + 2} ${-h}Q${lean * 0.5 + 4} ${-h * 0.5} 3 0z`, '#b98352')
  p.stroke(`M-1 ${-h * 0.25}l4 -1M${lean * 0.3} ${-h * 0.48}l4 -1M${lean * 0.6} ${-h * 0.7}l3.500 -1`, '#7c5234', 1.3)
  const r = 19
  const leaf = (turn: number, long: number, colour: string) =>
    p.at(lean, -h, 1, () => p.shape(`M0 0Q${long * 0.45} ${-long * 0.52} ${long} ${long * 0.12}Q${long * 0.5} ${-long * 0.16} 0 0z`, colour), turn)
  for (const [turn, long] of [[-2.5, 0.8], [-1.15, 0.85], [3.05, 1], [0.1, 1], [-1.9, 0.9], [-0.5, 0.95]] as const)
    leaf(turn, r * long, turn < -1.4 || turn > 2 ? '#3fa35a' : '#57b95f')
  p.shape(circle(lean - 2, -h + 2, 2.6), '#7a4a2e', 1)
  p.shape(circle(lean + 2.500, -h + 3, 2.6), '#8d5836', 1)
}

export function flowers(p: Pen, look: number, s: Season) {
  const colours = s.snow > 0.4 ? ['#ffffff', '#cfe4ff'] : s.autumn > 0.5 ? ['#c96bd1', '#f0a030'] : [['#ff6f8d', '#ffd84d'], ['#8a6bf0', '#ffffff'], ['#ff9b3d', '#fff1a0']][Math.floor(look * 3)]
  const spots: [number, number][] = [[-6, -5], [0, -8], [6, -5], [-2, -2], [4, -1]]
  for (const [x, y] of spots) p.stroke(`M${x} ${y}l0.500 5`, s.snow > 0.4 ? '#7da08a' : '#3f9b4b', 1.5)
  spots.forEach(([x, y], i) => {
    p.shape(circle(x, y, 2.300), colours[i % 2], 0.8)
    p.fill(circle(x, y, 0.9), '#f7b733')
  })
}

/** One of the mountains. `h` is how high it is. A low one is still a green hill. */
export function mountain(p: Pen, h: number, w: number, look: number, s: Season) {
  if (h < 3) return
  if (h < 52) {
    const hill = `M${-w * 0.62} 0C${-w * 0.42} ${-h * 0.15} ${-w * 0.3} ${-h} ${-w * 0.02} ${-h}S${w * 0.4} ${-h * 0.1} ${w * 0.62} 0Q0 ${h * 0.16} ${-w * 0.62} 0z`
    p.shape(hill, mix(s.grass, '#5fae6a', 0.3))
    p.fill(`M${w * 0.05} ${-h}C${w * 0.3} ${-h * 0.9} ${w * 0.4} ${-h * 0.1} ${w * 0.62} 0Q${w * 0.3} ${h * 0.08} ${w * 0.12} ${h * 0.06}Q${w * 0.24} ${-h * 0.5} ${w * 0.05} ${-h}z`, mix(s.grass, '#2f7d5c', 0.45))
    for (const [x, y] of [[-0.2, 0.3], [0.02, 0.62], [-0.08, 0.12]]) p.shape(circle(w * x, -h * y, 4, 3), '#a39aa8', 1.2)
    return
  }
  const rock = mix('#8d8499', '#a3937f', look)
  const r = [0.47, 0.13, 0.71, 0.29, 0.83, 0.05].map((v) => ((v + look) % 1) - 0.5)
  const top: [number, number] = [w * (look - 0.5) * 0.14, -h]
  const left: [number, number][] = [
    [-w * 0.53, 0], [-w * 0.42, -h * (0.17 + r[0] * 0.06)], [-w * (0.32 + r[1] * 0.05), -h * 0.24], [-w * 0.25, -h * (0.48 + r[2] * 0.08)],
    [-w * (0.15 + r[3] * 0.03), -h * 0.6], [-w * 0.08, -h * 0.86],
  ]
  const right: [number, number][] = [
    [w * 0.07, -h * 0.9], [w * (0.13 + r[4] * 0.03), -h * 0.68], [w * 0.23, -h * (0.55 + r[5] * 0.08)], [w * 0.3, -h * 0.33],
    [w * (0.41 + r[1] * 0.03), -h * 0.2], [w * 0.53, 0],
  ]
  const outline = shape(...left, top, ...right)
  p.shape(outline, rock)
  // The side away from the light, and one that catches it.
  p.fill(shape(top, ...right, [w * 0.13, 0], [w * 0.03, -h * 0.26], [w * 0.09, -h * 0.5], [w * 0.01, -h * 0.72]), mix(rock, ink, 0.3))
  p.fill(shape(left[2], left[3], [-w * 0.17, -h * 0.36], [-w * 0.22, -h * 0.12]), mix(rock, '#ffffff', 0.18))
  p.stroke(`M${-w * 0.1} ${-h * 0.42}l${w * 0.04} ${h * 0.14}M${w * 0.24} ${-h * 0.24}l${w * 0.05} ${h * 0.1}M${-w * 0.02} ${-h * 0.2}l${w * 0.02} ${h * 0.09}`, mix(rock, ink, 0.55), 1.6)
  if (h > 85 || s.snow > 0.5) {
    p.g.save()
    p.g.clip(new Path2D(outline))
    const y = -h * (1 - Math.min(0.44, 0.2 + (h - 60) / 420 + s.snow * 0.16))
    let edge = `M${-w} ${-h * 1.1}H${w}V${y}`
    for (let i = 0; i <= 10; i++) edge += `L${w * (0.3 - i * 0.06)} ${y + (i % 2 ? 1 : -0.7) * h * 0.055}`
    p.fill(edge + `L${-w} ${y}z`, '#ffffff')
    p.fill(shape(top, ...right.slice(0, 4), [w * 0.12, y], [w * 0.05, -h * 0.7]), '#dbe6f2')
    p.fill(shape([w * 0.4, y + h * 0.4], [w * 0.4, y + h * 0.03], [w * 0.2, y + h * 0.05], [w * 0.13, y - h * 0.03], [w * 0.05, y + h * 0.05], [w * 0.03, y + h * 0.4]), mix(rock, ink, 0.3))
    p.g.restore()
  }
  p.stroke(outline, ink, p.line)
}
