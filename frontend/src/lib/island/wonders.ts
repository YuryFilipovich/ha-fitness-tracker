import type { FindId } from './island'
import { arch, circle, ink, mix, rect, shape, type Pen } from './pen'

/** How high a lighthouse is with a number of floors. The lamp is just below the top. */
export const towerHeight = (floors: number) => 26 + 9 * Math.min(floors, 9) + 2.2 * Math.max(0, floors - 9)

export function lighthouse(p: Pen, floors: number, colour: string) {
  const h = towerHeight(floors)
  const [low, high] = [10 + Math.min(floors, 12) * 0.5, 6.5]
  const wide = (y: number) => low + ((high - low) * y) / h
  p.shape(circle(0, 1, low + 7, 5), '#a59aa5')
  p.shape(shape([-low, 0], [-high, -h], [high, -h], [low, 0]), '#fffaf0')
  const bands = Math.max(2, Math.min(9, floors + 1))
  for (let i = 0; i < bands; i += 1) {
    if (i % 2) continue
    const [a, b] = [(h * i) / bands, (h * (i + 1)) / bands]
    p.fill(shape([-wide(a), -a], [-wide(b), -b], [wide(b), -b], [wide(a), -a]), colour)
  }
  p.fill(shape([low * 0.35, 0], [high * 0.35, -h], [high, -h], [low, 0]), mix('#8d7f95', colour, 0.35))
  p.stroke(shape([-low, 0], [-high, -h], [high, -h], [low, 0]), ink, p.line)
  p.shape(arch(-3.500, -10, 7, 10), '#6b4632', 1.3)
  if (floors > 1) p.window(-2.500, -h * 0.5, 5, 7)
  p.shape(rect(-10, -h - 3, 20, 4), '#5f5566', 1.3)
  if (p.night) p.glow(0, -h - 9, 42, '#ffe48a', 0.9)
  p.stroke(rect(-5.500, -h - 14, 11, 11), ink, p.line * 2)
  p.bright(rect(-5.500, -h - 14, 11, 11), p.night ? '#fff3b0' : '#cfeef7')
  p.stroke(`M0 ${-h - 14}v11`, ink, 1.4)
  p.shape(`M-8 ${-h - 14}Q0 ${-h - 27} 8 ${-h - 14}z`, colour)
  p.shape(circle(0, -h - 22, 2), '#ffd34d', 1)
}

export function ruin(p: Pen, floors: number, colour: string) {
  const h = 16 + 6 * Math.min(8, floors)
  p.shape(circle(0, 1, 16, 5), '#a59aa5')
  const d = shape([-10, 0], [-8.500, -h], [-4, -h + 5], [-1, -h - 4], [3, -h + 7], [8, -h + 3], [10, 0])
  p.shape(d, '#e4dccf')
  p.fill(shape([-9.600, -6], [-9, -13], [9, -13], [9.600, -6]), mix(colour, '#d8cfc4', 0.55))
  p.fill(shape([3.500, 0], [3, -h + 7], [8, -h + 3], [10, 0]), '#bdb2ad')
  p.stroke(d, ink, p.line)
  p.stroke(`M-6 ${-h * 0.62}h4M0 ${-h * 0.4}h4`, '#a99c93', 1.4)
  p.stroke(`M-9 0q3 -6 0 -11t2 -9`, '#4fa95c', 2.4)
  for (const [x, y] of [[-10, -6], [-7, -12], [-8, -18]]) p.fill(circle(x, y, 2.200), '#5fbd63')
  for (const [x, r] of [[-15, 3.500], [14, 4], [19, 2.500]]) p.shape(circle(x, 0, r, r * 0.75), '#cfc4b8', 1.2)
}

export function ship(p: Pen, look: number) {
  const colour = ['#e5483d', '#4f8fb8', '#f0b429', '#57b95f', '#c23f9a'][Math.floor(look * 5)]
  p.shape(rect(-1.500, -46, 3, 40), '#8a5a3c', 1.1)
  p.shape('M3 -43Q24 -28 20 -12H3z', '#fffaf0')
  p.shape('M-3 -39Q-18 -26 -17 -12H-3z', colour)
  p.shape('M1 -46h12l-3 3.500l3 3.500h-12z', colour, 1.1)
  p.shape('M-26 -8H27Q22 6 14 6H-15Q-23 5 -26 -8z', '#a86f45')
  p.fill('M-25 -7H26l-1 3H-24z', '#ffd34d')
  water(p, 30)
}

