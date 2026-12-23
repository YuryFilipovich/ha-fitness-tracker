import type { Look } from './island'
import { arch, circle, ink, mix, rect, shape, type Pen } from './pen'

const stone = '#cfc4b8'
const dark = '#a99c93'
const wood = '#a86f45'
const roof = '#d9573f'

const gable = (x: number, y: number, w: number, h: number, over = 4) => shape([x - over, y], [x + w / 2, y - h], [x + w + over, y])
const cone = (x: number, y: number, w: number, h: number) => gable(x, y, w, h, 3)

function flag(p: Pen, x: number, y: number, h: number, colour: string) {
  p.stroke(`M${x} ${y}v${-h}`, ink, 2.4)
  p.shape(`M${x + 1} ${y - h}q5 -3 9 0t7 0v8q-4 2 -8 0t-8 0z`, colour, 1.2)
}
/** A wall with teeth on top. */
function wall(p: Pen, x: number, y: number, w: number, h: number, colour: string, teeth = 5) {
  const step = w / (teeth * 2 - 1)
  let d = `M${x} ${y}v${-h - 5}`
  for (let i = 0; i < teeth; i++) d += `h${step}` + (i < teeth - 1 ? `v5h${step}v-5` : '')
  p.shape(d + `v${h + 5}z`, colour)
  p.fill(rect(x + w * 0.72, y - h, w * 0.28, h), mix(colour, ink, 0.16))
  p.stroke(d + `v${h + 5}z`, ink, p.line)
}
function house(p: Pen, x: number, y: number, w: number, h: number, colour: string, top = roof) {
  p.shape(rect(x, y - h, w, h), colour)
  p.shape(gable(x, y - h, w, w * 0.55), top)
  p.fill(shape([x + w / 2, y - h - w * 0.55], [x + w + 4, y - h], [x + w * 0.62, y - h]), mix(top, ink, 0.22))
  p.shape(arch(x + w * 0.16, y - h * 0.62, w * 0.28, h * 0.62), '#6b4632', 1.2)
  p.window(x + w * 0.6, y - h * 0.7, w * 0.22, h * 0.36)
}

type Draw = (p: Pen, level: number, colour: string) => void

