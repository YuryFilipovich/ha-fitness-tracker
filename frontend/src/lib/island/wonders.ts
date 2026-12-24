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
function water(p: Pen, w: number, y = 6) {
  p.stroke(`M${-w} ${y}q5 -4 10 0${'t10 0'.repeat(Math.round(w / 5) - 1)}`, '#ffffff', 2.4)
}

const gold = '#ffd34d'
/** Small stars of light around something legendary. */
function sparks(p: Pen, places: [number, number, number][]) {
  for (const [x, y, r] of places) p.bright(`M${x} ${y - r}Q${x} ${y} ${x + r} ${y}Q${x} ${y} ${x} ${y + r}Q${x} ${y} ${x - r} ${y}Q${x} ${y} ${x} ${y - r}z`, '#fff6c9')
}

type Hues = { back: string; belly: string; fin: string; lines: string }
const blue: Hues = { back: '#5b8fce', belly: '#dbeaf7', fin: '#4a78b8', lines: '#9dbbe0' }
const golden: Hues = { back: '#f5bd2f', belly: '#fff3c4', fin: '#dd9a1e', lines: '#e8c55a' }

function whale(p: Pen, c: Hues, blows: boolean) {
  p.shape('M30 -10Q40 -12 42 -26Q34 -24 33 -20Q29 -26 22 -26Q24 -14 30 -10z', c.fin)
  p.shape('M-34 5Q-38 -22 -8 -24Q18 -24 32 -11Q30 2 20 6z', c.back)
  p.fill('M-33 5Q-34 -4 -22 -4Q0 -2 12 6z', c.belly)
  p.stroke('M-26 0l3 5M-18 -1l3 6M-10 0l2 5', c.lines, 1.4)
  p.fill(circle(-21, -11, 2.4), ink)
  if (blows) p.stroke('M-13 -25q-2 -10 -8 -12M-13 -25q0 -11 6 -14M-13 -25v-15', '#ffffff', 2.8)
}
function dolphin(p: Pen, back = '#6fa8c9', fin = '#5b93b5', belly = '#e3f1f8') {
  p.shape('M-20 4Q-14 -22 8 -18Q17 -16 21 -8Q13 -9 9 -7Q-4 -8 -10 6z', back)
  p.fill('M-9 4Q-4 -8 9 -8Q-2 -13 -9 -4z', belly)
  p.shape('M-4 -18Q-6 -25 -12 -26Q-11 -20 -10 -16z', fin, 1.3)
  p.fill(circle(9, -13, 1.7), ink)
}
function turtle(p: Pen, shell = '#3f8f6b', skin = '#8bc97a', lines = '#2c6b50') {
  p.shape(circle(16, -7, 5.5), skin)
  p.fill(circle(18, -8.5, 1.3), ink)
  for (const x of [-9, 9]) p.shape(circle(x, -1, 5, 3), skin, 1.3)
  p.shape('M-15 -2Q-14 -19 0 -19T15 -2z', shell)
  p.stroke('M-5 -17l-3 14M5 -17l3 14M-12 -9h24', lines, 1.6)
}
function deer(p: Pen, antlers: 0 | 1 | 2, coat = '#c98b52', legs = '#b87a45', spots = '#fff4e0', horn = ink) {
  for (const x of [-9, -4, 6, 10]) p.stroke(`M${x} -10v10`, ink, 4.5)
  for (const x of [-9, -4, 6, 10]) p.stroke(`M${x} -10v9`, legs, 2.2)
  const branches = ['', 'M13 -31q-5 -5 -4 -12M12 -36l-6 -2M16 -31q3 -6 1 -12M17 -37l5 -3', 'M13 -31q-8 -6 -7 -20M9 -38l-8 -3M6 -44l-7 -5M17 -31q8 -6 7 -20M21 -38l8 -3M24 -44l7 -5'][antlers]
  if (branches) {
    if (horn !== ink) p.stroke(branches, ink, 4.4)
    p.stroke(branches, horn, 2.2)
  }
  p.union([circle(0, -14, 13, 7.5), 'M6 -16L11 -30L18 -28L13 -12z', circle(16, -28, 6, 4.5)], coat)
  p.fill(circle(-12, -16, 3), spots)
  for (const [x, y] of [[-6, -17], [-1, -15], [3, -18]]) p.fill(circle(x, y, 1.3), spots)
  p.fill(circle(17, -29, 1.2), ink)
}
function balloon(p: Pen, light: string, dark: string) {
  p.stroke('M-9 -26L-6 -12M9 -26L6 -12', ink, 1.6)
  p.shape(rect(-7, -13, 14, 11), '#a86f45')
  p.shape('M0 -88C32 -88 34 -50 9 -26H-9C-34 -50 -32 -88 0 -88z', light)
  p.fill('M0 -87C13 -80 13 -46 4 -27H-4C-13 -46 -13 -80 0 -87z', dark)
  p.fill('M-15 -83C-28 -72 -26 -46 -9 -27C-20 -48 -21 -70 -9 -86zM15 -83C28 -72 26 -46 9 -27C20 -48 21 -70 9 -86z', dark)
  p.stroke('M0 -88C32 -88 34 -50 9 -26H-9C-34 -50 -32 -88 0 -88z', ink, p.line)
}
function coins(p: Pen, list: [number, number][]) {
  for (const [x, y] of list) p.shape(circle(x, y, 3.4, 2.6), gold, 0.9)
}
function serpentHead(p: Pen, green: string, belly: string, spikes: string) {
  p.shape('M-20 6Q-24 -14 -18 -30Q-30 -26 -34 -32Q-32 -42 -18 -42Q-6 -42 -7 -24Q-8 -8 -4 6z', green)
  p.fill('M-15 4Q-18 -12 -13 -28Q-9 -10 -8 4z', belly)
  p.shape('M-14 -42l3 -9l4 11z', spikes, 1.2)
  p.shape('M-7 -30l9 -2l-8 9z', spikes, 1.2)
  p.fill(circle(-21, -36, 3), '#ffffff')
  p.fill(circle(-22, -36, 1.5), ink)
}
const hump = (x: number, h: number) => `M${x - 12} 6Q${x - 12} ${-h} ${x} ${-h}T${x + 12} 6h-8Q${x + 4} ${10 - h} ${x} ${10 - h}T${x - 4} 6z`
const tail = (x: number) => `M${x} 6Q${x} -8 ${x + 8} -8Q${x + 14} -8 ${x + 12} 6z`
function figure(p: Pen, y: number, colour: string, light: string) {
  p.at(0, y, 1, () => {
    p.union(['M-5 0l2 -16h6l2 16z', 'M-3 -14L-13 -29L-10 -31L1 -17z', 'M3 -14L13 -29L10 -31L-1 -17z'], colour)
    p.shape(circle(0, -21.5, 4.6), colour, 1.4)
    p.fill('M-3 -2l1 -13h2v13z', light)
  })
}

