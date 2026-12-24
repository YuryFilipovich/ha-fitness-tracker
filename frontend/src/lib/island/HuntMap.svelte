<script lang="ts">
  import { corners, flat, plots, random, range, type Hunt, type Plan } from './island'
  import { circle, ink, Pen, rect } from './pen'
  import { chest } from './wonders'

  /** A treasure map of the person's own island. The trail fills up as the week goes on. */
  let { plan, day, hunt, colour }: { plan: Plan; day: number; hunt: Hunt; colour: string } = $props()

  let width = $state(0)
  const height = $derived(Math.round(Math.min(240, width * 0.56)))
  let canvas: HTMLCanvasElement

  $effect(() => {
    const g = canvas.getContext('2d')
    if (!g || !width) return
    const ratio = Math.min(2, window.devicePixelRatio || 1)
    canvas.width = width * ratio
    canvas.height = height * ratio
    g.setTransform(ratio, 0, 0, ratio, 0, 0)
    const p = new Pen(g, 1, 0, 1.6)
    const [brown, faint] = ['#7a5230', '#c9a66b']
    const rnd = random(plan.island.seed + Math.round(Date.parse(hunt.week) / 604_800_000))

    // Old paper with worn edges.
    const edge: [number, number][] = []
    const wear = () => 5 + rnd() * 5
    for (let i = 0; i < 24; i++) edge.push([(i / 24) * width, wear()])
    for (let i = 0; i < 10; i++) edge.push([width - wear(), (i / 10) * height])
    for (let i = 0; i < 24; i++) edge.push([width - (i / 24) * width, height - wear()])
    for (let i = 0; i < 10; i++) edge.push([wear(), height - (i / 10) * height])
    const paper = `M${edge.map((e) => e.join(' ')).join('L')}z`
    p.shape(paper, '#f3dfb0', 1)
    g.save()
    g.clip(new Path2D(paper))
    for (let i = 0; i < 7; i++) p.fill(circle(rnd() * width, rnd() * height, 14 + rnd() * 34, 8 + rnd() * 18), '#ecd39b')

    const { edge: coast } = plan.coast(day)
    const [xs, ys] = [0, 1].map((k) => Array.from(coast, (r, i) => (k ? Math.sin((i / corners) * Math.PI * 2) * flat : Math.cos((i / corners) * Math.PI * 2)) * r))
    const [left, right, top, bottom] = [Math.min(...xs), Math.max(...xs), Math.min(...ys), Math.max(...ys)]
    const scale = Math.min((width - 56) / (right - left), (height - 44) / (bottom - top))
    const [ox, oy] = [width / 2 - ((left + right) / 2) * scale, height / 2 - ((top + bottom) / 2) * scale]
    const line = `M${xs.map((x, i) => `${ox + x * scale} ${oy + ys[i] * scale}`).join('L')}z`
    p.stroke(line, '#dfc48b', 12)
    p.fill(line, '#f8ebc8')
    p.stroke(line, brown, 2)
    const at = (x: number, y: number) => ({ x: ox + x * plan.size(day) * scale, y: oy + y * plan.size(day) * flat * scale })
    const hill = at(range.x, range.y + 0.12)
    for (const [dx, h] of [[-24, 18], [22, 16], [0, 28]]) p.at(hill.x + dx, hill.y, 1, () => { p.fill(`M${-h * 0.8} 0L0 ${-h}L${h * 0.8} 0z`, '#f8ebc8'); p.stroke(`M${-h * 0.8} 0L0 ${-h}L${h * 0.8} 0M0 ${-h}l3 ${h * 0.45}`, brown, 1.6) })
    p.at(width - 30, 32, 1, () => { p.stroke('M0 -13V13M-13 0H13', faint, 1.5); p.fill('M0 -15L4 0H-4z', '#c0392b'); p.fill('M0 15L4 0H-4z', brown) })

    // From a landing place at the coast to the cross, another way each week.
    const side = rnd() < 0.5 ? -1 : 1
    const start = at(side * 0.62, 0.28 + rnd() * 0.12)
    const end = at(-side * (0.2 + rnd() * 0.3), 0.12 + rnd() * 0.4)
    const [b, c] = [at(side * (0.3 + rnd() * 0.2), -0.12 + rnd() * 0.1), at(-side * 0.02, 0.72 - rnd() * 0.12)]
    const point = (t: number) => {
      const u = 1 - t
      const mixed = (k: 'x' | 'y') => u ** 3 * start[k] + 3 * u * u * t * b[k] + 3 * u * t * t * c[k] + t ** 3 * end[k]
      return { x: mixed('x'), y: mixed('y') }
    }
    for (const t of plan.things.filter((t) => t.type === 'plant' && t.sort !== 'flowers').filter((_, i) => i % 5 === 0).slice(0, plots * 2)) {
      const s = at(t.x, t.y)
      p.stroke(`M${s.x} ${s.y}v-4m-3.500 0a3.500 4 0 1 1 7 0z`, faint, 1.4)
    }
    const share = hunt.done ? 1 : Math.min(1, hunt.amount / hunt.target)
    const dots = 26
    for (let i = 0; i < dots; i++) {
      const [s, next] = [point((i + 0.5) / (dots + 1)), point((i + 0.9) / (dots + 1))]
      const walked = (i + 1) / dots <= share + 1e-9
      p.at(s.x, s.y, 1, () => (walked ? p.shape(rect(-4.5, -2, 9, 4), colour, 0.9) : p.fill(rect(-3.5, -1.2, 7, 2.4), brown)), Math.atan2(next.y - s.y, next.x - s.x))
    }
    p.shape(circle(start.x, start.y, 4.5), '#f8ebc8', 1.2)
    if (hunt.done) p.at(end.x, end.y + 8, 1.05, () => chest(p, hunt.opened))
    else {
      const x = `M${end.x - 8} ${end.y - 7}L${end.x + 8} ${end.y + 7}M${end.x + 8} ${end.y - 7}L${end.x - 8} ${end.y + 7}`
      p.stroke(x, ink, 7.5)
      p.stroke(x, '#d8392b', 4.5)
      const here = point((share * dots) / (dots + 1))
      p.shape(`M${here.x} ${here.y}c-9 -10 -8 -20 0 -20s9 10 0 20z`, colour, 1.3)
      p.fill(circle(here.x, here.y - 13, 2.6), '#ffffff')
    }
    g.restore()
  })
</script>

<div bind:clientWidth={width}><canvas bind:this={canvas} style:height="{height}px" aria-hidden="true"></canvas></div>

<style>
  div {
    min-height: 120px;
  }
  canvas {
    display: block;
    width: 100%;
  }
</style>