/** Each building at its levels 1 to 5, standing on (0, 0) and up to about 100 wide. */
const draw: Record<Look, Draw> = {
  fortress(p, l, colour) {
    if (l === 1) {
      for (let i = 0; i < 7; i++) p.shape(shape([-20 + i * 6, 0], [-20 + i * 6, -15], [-17 + i * 6, -20], [-14 + i * 6, -15], [-14 + i * 6, 0]), i % 2 ? wood : mix(wood, '#ffffff', 0.12), 1.3)
      return flag(p, 0, -14, 22, colour)
    }
    const w = 22 + l * 10
    if (l >= 4) {
      wall(p, -w * 0.24, -14, w * 0.48, 34 + l * 4, mix(stone, '#ffffff', 0.2), 3)
      p.window(-4, -44 - l, 8, 12)
      if (l === 5) p.shape(cone(-w * 0.24, -73, w * 0.48, 22), roof)
      flag(p, 0, l === 5 ? -94 : -52, 18, colour)
    }
    const tower = (x: number, h: number) => {
      wall(p, x - 9, 0, 18, h, stone, 3)
      p.window(x - 3, -h + 5, 6, 10)
      if (l >= 3) p.shape(cone(x - 9, -h - 5, 18, 18), roof)
    }
    wall(p, -w / 2, 0, w, 24, mix(stone, '#ffffff', 0.12), 3 + l)
    p.stroke(`M${-w / 2 + 5} -16h7M${w / 2 - 14} -9h6M${-w / 2 + 9} -7h6`, dark, 1.6)
    p.shape(arch(-7, -18, 14, 18), '#6b4632')
    p.stroke('M-2.300 -16v16M2.300 -16v16', ink, 1.2)
    tower(-w / 2, 34 + l * 2)
    if (l >= 3) tower(w / 2, 34 + l * 2)
    if (l < 4) flag(p, l >= 3 ? 0 : w / 2 - 4, -26, 20, colour)
  },
  windmill(p, l, colour) {
    const h = 26 + l * 9
    if (l >= 3) house(p, 12, 0, 26, 16, '#f3e3c3')
    if (l >= 5) p.at(-42, 4, 0.5, () => draw.windmill(p, 3, colour))
    p.shape(shape([-13, 0], [-8, -h], [8, -h], [13, 0]), '#f7efe0')
    p.fill(shape([3, 0], [2, -h], [8, -h], [13, 0]), '#d9ccb9')
    p.shape(`M-10 ${-h}q10 -18 20 0z`, colour)
    p.shape(arch(-4.500, -13, 9, 13), '#6b4632')
    p.window(-3, -h + 9, 6, 9)
    const r = 17 + l * 4
    for (let i = 0; i < 4; i++)
      p.at(0, -h - 3, 1, () => {
        p.shape(rect(1, -r, r * 0.3, r * 0.78), '#fffaf0', 1.2)
        p.stroke(`M0 0V${-r}M1 ${-r * 0.7}h${r * 0.3}M1 ${-r * 0.45}h${r * 0.3}`, ink, 1.5)
      }, 0.35 + (i * Math.PI) / 2)
    p.shape(circle(0, -h - 3, 3), wood, 1.2)
    if (l >= 2) for (let i = 0; i < l + 1; i++) p.stroke(`M${-24 + i * 4} 6v-8m-2 2l2 -2l2 2`, '#d8a62f', 1.8)
  },
  bridge(p, l) {
    const w = 34 + l * 13
    p.shape(circle(0, 2, w * 0.6, 9 + l), '#58b9d8')
    p.fill(circle(-w * 0.1, 0, w * 0.42, 5 + l * 0.6), '#8ad7ea')
    const rise = 13 + l * 2
    const deck = `M${-w / 2 - 6} 2Q0 ${-rise * 2.2} ${w / 2 + 6} 2v-7Q0 ${-rise * 2.2 - 12} ${-w / 2 - 6} -5z`
    const n = l >= 4 ? 3 : l >= 2 ? 2 : 1
    p.shape(`M${-w / 2 - 6} 4Q0 ${-rise * 2.2} ${w / 2 + 6} 4z`, stone)
    for (let i = 0; i < n; i++) {
      const [r, x] = [(w * 0.62) / n / 2, ((i - (n - 1) / 2) * w * 0.74) / n]
      p.shape(arch(x - r, 4 - Math.min(r * 1.5, rise * 0.95) - (i === (n - 1) / 2 ? 3 : 0), r * 2, Math.min(r * 1.5, rise * 0.95) + (i === (n - 1) / 2 ? 3 : 0)), '#3f93b8', 1.3)
    }
    p.shape(deck, mix(stone, '#ffffff', 0.25))
    if (l >= 3)
      for (const x of [-w / 2, w / 2]) {
        p.shape(rect(x - 1.500, -26, 3, 24), '#6d6473', 1)
        if (p.night) p.glow(x, -28, 20, '#ffd76a', 0.7)
        p.shape(circle(x, -28, 4), '#ffe08a', 1.2)
      }
    if (l >= 5) {
      p.shape(rect(-9, -46, 18, 20), '#f3e3c3')
      p.shape(gable(-9, -46, 18, 14), roof)
      p.window(-3, -41, 6, 10)
    }
  },
  tower(p, l) {
    p.at(0, 0, 1, () => {
      const floors = l + 1
      const w = 24 + l * 1.5
      for (let i = 0; i < floors; i++) {
        const [y, wide] = [-i * 14, w - i * 1.6]
        p.shape(rect(-wide / 2, y - 14, wide, 14), i % 2 ? '#fbf3e4' : '#f1e4cf')
        p.fill(rect(wide * 0.2, y - 13, wide * 0.3 - 1, 13), '#d9c8b1')
        for (let k = 0; k < 4; k++) p.window(-wide / 2 + 2.500 + (k * (wide - 3)) / 4, y - 10.500, wide / 4 - 2.5, 8.500)
        p.shape(rect(-wide / 2 - 2, y - 15.500, wide + 4, 3), '#ffffff', 1.1)
      }
      if (l >= 3) p.shape(`M${-w * 0.3} ${-floors * 14 - 2}q${w * 0.3} ${-w * 0.7} ${w * 0.6} 0z`, '#e07b53')
      if (l === 5) flag(p, 0, -floors * 14 - 10, 14, '#ffd34d')
    }, 0.11)
    p.fill(circle(-18, 1, 6, 3), '#b9ad9f')
  },
  mushrooms(p, l) {
    const list: [number, number, number, string][] = [[0, 0, 1, '#e5483d'], [-27, 5, 0.72, '#f08c3a'], [27, 3, 0.8, '#c23f9a'], [-13, 12, 0.52, '#e5483d'], [15, 13, 0.6, '#f0b429']]
    for (const [x, y, s, colour] of list.slice(0, l).sort((a, b) => a[1] - b[1]))
      p.at(x, y, s * (0.9 + l * 0.07), () => {
        p.shape('M-10 0Q-7 -14 -8 -22h16Q7 -14 10 0Q0 4 -10 0z', '#fdf3df')
        p.shape(arch(-4, -12, 8, 13), '#7b4f35', 1.3)
        p.shape('M-22 -20C-20 -46 20 -46 22 -20Q0 -13 -22 -20z', colour)
        for (const [cx, cy, r] of [[-10, -28, 3.500], [2, -34, 4], [12, -26, 3]]) p.fill(circle(cx, cy, r, r * 0.8), '#ffffff')
        p.window(-3, -26, 6, 7)
        p.shape(rect(9, -43, 4, 8), '#8a7f8c', 1.1)
      })
  },
  roses(p, l) {
    const w = 30 + l * 11
    for (let row = 0; row < Math.min(3, 1 + Math.floor(l / 2)); row++) {
      const y = -10 + row * 10
      p.union(Array.from({ length: Math.round(w / 9) }, (_, i) => circle(-w / 2 + 5 + i * 9, y - 4, 6.500)), '#3f9b57')
      for (let i = 0; i < w / 6; i++) p.shape(circle(-w / 2 + 3 + i * 6, y - 5 + ((i * 7) % 5) - 2, 2.4), ['#ff5c7a', '#ffc1cf', '#e2264d', '#fff0c9'][(i + row) % 4], 0.8)
    }
    if (l >= 2) {
      p.stroke('M-10 10V-14A10 10 0 0 1 10 -14V10', ink, 7)
      p.stroke('M-10 10V-14A10 10 0 0 1 10 -14V10', '#4fa95c', 3.500)
      for (const [x, y] of [[-10, -3], [-9, -17], [0, -24], [9, -17], [10, -3]]) p.shape(circle(x, y, 2.800), '#ff5c7a', 0.9)
    }
    if (l >= 4)
      p.at(0, -16, 1, () => {
        for (const x of [-15, -5, 5, 15]) p.shape(rect(x - 1.500, -24, 3, 24), '#ffffff', 1.1)
        p.shape('M-21 -23Q0 -48 21 -23z', '#f7a8c4')
        p.shape(circle(0, -38, 3), '#ffd34d', 1.1)
      })
  },
  temple(p, l) {
    const n = 2 + l
    const w = n * 11 + 6
    const h = 20 + l * 4
    p.shape(rect(-w / 2 - 8, -5, w + 16, 6), dark)
    p.shape(rect(-w / 2 - 4, -10, w + 8, 5), stone)
    p.fill(rect(-w / 2 + 2, -10 - h, w - 4, h), p.night ? '#c98b4a' : '#8b7f8f')
    for (let i = 0; i < n; i++) {
      const x = -w / 2 + 5.500 + i * ((w - 11) / (n - 1))
      p.shape(rect(x - 3, -10 - h, 6, h), '#f7efe2', 1.4)
      p.fill(rect(x + 0.800, -10 - h, 2.2, h), '#d6c9ba')
    }
    p.shape(rect(-w / 2 - 3, -15 - h, w + 6, 6), '#efe4d3')
    p.shape(shape([-w / 2 - 6, -15 - h], [0, -29 - h - l * 1.500], [w / 2 + 6, -15 - h]), '#f7efe2')
    p.fill(shape([-w / 4, -18 - h], [0, -25 - h - l], [w / 4, -18 - h]), l >= 4 ? '#f0b429' : '#d9c8b1')
    if (l >= 3) p.shape(circle(0, -32 - h - l * 1.5, 3.500), '#ffd34d', 1.2)
    if (l >= 5)
      for (const x of [-w / 2 - 14, w / 2 + 14]) {
        p.shape(shape([x - 5, -16], [x + 5, -16], [x + 2, 0], [x - 2, 0]), dark)
        if (p.night) p.glow(x, -22, 26, '#ff9b3d', 0.7)
        p.shape(`M${x - 4} -17q-3 -7 3 -14q1 4 4 5q3 5 -1 9z`, '#ff8a2b', 1.1)
      }
  },
  aqueduct(p, l) {
    const n = 1 + l
    const w = n * 17 + 4
    const row = (y: number, h: number, arches: number, wide: number) => {
      p.shape(rect(-wide / 2, y - h, wide, h), stone)
      const step = (wide - 4) / arches
      for (let i = 0; i < arches; i++) p.shape(arch(-wide / 2 + 4 + i * step, y - h + 6, step - 4, h - 6), p.night ? '#3d4a6b' : '#8fb7a0', 1.2)
    }
    row(0, 28, n, w)
    let top = -28
    if (l >= 4) {
      row(-28, 20, n * 2 - 1, w - 6)
      top = -48
    }
    p.shape(rect(-w / 2 - 3, top - 5, w + 6, 6), mix(stone, '#ffffff', 0.25))
    p.fill(rect(-w / 2, top - 6, w, 2.500), '#58c5e3')
    p.shape(`M${w / 2 + 2} ${top - 4}q7 2 6 ${-top * 0.5}t2 ${-top * 0.5 + 3}h-8z`, '#8ad7ea', 1.2)
    p.shape(circle(w / 2 + 6, 1, 10, 4), '#58b9d8', 1.3)
  },
  observatory(p, l) {
    const w = 26 + l * 5
    if (l >= 3) p.shape(rect(-w / 2 - 18, -20, 24, 20), '#dcd3ea')
    if (l >= 3) p.window(-w / 2 - 12, -15, 6, 9)
    if (l >= 5) p.at(w / 2 + 14, 2, 0.55, () => draw.observatory(p, 1, ''))
    p.shape(rect(-w / 2, -24 - l * 3, w, 24 + l * 3), '#efe9f7')
    p.fill(rect(w * 0.2, -24 - l * 3, w * 0.3 - 1, 23 + l * 3), '#c9bfdc')
    const y = -24 - l * 3
    p.shape(`M${-w / 2 - 2} ${y}A${w / 2 + 2} ${w / 2 + 2} 0 0 1 ${w / 2 + 2} ${y}z`, '#6f7fd6')
    p.fill(`M${-w / 2 + 3} ${y - 2}A${w / 2} ${w / 2} 0 0 1 ${-w * 0.08} ${y - w / 2 + 2}Q${-w * 0.3} ${y - w * 0.3} ${-w / 2 + 3} ${y - 2}z`, '#95a2ea')
    p.at(w * 0.12, y - w * 0.26, 1, () => {
      p.shape(rect(-4, -w * 0.62, 8, w * 0.6), '#4b5060')
      p.shape(rect(-5.500, -w * 0.66, 11, 5), '#ffd34d', 1.2)
    }, 0.6)
    p.shape(arch(-5, -15, 10, 15), '#6b4632')
    p.window(-w / 2 + 4, -20 - l, 6, 9)
  },
  clock(p, l) {
    const h = 34 + l * 9
    if (l >= 3) house(p, 6, 0, 30, 18, '#f3e3c3', '#4f8fb8')
    if (l >= 5) house(p, -38, 0, 28, 18, '#fbe9d0', '#4f8fb8')
    p.shape(rect(-10, -h, 20, h), '#e9b98c')
    p.fill(rect(4, -h, 5, h), '#c9946a')
    p.shape(rect(-12, -h - 3, 24, 5), '#fbf3e4', 1.4)
    p.shape(shape([-12, -h - 3], [0, -h - 20 - l * 2], [12, -h - 3]), '#4f8fb8')
    p.shape(circle(0, -h + 13, 7.500), '#fffdf4')
    p.stroke(`M0 ${-h + 13}v-5M0 ${-h + 13}h3.500`, ink, 1.7)
    p.shape(arch(-4.500, -13, 9, 13), '#6b4632', 1.4)
    if (l >= 2) p.window(-3, -h + 26, 6, 9)
  },
  forge(p, l) {
    const w = 30 + l * 4
    if (l >= 4) house(p, w / 2 + 2, -2, 24, 16, '#e3c9a6', '#7a6a78')
    if (l >= 2) {
      p.shape(rect(w * 0.16, -34 - l * 5, 11, 34 + l * 5), '#9a5b4b')
      p.stroke(`M${w * 0.16 + 2} ${-28 - l * 4}h5M${w * 0.16 + 4} ${-22 - l * 3}h5`, '#7a4437', 1.4)
    }
    p.shape(rect(-w / 2, -20, w, 20), '#b9aca4')
    p.shape(gable(-w / 2, -20, w, 16 + l), '#5f5566')
    if (p.night || l >= 2) p.glow(-w * 0.18, -7, 20, '#ff8a2b', p.night ? 0.8 : 0.4)
    p.stroke(arch(-w * 0.34, -15, 14, 15), ink, 4)
    p.bright(arch(-w * 0.34, -15, 14, 15), '#ff9b3d')
    p.bright(circle(-w * 0.34 + 7, -3, 5, 3), '#ffe08a')
    p.window(w * 0.14, -14, 7, 8, false)
    p.shape(`M${-w / 2 - 20} -9h14l3 -3v5l-5 2v3h3v3h-12v-3h3v-3q-5 0 -6 -4z`, '#4b5060', 1.4)
    if (l >= 3) for (let i = 0; i < l; i++) p.shape(circle(-w / 2 - 14 + (i % 3) * 8, 9 - Math.floor(i / 3) * 6, 3.500), '#7d8590', 1.1)
  },
  baths(p, l) {
    const w = 34 + l * 12
    for (let i = 0; i < 2 + l; i++) p.shape(rect(-w / 2 + 2 + (i * (w - 8)) / (1 + l), -30, 5, 26), '#f7efe2', 1.3)
    p.shape(rect(-w / 2 - 3, -36, w + 6, 7), l >= 4 ? '#f0b429' : '#efe4d3')
    if (l >= 3) p.shape(`M-14 -36q14 -22 28 0z`, '#4fb3a5')
    p.shape(rect(-w / 2 - 6, -6, w + 12, 16), '#e9dccb')
    p.shape(rect(-w / 2, -3, w, 10), '#4cc3df', 1.3)
    p.stroke(`M${-w * 0.35} 0q4 -2.500 8 0t8 0M${w * 0.05} 3.500q4 -2.500 8 0t8 0`, '#c9f3fb', 1.6)
    if (l >= 2) p.shape(circle(w * 0.3, 1, 5, 3), '#ff7f9c', 1.2)
  },
  train(p, l, colour) {
    const w = 30 + l * 17
    p.stroke(`M${-w / 2 - 8} 3h${w + 16}`, ink, 4)
    p.stroke(`M${-w / 2 - 8} 3h${w + 16}`, '#8f8794', 1.6)
    for (let x = -w / 2 - 5; x < w / 2 + 8; x += 8) p.stroke(`M${x} 1v5`, '#8a5a3c', 2.4)
    p.at(w / 2 - 14, 0, 1, () => {
      p.shape(rect(-12, -15, 24, 11), colour)
      p.shape(rect(-13, -24, 12, 20), mix(colour, ink, 0.25))
      p.window(-10, -20, 6, 7, false)
      p.shape(rect(5, -22, 5, 8), '#4b5060', 1.2)
      p.shape(shape([12, -4], [18, 2], [12, 2]), '#ffd34d', 1.2)
      for (const x of [-8, 1, 9]) p.shape(circle(x, -1, 4), '#4b5060', 1.2)
    })
    for (let i = 0; i < l; i++)
      p.at(w / 2 - 38 - i * 18, 0, 1, () => {
        p.shape(rect(-7.500, -14, 15, 11), ['#4f8fb8', '#f0b429', '#57b95f', '#c23f9a', '#e07b53'][i])
        p.window(-5, -12, 4, 5, false)
        p.window(1, -12, 4, 5, false)
        for (const x of [-4, 4]) p.shape(circle(x, -1, 3), '#4b5060', 1.1)
      })
    if (l >= 3) house(p, -16, -14, 30, 15, '#fbe9d0', '#4f8fb8')
  },
}

export const building = (p: Pen, look: Look, level: number, colour: string) => draw[look](p, Math.min(5, Math.max(1, level)), colour)