/** The chest of a weekly hunt. */
export function chest(p: Pen, open: boolean) {
  p.shadow(36)
  if (open) {
    p.glow(0, -20, 52, '#ffe27a', 0.95)
    p.shape('M-15 -15L-18 -31Q0 -45 18 -31L15 -15z', '#96582f')
    p.fill('M-12 -16L-14 -29Q0 -39 14 -29L12 -16z', '#5b3420')
    p.shape(circle(0, -14, 13, 4.5), gold, 1.2)
    coins(p, [[-7, -16], [0, -18], [7, -16]])
    sparks(p, [[-20, -38, 6], [21, -40, 5], [0, -52, 7]])
  } else {
    p.shape('M-16 -13Q-16 -30 0 -30T16 -13z', '#96582f')
    p.stroke('M-10 -14Q-10 -27 -8 -28M10 -14Q10 -27 8 -28', '#6b4632', 1.8)
  }
  p.shape(rect(-16, -14, 32, 15), '#a86f45')
  p.stroke('M-10 -13v13M10 -13v13', '#6b4632', 1.8)
  if (!open) p.shape(rect(-3.5, -17, 7, 8), gold, 1.2)
}

export type Rarity = 1 | 2 | 3 | 4
/** Each find as it is when common, rare, epic and legendary, standing on (0, 0). */
const draw: Record<Exclude<FindId, 'rainbow'>, (p: Pen, level: Rarity, colour: string) => void> = {
  whale(p, l) {
    if (l === 1) return p.at(0, 1, 0.72, () => { whale(p, blue, false); water(p, 36) })
    if (l === 4) p.glow(-2, -14, 62, '#ffe27a', 0.75)
    if (l >= 3) p.at(40, 7, 0.46, () => whale(p, l === 4 ? golden : { ...blue, back: '#79a9df' }, false))
    p.at(l >= 3 ? -8 : 0, 0, l === 4 ? 1.12 : 1, () => whale(p, l === 4 ? golden : blue, true))
    water(p, 36)
    if (l === 4) sparks(p, [[-46, -22, 5], [14, -38, 6], [42, -30, 4], [-30, -42, 4]])
  },
  dolphins(p, l) {
    if (l === 1) p.at(0, 1, 0.95, () => dolphin(p))
    else if (l === 2) for (const [x, y, s] of [[-14, 0, 0.9], [14, 4, 1]]) p.at(x, y, s, () => dolphin(p))
    else {
      if (l === 4) p.glow(0, -16, 60, '#ffb8e0', 0.7)
      const pink = ['#f49ac1', '#e2749f', '#fff0f7'] as const
      for (const [x, y, s, turn] of [[2, -20, 0.85, 0.12], [-25, 0, 0.9, -0.12], [23, 4, 1, 0.1]]) p.at(x, y, s, () => (l === 4 ? dolphin(p, ...pink) : dolphin(p)), turn)
      if (l === 4) sparks(p, [[-34, -34, 5], [36, -30, 6], [4, -50, 4]])
    }
    water(p, l === 1 ? 22 : 30)
  },
  serpent(p, l) {
    const green = '#4fae7b'
    if (l === 1) {
      p.at(4, 0, 0.7, () => {
        p.shape(hump(10, 12), '#7cc79a')
        serpentHead(p, '#7cc79a', '#e2f6d8', '#f7d27a')
        water(p, 30)
      })
      return
    }
    const [skin, belly, spikes] = l === 4 ? ['#f5bd2f', '#fff3c4', '#e5483d'] : l === 3 ? ['#3f9fb5', '#cdf0ee', '#c23f9a'] : [green, '#c8ecc0', '#f0b429']
    if (l === 4) p.glow(4, -16, 74, '#ffe27a', 0.7)
    p.at(l === 2 ? 0 : -12, 0, 1, () => {
      const far = l === 2 ? 34 : 60
      p.shape(tail(far), skin)
      if (l > 2) {
        p.shape(`M${far + 10} -6l10 -10l-1 12z`, spikes, 1.2)
        p.shape(hump(46, 15), skin)
        for (const [x, y] of [[20, -18], [46, -15]]) p.shape(`M${x - 4} ${y + 1}l4 -8l5 9z`, spikes, 1.2)
      }
      p.shape(hump(20, 18), skin)
      serpentHead(p, skin, belly, spikes)
      if (l > 2) p.shape('M-8 -18q12 -6 14 4q-7 -1 -13 4z', spikes, 1.2)
      if (l === 4) p.shape('M-27 -42l1 -9l5 5l4 -7l3 7l6 -4l-2 9z', '#fff3c4', 1.2)
    })
    water(p, 44)
    if (l === 4) sparks(p, [[-44, -46, 6], [18, -36, 5], [54, -24, 5]])
  },
  volcano(p, l) {
    if (l === 1) {
      p.shape(circle(0, 6, 40, 11), '#f1dca4')
      p.shape(shape([-31, 5], [-18, -18], [-9, -32], [-3, -29], [3, -32], [10, -31], [19, -15], [31, 5]), '#7d6f78')
      p.fill(shape([10, -31], [19, -15], [31, 5], [10, 5], [6, -14]), '#65596a')
      p.bright('M-8 -31L-3 -28L3 -31L9 -30Q4 -24 0 -24Q-6 -25 -8 -31z', '#ff9b3d')
      return p.at(-25, 4, 0.6, () => p.shape(circle(0, -6, 9), '#57b95f'))
    }
    const big = l >= 3
    p.shape(circle(0, 6, big ? 58 : 52, big ? 15 : 13), '#f1dca4')
    if (l === 4) p.glow(1, -62, 70, '#ff9b3d', 0.85)
    p.at(0, 0, big ? 1.12 : 1, () => {
      if (l === 4) {
        p.bright('M-9 -50Q-16 -76 -30 -84Q-10 -84 -4 -64Q-4 -86 2 -98Q8 -84 7 -64Q14 -82 32 -82Q18 -74 12 -50z', '#ff7a2b')
        p.bright('M-5 -50Q-8 -68 -14 -74Q-2 -72 0 -60Q1 -74 3 -82Q6 -72 5 -60Q10 -70 18 -72Q10 -64 8 -50z', gold)
      }
      p.shape(shape([-42, 5], [-22, -30], [-13, -54], [-6, -50], [2, -53], [9, -49], [15, -54], [24, -28], [42, 5]), l === 4 ? '#5f4b63' : '#75616e')
      p.fill(shape([15, -54], [24, -28], [42, 5], [12, 5], [8, -25]), l === 4 ? '#483850' : '#5a4a5b')
      if (p.night && l < 4) p.glow(1, -54, 46, '#ff7a2b', 0.8)
      p.bright('M-12 -53L-6 -49L2 -52L9 -48L14 -53Q12 -40 8 -36Q7 -20 3 -16Q0 -24 -2 -34Q-8 -28 -9 -20Q-14 -34 -12 -53z', '#ff7a2b')
      if (big) {
        p.bright('M-9 -26Q-14 -10 -24 5H-15Q-8 -10 -5 -24zM5 -22Q8 -8 20 5H28Q18 -8 10 -34z', '#ff7a2b')
        p.bright('M-8 -22Q-12 -8 -20 5H-17Q-9 -8 -7 -20zM7 -20Q11 -8 22 5H25Q14 -8 9 -28z', gold)
      }
      p.bright('M-8 -48L2 -49L9 -46Q5 -38 3 -28Q0 -38 -5 -40z', gold)
    })
    p.at(big ? -44 : -34, 4, 0.7, () => p.shape(circle(0, -6, 9), '#57b95f'))
    if (big) p.at(46, 5, 0.55, () => p.shape(circle(0, -6, 9), '#57b95f'))
    if (l === 4) for (const [x, y, r] of [[-34, -72, 3], [36, -70, 3.4], [-22, -100, 2.4], [22, -102, 2.8]]) p.bright(circle(x, y, r), '#ff9b3d')
  },
  turtle(p, l) {
    if (l === 4) {
      p.glow(0, -18, 48, '#ffe27a', 0.7)
      p.at(0, 0, 1.55, () => turtle(p, '#e2a52a', '#ffe08a', '#b87818'))
      // It carries a small island of its own.
      water(p, 36)
      p.shape('M-13 -26Q-11 -35 0 -35T13 -26Q0 -22 -13 -26z', '#8fd35f', 1.5)
      p.shape('M-2 -33Q0 -42 4 -50L7 -49Q4 -41 2 -33z', '#b98352', 1.4)
      for (const [x, y] of [[-12, -47], [18, -47], [-6, -58], [15, -58]]) p.shape(`M5 -50Q${(x + 5) / 2} ${y - 5} ${x} ${y}Q${(x + 5) / 2} ${y + 2} 5 -50z`, '#57b95f', 1.3)
      return sparks(p, [[-28, -30, 5], [30, -28, 4], [-20, -52, 4]])
    }
    if (l === 1) {
      p.at(0, 0, 0.62, () => turtle(p, '#63b087', '#a9dc95', '#3f8f6b'))
      return water(p, 15, 3)
    }
    if (l === 2) {
      turtle(p)
      return water(p, 20)
    }
    p.at(-5, -1, 1.2, () => turtle(p))
    p.at(24, 5, 0.5, () => turtle(p, '#63b087', '#a9dc95', '#3f8f6b'))
    p.at(-28, 4, 0.42, () => turtle(p, '#63b087', '#a9dc95', '#3f8f6b'))
    water(p, 34)
  },
  gold(p, l) {
    // It lies on a sandbank of its own.
    const bank = [0, 22, 27, 38, 58][l]
    p.fill(circle(0, 5, bank + 5, bank * 0.27 + 4), '#c4f1f4')
    p.shape(circle(0, 4, bank, bank * 0.27), '#f6dfa2')
    if (p.light > 0.2) p.glow(0, -12, l === 4 ? 46 : 14 + l * 6, '#ffe27a', 0.6)
    if (l === 1) return coins(p, [[-8, -1], [0, -1], [8, -1], [-4, -5], [4, -5], [0, -9]])
    const chest = () => {
      p.shape('M-15 -14Q-14 -30 0 -30T15 -14z', '#96582f')
      p.fill(circle(0, -14, 12, 4), gold)
      coins(p, [[-7, -16], [0, -18], [7, -16]])
      p.shape(rect(-15, -13, 30, 14), '#a86f45')
      p.shape(rect(-3, -13, 6, 7), gold, 1.1)
      p.stroke('M-10 -13v14M10 -13v14', '#6b4632', 1.8)
    }
    if (l === 2) return chest()
    if (l === 4) {
      // A small dragon sleeps around it.
      p.shape('M-10 -20Q-22 -46 -44 -42Q-36 -36 -37 -28Q-30 -31 -26 -24Q-20 -26 -14 -14z', '#c23f5a')
      p.shape('M10 -20Q22 -46 44 -42Q36 -36 37 -28Q30 -31 26 -24Q20 -26 14 -14z', '#c23f5a')
      p.at(0, -6, 0.95, chest)
    } else chest()
    coins(p, [[-24, 0], [-18, 1], [19, 1], [25, 0], [-21, -4], [22, -4]])
    p.shape('M-12 4l-2 -8l4 3l3 -5l3 5l4 -3l-2 8z', '#ffe27a', 1.2)
    p.fill(circle(-7, 1.5, 1.3), '#e5483d')
    p.shape('M8 5l-4 -4l3 -4h5l3 4z', '#58c5e3', 1.1)
    if (l === 3) return
    p.shape('M-31 2Q-42 -2 -44 -14L-49 -11L-46 -24L-36 -16L-40 -15Q-37 -6 -27 -4Q-12 3 6 4Q24 5 30 -3Q34 -10 44 -8Q42 13 6 13Q-18 13 -31 2z', '#e5647a')
    p.stroke('M-24 5q3 -2 3 -5M-12 9q2 -2 1 -5M2 11q1 -3 0 -5M17 10q0 -3 -2 -5', '#ffc1cf', 1.6)
    p.shape('M22 -6Q20 -18 33 -19Q48 -19 50 -8Q50 0 38 0Q25 1 22 -6z', '#e5647a')
    p.shape('M27 -16l-2 -9l7 6zM36 -18l3 -9l4 9z', gold, 1.2)
    p.stroke('M33 -10q3 2.500 6 0', ink, 1.8)
    p.fill(circle(46, -8, 1.1), ink)
    sparks(p, [[-16, -38, 5], [18, -40, 6], [0, -48, 4]])
  },
  deer(p, l) {
    if (l === 1) {
      p.shadow(20)
      return p.at(0, 0, 0.72, () => deer(p, 0, '#d9a066', '#c98b52'))
    }
    p.shadow(30)
    if (l === 2) return deer(p, 1)
    if (l === 4) {
      p.glow(12, -34, 46, '#bdf3ff', 0.8)
      p.at(-2, 0, 1.12, () => deer(p, 2, '#fbf7ff', '#e2dcf0', '#cfe8ff', gold))
      return sparks(p, [[-14, -40, 5], [36, -30, 5], [14, -66, 5], [-24, -18, 4]])
    }
    p.at(-25, 3, 0.55, () => deer(p, 0, '#d9a066', '#c98b52'))
    p.at(5, 0, 1.06, () => deer(p, 2, '#b8763e', '#a3683a', '#fff4e0', '#f3dcb0'))
  },
  stones(p, l) {
    const back: [number, number, number][] = [[-20, -7, 20], [0, -10, 22], [20, -7, 20]]
    const front: [number, number, number][] = [[-25, 4, 17], [-8, 8, 13], [11, 8, 15], [26, 3, 18]]
    const stand = ([x, y, h]: [number, number, number], c: string) => {
      p.shape(`M${x - 5} ${y}l1 ${-h}q4 -4 8 0l1 ${h}z`, c)
      p.fill(circle(x - 1, y - 1, 3.5, 2), '#7cb86a')
    }
    if (l === 1) {
      stand([-9, 0, 17], '#a39aa8')
      stand([5, 3, 13], '#bdb4c0')
      p.shape('M12 5q1 -5 7 -5h8q4 3 1 6z', '#bdb4c0')
      return
    }
    if (l === 4) p.shape(circle(0, 0, 36, 13), '#6b5f8f')
    for (const s of back) stand(s, l === 4 ? '#8f86ad' : '#a39aa8')
    p.shape('M-24 -28l23 -4l1 5l-23 4z', l === 4 ? '#a9a0c4' : '#bdb4c0')
    if (l >= 3) p.shape('M1 -32l23 4l-1 5l-23 -4z', l === 4 ? '#a9a0c4' : '#bdb4c0')
    if (l === 2) return stand(front[0], '#bdb4c0'), stand(front[3], '#bdb4c0')
    if (l === 4) {
      p.glow(0, -14, 50, '#7ff0e0', 0.85)
      p.bright('M-9 0L-5 -46H5L9 0Q0 5 -9 0z', '#c9fff4')
    }
    for (const s of front) stand(s, l === 4 ? '#a9a0c4' : '#bdb4c0')
    if (l === 4) {
      for (const [x, y] of [[-25, -5], [-8, 1], [11, 0], [26, -7]]) p.bright(`M${x} ${y - 5}l2.500 3.500l-2.500 3.500l-2.500 -3.500z`, '#7ff0e0')
      sparks(p, [[-16, -42, 5], [17, -40, 5], [0, -54, 5]])
    }
  },
  statue(p, l, colour) {
    p.shadow(l === 1 ? 28 : 34)
    if (l === 1) {
      // Still a block of stone, behind the scaffolding.
      p.shape(rect(-11, -8, 22, 9), stone)
      p.shape('M-7 -8l1 -20l5 -4l7 3l1 21z', '#e4dccf')
      p.stroke('M-2 -26l3 6l-2 5', '#a99c93', 1.3)
      p.stroke('M-15 0V-34M15 0V-34M-17 -14H17M-17 -27H17', ink, 4)
      p.stroke('M-15 0V-34M15 0V-34M-17 -14H17M-17 -27H17', '#c98b52', 1.8)
      return
    }
    const high = l === 2 ? 0 : 6
    p.shape(rect(-13 - high / 2, -10, 26 + high, 11), stone)
    p.shape(rect(-9 - high / 3, -16 - high, 18 + (high * 2) / 3, 7 + high), '#e4dccf')
    if (l >= 3) p.fill(rect(-5, -13 - high / 2, 10, 5), colour)
    if (l === 4) {
      p.glow(0, -44, 48, '#ffe27a', 0.85)
      p.stroke('M-17 -44l-8 -2M-15 -56l-7 -6M17 -44l8 -2M15 -56l7 -6M0 -70v-8', gold, 2.2)
    }
    const [body, light] = l === 2 ? ['#b8753f', '#dca070'] : l === 3 ? ['#b9c6d4', '#f1f6fb'] : ['#f5bd2f', '#ffe27a']
    figure(p, -16 - high, body, light)
    if (l === 3) p.shape(circle(0, -57, 4), '#f1f6fb', 1.2)
    if (l === 4) p.shape('M-7 -61l4 3l3 -5l3 5l4 -3l-2 8h-10z', gold, 1.2)
  },
  balloon(p, l, colour) {
    if (l === 1) return p.at(0, 0, 0.74, () => balloon(p, '#fff4dc', mix(colour, '#ffffff', 0.45)))
    if (l === 4) p.glow(0, -56, 62, '#ffe27a', 0.8)
    if (l >= 3) {
      p.at(-34, -30, 0.42, () => balloon(p, '#fff4dc', l === 4 ? '#e5483d' : '#57b95f'))
      p.at(35, -14, 0.46, () => balloon(p, '#fff4dc', l === 4 ? '#8a4fd0' : '#f0b429'))
    }
    if (l === 4) balloon(p, '#fff3c4', '#f0b429')
    else balloon(p, '#fff4dc', colour)
    if (l >= 3) {
      p.stroke('M-19 -39Q0 -31 19 -39', ink, 1.3)
      for (const [x, y] of [[-13, -37], [-4, -35], [5, -35], [13, -37]]) p.shape(`M${x - 3} ${y}h6l-3 6z`, ['#e5483d', '#4f8fb8', '#57b95f', '#c23f9a'][(x + 13) % 4], 0.8)
    }
    if (l === 4) sparks(p, [[-30, -84, 6], [30, -82, 5], [0, -101, 5]])
  },
}
const stone = '#cfc4b8'