/** Lines of foam where something stands in the sea. */
function water(p: Pen, w: number) {
  p.stroke(`M${-w} 6q5 -4 10 0t10 0t10 0t10 0${w > 26 ? 't10 0t10 0' : ''}`, '#ffffff', 2.4)
}

const draw: Record<Exclude<FindId, 'rainbow'>, (p: Pen, colour: string) => void> = {
  whale(p) {
    p.shape('M30 -10Q40 -12 42 -26Q34 -24 33 -20Q29 -26 22 -26Q24 -14 30 -10z', '#4a78b8')
    p.shape('M-34 5Q-38 -22 -8 -24Q18 -24 32 -11Q30 2 20 6z', '#5b8fce')
    p.fill('M-33 5Q-34 -4 -22 -4Q0 -2 12 6z', '#dbeaf7')
    p.stroke('M-26 0l3 5M-18 -1l3 6M-10 0l2 5', '#9dbbe0', 1.4)
    p.fill(circle(-21, -11, 2.4), ink)
    p.stroke('M-13 -25q-2 -10 -8 -12M-13 -25q0 -11 6 -14M-13 -25v-15', '#ffffff', 2.8)
    water(p, 36)
  },
  dolphins(p) {
    for (const [x, y, s] of [[-14, 0, 0.9], [14, 4, 1]])
      p.at(x, y, s, () => {
        p.shape('M-20 4Q-14 -22 8 -18Q17 -16 21 -8Q13 -9 9 -7Q-4 -8 -10 6z', '#6fa8c9')
        p.fill('M-9 4Q-4 -8 9 -8Q-2 -13 -9 -4z', '#e3f1f8')
        p.shape('M-4 -18Q-6 -25 -12 -26Q-11 -20 -10 -16z', '#5b93b5', 1.3)
        p.fill(circle(9, -13, 1.7), ink)
      })
    water(p, 30)
  },
  serpent(p) {
    const green = '#4fae7b'
    p.shape('M34 6Q34 -8 42 -8Q48 -8 46 6z', green)
    p.shape('M8 6Q8 -18 20 -18T32 6h-8Q24 -8 20 -8T16 6z', green)
    p.shape('M-20 6Q-24 -14 -18 -30Q-30 -26 -34 -32Q-32 -42 -18 -42Q-6 -42 -7 -24Q-8 -8 -4 6z', green)
    p.fill('M-15 4Q-18 -12 -13 -28Q-9 -10 -8 4z', '#c8ecc0')
    p.shape('M-14 -42l3 -9l4 11z', '#f0b429', 1.2)
    p.shape('M-7 -30l9 -2l-8 9z', '#f0b429', 1.2)
    p.fill(circle(-21, -36, 3), '#ffffff')
    p.fill(circle(-22, -36, 1.5), ink)
    water(p, 44)
  },
  volcano(p) {
    p.shape(circle(0, 6, 52, 13), '#f1dca4')
    p.shape(shape([-42, 5], [-22, -30], [-13, -54], [-6, -50], [2, -53], [9, -49], [15, -54], [24, -28], [42, 5]), '#75616e')
    p.fill(shape([15, -54], [24, -28], [42, 5], [12, 5], [8, -25]), '#5a4a5b')
    if (p.night) p.glow(1, -54, 46, '#ff7a2b', 0.8)
    p.bright('M-12 -53L-6 -49L2 -52L9 -48L14 -53Q12 -40 8 -36Q7 -20 3 -16Q0 -24 -2 -34Q-8 -28 -9 -20Q-14 -34 -12 -53z', '#ff7a2b')
    p.bright('M-8 -48L2 -49L9 -46Q5 -38 3 -28Q0 -38 -5 -40z', '#ffd34d')
    p.at(-34, 4, 0.7, () => p.shape(circle(0, -6, 9), '#57b95f'))
  },
  turtle(p) {
    p.shadow(30)
    p.shape(circle(16, -7, 5.500), '#8bc97a')
    p.fill(circle(18, -8.500, 1.3), ink)
    for (const x of [-9, 9]) p.shape(circle(x, -1, 5, 3), '#8bc97a', 1.3)
    p.shape('M-15 -2Q-14 -19 0 -19T15 -2z', '#3f8f6b')
    p.stroke('M-5 -17l-3 14M5 -17l3 14M-12 -9h24', '#2c6b50', 1.6)
  },
  chest(p) {
    p.shadow(30)
    if (p.light > 0.2) p.glow(0, -16, 22, '#ffe27a', 0.6)
    p.shape('M-15 -14Q-14 -30 0 -30T15 -14z', '#96582f')
    p.fill(circle(0, -14, 12, 4), '#ffd34d')
    for (const [x, y] of [[-7, -16], [0, -18], [7, -16]]) p.shape(circle(x, y, 3), '#ffd34d', 0.9)
    p.shape(rect(-15, -13, 30, 14), '#a86f45')
    p.shape(rect(-3, -13, 6, 7), '#ffd34d', 1.1)
    p.stroke('M-10 -13v14M10 -13v14', '#6b4632', 1.8)
  },
  deer(p) {
    p.shadow(30)
    for (const x of [-9, -4, 6, 10]) p.stroke(`M${x} -10v10`, ink, 4.5)
    for (const x of [-9, -4, 6, 10]) p.stroke(`M${x} -10v9`, '#b87a45', 2.200)
    p.stroke('M13 -31q-5 -5 -4 -12M12 -36l-6 -2M16 -31q3 -6 1 -12M17 -37l5 -3', ink, 2)
    p.union([circle(0, -14, 13, 7.500), 'M6 -16L11 -30L18 -28L13 -12z', circle(16, -28, 6, 4.500)], '#c98b52')
    p.fill(circle(-12, -16, 3), '#fff4e0')
    for (const [x, y] of [[-6, -17], [-1, -15], [3, -18]]) p.fill(circle(x, y, 1.3), '#fff4e0')
    p.fill(circle(17, -29, 1.2), ink)
  },
  stones(p) {
    for (const [x, y, h] of [[-20, -7, 20], [0, -10, 22], [20, -7, 20]]) p.shape(`M${x - 5} ${y}l1 ${-h}q4 -3 8 1l1 ${h - 1}z`, '#a39aa8')
    p.shape('M-24 -28l23 -4l1 5l-23 4z', '#bdb4c0')
    for (const [x, y, h] of [[-25, 4, 17], [-8, 8, 13], [11, 8, 15], [26, 3, 18]]) {
      p.shape(`M${x - 5} ${y}l1 ${-h}q4 -4 8 0l1 ${h}z`, '#bdb4c0')
      p.fill(circle(x - 1, y - 1, 3.500, 2), '#7cb86a')
    }
  },
  statue(p) {
    p.shadow(34)
    p.shape(rect(-13, -10, 26, 11), stone)
    p.shape(rect(-9, -16, 18, 7), '#e4dccf')
    if (p.light > 0.2) p.glow(0, -36, 34, '#ffe27a', 0.6)
    p.union(['M-5 -16l2 -16h6l2 16z', circle(0, -38, 5), 'M-3 -31L-12 -46L-9 -48L1 -33z', 'M3 -31L12 -46L9 -48L-1 -33z'], '#f5bd2f')
    p.fill('M-3 -18l1 -13h2v13z', '#ffe27a')
    p.shape('M-7 -55l4 3l3 -5l3 5l4 -3l-2 8h-10z', '#ffd34d', 1.2)
  },
  balloon(p, colour) {
    p.stroke('M-9 -26L-6 -12M9 -26L6 -12', ink, 1.6)
    p.shape(rect(-7, -13, 14, 11), '#a86f45')
    p.shape('M0 -88C32 -88 34 -50 9 -26H-9C-34 -50 -32 -88 0 -88z', '#fff4dc')
    p.fill('M0 -87C13 -80 13 -46 4 -27H-4C-13 -46 -13 -80 0 -87z', colour)
    p.fill('M-15 -83C-28 -72 -26 -46 -9 -27C-20 -48 -21 -70 -9 -86zM15 -83C28 -72 26 -46 9 -27C20 -48 21 -70 9 -86z', colour)
    p.stroke('M0 -88C32 -88 34 -50 9 -26H-9C-34 -50 -32 -88 0 -88z', ink, p.line)
  },
}
const stone = '#cfc4b8'

export const wonder = (p: Pen, id: Exclude<FindId, 'rainbow'>, colour: string) => draw[id](p, colour)

export function rainbow(p: Pen, r: number) {
  const { g } = p
  g.save()
  g.globalAlpha = 0.3 + 0.45 * p.light
  ;['#ff6f6f', '#ffb04d', '#ffe66b', '#7bd67e', '#64b9f2', '#a58cf0'].forEach((c, i) => {
    g.beginPath()
    g.arc(0, 0, r - i * r * 0.045, Math.PI, 0)
    g.lineWidth = r * 0.047
    g.lineCap = 'butt'
    g.strokeStyle = p.tone(c)
    g.stroke()
  })
  g.restore()
}