export const wonder = (p: Pen, id: Exclude<FindId, 'rainbow'>, level: number, colour: string) => draw[id](p, Math.min(4, Math.max(1, level)) as Rarity, colour)

export function rainbow(p: Pen, r: number, level: number) {
  const { g } = p
  const arc = (r: number, strength: number, colours: string[]) => {
    g.globalAlpha = strength * (0.4 + 0.6 * p.light)
    colours.forEach((c, i) => {
      g.beginPath()
      g.arc(0, 0, r - i * r * 0.045, Math.PI, 0)
      g.lineWidth = r * 0.047
      g.lineCap = 'butt'
      g.strokeStyle = p.tone(c)
      g.stroke()
    })
  }
  const all = ['#ff6f6f', '#ffb04d', '#ffe66b', '#7bd67e', '#64b9f2', '#a58cf0']
  g.save()
  if (level >= 4) p.glow(0, -r * 0.45, r * 1.15, '#fff1b0', 0.55)
  arc(level === 1 ? r * 0.8 : r, level === 1 ? 0.42 : level >= 4 ? 0.95 : 0.75, level === 1 ? all.slice(1, 5) : all)
  if (level >= 3) arc(r * 0.64, level >= 4 ? 0.8 : 0.45, all.toReversed())
  g.restore()
  if (level >= 4) {
    const s = r / 40
    sparks(p, [[-0.75, -0.8, 5], [0.72, -0.84, 5], [0, -1.12, 6], [-0.3, -0.3, 3], [0.3, -0.36, 3.5]].map(([x, y, z]): [number, number, number] => [x * r, y * r, z * s ** 0.6]))
  }
}
