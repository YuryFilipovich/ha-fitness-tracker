<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import Icon from '../Icon.svelte'
  import { distance } from '../units.svelte'
  import { between, latitude, loadPiece, mercator, metresPerUnit, pieceAt, place, stretch, type Label, type Piece, type Route, type Way } from './journey'

  let { route, way, metres, today, from, colour, shared, picked = $bindable() }: {
    route: Route
    way: Way
    metres: number
    /** The part of `metres` that was walked today. */
    today: number
    /** Where the marker was when it was last seen. It walks on from there. */
    from: number
    colour: string
    shared: boolean
    /** The stop that is described, as a number in the list. */
    picked: number | null
  } = $props()

  // The view: the middle of the map in units of the projection, and pixels per unit.
  let view = { x: 0, y: 0, scale: 1 }
  let width = $state(0)
  let height = $state(0)
  let canvas: HTMLCanvasElement
  let box: HTMLDivElement
  let marker = $state({ x: 0, y: 0 })
  let large = $state(false)
  let hint = $state(false)
  let shown = untrack(() => from)
  // Each part of the way twice: every point for a close look, and one per kilometre for
  // the whole route, where more could not be told apart and would only be slow.
  type Part = { fine: Path2D; coarse: Path2D }
  const part = (from: number, to: number): Part => ({ fine: stretch(way, from, to), coarse: stretch(way, from, to, 1000) })
  let done: Part | null = null
  let recent: Part | null = null
  const whole = $derived(part(0, route.length))
  const stops = $derived(route.stops.map((s) => ({ ...s, ...place(way, s.at) })))
  const pieces = new Map<string, Piece>()

  const calm = matchMedia('(prefers-reduced-motion: reduce)')
  /** Metres per pixel at which the detailed map appears: earlier on a phone, which shows less of it at once. */
  const detail = () => Math.min(450, Math.max(300, 270_000 / width))

  const smallest = () =>
    Math.max(width / (way.box.right - way.box.left), height / (way.box.top - way.box.bottom))
  const largest = (y: number) => metresPerUnit(y) / 12

  function clamp(v: typeof view) {
    const scale = Math.min(Math.max(v.scale, smallest()), largest(v.y))
    const [w, h] = [width / scale / 2, height / scale / 2]
    return {
      x: Math.min(Math.max(v.x, way.box.left + w), way.box.right - w),
      y: Math.min(Math.max(v.y, way.box.bottom + h), way.box.top - h),
      scale,
    }
  }

  let frame = 0
  function redraw() {
    frame ||= requestAnimationFrame(() => {
      frame = 0
      paint()
    })
  }

  let flight = 0
  function fly(to: typeof view, time = 700) {
    cancelAnimationFrame(flight)
    const [a, b] = [view, clamp(to)]
    if (calm.matches || time === 0) {
      view = b
      redraw()
      return
    }
    const start = performance.now()
    const step = (now: number) => {
      const t = Math.min(1, Math.max(0, (now - start) / time))
      const e = t < 0.5 ? 4 * t ** 3 : 1 - (2 - 2 * t) ** 3 / 2
      const scale = a.scale * (b.scale / a.scale) ** e
      // Moving in step with the zoom keeps the way in sight.
      const m = Math.abs(a.scale / b.scale - 1) < 0.01 ? e : (1 / a.scale - 1 / scale) / (1 / a.scale - 1 / b.scale)
      view = { x: a.x + (b.x - a.x) * m, y: a.y + (b.y - a.y) * m, scale }
      redraw()
      if (t < 1) flight = requestAnimationFrame(step)
    }
    flight = requestAnimationFrame(step)
  }

  /** The view that shows a part of the way, with room around it. */
  function around(start: number, end: number) {
    let [left, right, bottom, top] = [Infinity, -Infinity, Infinity, -Infinity]
    const add = (p: { x: number; y: number }) => {
      left = Math.min(left, p.x)
      right = Math.max(right, p.x)
      bottom = Math.min(bottom, p.y)
      top = Math.max(top, p.y)
    }
    add(place(way, start))
    add(place(way, end))
    for (let i = 0; i < way.at.length; i++) if (way.at[i] > start && way.at[i] < end) add({ x: way.x[i], y: way.y[i] })
    // More room above for the marker and below for the buttons, and names beside the ends.
    const scale = Math.min((width - Math.min(180, width * 0.3)) / (right - left || 1e-6), (height - 160) / (top - bottom || 1e-6))
    return { x: (left + right) / 2 + 12 / scale, y: (bottom + top) / 2 - 10 / scale, scale }
  }
  const whereYouAre = () => {
    const { last, next, index } = between(route.stops, metres)
    return next ? around(last.at, next.at) : around(route.stops[index - 1].at, last.at)
  }
  export const showAll = () => fly(around(0, route.length))
  export const showMarker = () => fly(whereYouAre())
  export function showStop(index: number) {
    const s = stops[index]
    picked = index
    fly({ x: s.x, y: s.y, scale: Math.max(view.scale, metresPerUnit(s.y) / 60) })
  }
  const zoom = (factor: number) => fly({ ...view, scale: view.scale * factor }, 250)

  /** Changes the scale so that the point under (px, py) stays where it is. */
  function zoomAt(factor: number, px: number, py: number) {
    const x = view.x + (px - width / 2) / view.scale
    const y = view.y - (py - height / 2) / view.scale
    const scale = Math.min(Math.max(view.scale * factor, smallest()), largest(view.y))
    view = clamp({ x: x - (px - width / 2) / scale, y: y + (py - height / 2) / scale, scale })
    redraw()
  }
  function pan(dx: number, dy: number) {
    view = clamp({ ...view, x: view.x - dx / view.scale, y: view.y + dy / view.scale })
    redraw()
  }

  const screen = (p: { x: number; y: number }) => ({
    x: (p.x - view.x) * view.scale + width / 2,
    y: (view.y - p.y) * view.scale + height / 2,
  })

  function paint() {
    const g = canvas?.getContext('2d')
    if (!g || !width || !height) return
    const ratio = window.devicePixelRatio || 1
    if (canvas.width !== Math.round(width * ratio) || canvas.height !== Math.round(height * ratio)) {
      canvas.width = Math.round(width * ratio)
      canvas.height = Math.round(height * ratio)
    }
    const style = getComputedStyle(box)
    const c = (name: string) => style.getPropertyValue(name).trim()
    const s = view.scale
    const inMetres = metresPerUnit(view.y) / s
    const detailed = inMetres < detail()
    const ways = () => g.setTransform(s * ratio, 0, 0, -s * ratio, (width / 2 - view.x * s) * ratio, (height / 2 + view.y * s) * ratio)
    const fill = (path: Path2D, colour: string) => {
      g.fillStyle = colour
      g.fill(path, 'evenodd')
    }
    const line = (path: Path2D, colour: string, w: number) => {
      g.strokeStyle = colour
      g.lineWidth = w / s
      g.stroke(path)
    }

    g.setTransform(ratio, 0, 0, ratio, 0, 0)
    g.fillStyle = c('--map-water')
    g.fillRect(0, 0, width, height)
    g.lineCap = g.lineJoin = 'round'
    ways()
    fill(way.land, c('--map-land'))
    fill(way.lakes, c('--map-water'))
    line(way.rivers, c('--map-water'), 1.4)

    const labels: { list: Label[]; size: number; colour: string }[] = []
    if (detailed) {
      const h = { x: width / s / 2, y: height / s / 2 }
      const [i0, i1] = [view.x - h.x, view.x + h.x].map((x) => Math.floor(x / way.cell[0]))
      const [j0, j1] = [view.y - h.y, view.y + h.y].map((y) => Math.floor(latitude(y) / way.cell[1]))
      const seen: Piece[] = []
      for (const name of way.cells) {
        const [i, j] = name.split('_').map(Number)
        if (i < i0 || i > i1 || j < j0 || j > j1) continue
        const piece = pieces.get(name)
        if (piece) seen.push(piece)
        else void want(name)
      }
      // Each kind goes over all pieces, so that no piece covers a neighbour's edge.
      for (const p of seen) fill(p.edge, c('--map-near'))
      for (const p of seen) fill(p.forest, c('--map-forest'))
      for (const p of seen) fill(p.town, c('--map-town'))
      for (const p of seen) fill(p.water, c('--map-water'))
      for (const p of seen) line(p.rivers, c('--map-water'), Math.min(3, 110 / inMetres))
      const road = c('--map-road')
      if (inMetres < 90) for (const p of seen) line(p.secondary, road, Math.min(1.6, 45 / inMetres))
      for (const p of seen) line(p.primary, road, Math.min(2.4, 80 / inMetres + 0.4))
      for (const p of seen) line(p.main, road, Math.min(4, 130 / inMetres + 0.8))
      labels.push({ list: seen.flatMap((p) => p.places).filter((p) => p.rank < (inMetres < 45 ? 300 : 200)).sort((a, b) => a.rank - b.rank), size: 12, colour: c('--muted') })
    }
    line(way.borders, c('--muted'), 1)

    const exact = inMetres < 700 ? 'fine' : 'coarse'
    line(whole[exact], c('--surface'), 7)
    line(whole[exact], c('--muted'), 3.5)
    if (shown > 0 && done) {
      line(done[exact], c('--surface'), 8)
      line(done[exact], c('--steps'), 5)
      if (recent) line(recent[exact], c('--good'), 5)
    }

    g.setTransform(ratio, 0, 0, ratio, 0, 0)
    const passed = between(route.stops, shown).index
    const dots = stops.map((p) => screen(p))
    dots.forEach((p, i) => {
      const end = i === 0 || i === dots.length - 1
      g.beginPath()
      g.arc(p.x, p.y, end ? 6.5 : 4.5, 0, 7)
      g.fillStyle = i <= passed ? c('--steps') : c('--surface')
      g.strokeStyle = i <= passed ? c('--surface') : c('--text')
      g.lineWidth = 2
      g.fill()
      g.stroke()
    })

    // Names never cover each other: the important ones choose their place first.
    const m = screen(place(way, shown))
    const taken: [number, number, number, number][] = [
      [m.x - 18, m.y - 46, m.x + 18, m.y + 4],
      [width - 64, 0, width, 164], // the buttons
      [0, height - 84, 236, height - 24],
    ]
    const font = c('--font')
    const write = (name: string, x: number, y: number, size: number, weight: number, colour: string, gap: number) => {
      if (x < -80 || y < -20 || x > width + 80 || y > height + 20) return
      g.font = `${weight} ${size}px ${font}`
      const w = g.measureText(name).width
      const at = gap
        ? [[x + gap, y], [x - gap - w, y], [x - w / 2, y - gap - size * 0.6], [x - w / 2, y + gap + size * 0.7]]
        : [[x - w / 2, y]]
      for (const [left, middle] of at) {
        const area: [number, number, number, number] = [left - 3, middle - size * 0.65, left + w + 3, middle + size * 0.65]
        if (left < 4 || left + w > width - 4 || taken.some((t) => area[0] < t[2] && area[2] > t[0] && area[1] < t[3] && area[3] > t[1])) continue
        taken.push(area)
        g.textBaseline = 'middle'
        g.strokeStyle = c('--map-land')
        g.lineWidth = 3.5
        g.strokeText(name, left, middle)
        g.fillStyle = colour
        g.fillText(name, left, middle)
        return
      }
    }
    const last = stops.length - 1
    const order = stops.map((_, i) => i).sort((a, b) => rank(a) - rank(b))
    function rank(i: number) {
      return i === picked ? 0 : i === 0 || i === last ? 1 : i === passed + 1 || i === passed ? 2 : 3
    }
    for (const i of order) write(stops[i].name, dots[i].x, dots[i].y, 13, 650, c('--text'), 10)
    const own = new Set(stops.map((p) => p.name))
    const small = c('--muted')
    if (inMetres > 80) labels.push({ list: way.cities, size: 11.5, colour: small })
    if (!detailed) {
      for (const p of way.countries) {
        const at = screen(p)
        write(p.name.toUpperCase(), at.x, at.y, 11, 500, small, 0)
      }
    }
    for (const { list, size, colour } of labels) {
      for (const p of list) {
        if (own.has(p.name)) continue // also when two lists have it
        const at = screen(p)
        if (at.x < 0 || at.y < 0 || at.x > width || at.y > height) continue
        own.add(p.name)
        write(p.name, at.x, at.y, size, p.rank < 100 && detailed ? 600 : 400, colour, 0)
      }
    }
    marker = m
  }

  async function want(name: string) {
    if (waiting.has(name)) return
    waiting.add(name)
    try {
      pieces.set(name, await loadPiece(`${route.id}/${name}`))
      redraw()
    } catch {
      setTimeout(() => waiting.delete(name), 5000) // the simple map stays; asked for again when the map moves
    }
  }
  const waiting = new Set<string>()

  function walkTo(m: number) {
    shown = m
    const before = Math.max(0, metres - today)
    done = part(0, m)
    recent = m > before ? part(before, m) : null
  }

  // The first look, once the size is known. Later sizes keep the middle.
  let started = false
  $effect(() => {
    if (!width || !height) return
    untrack(() => {
      if (!started) {
        started = true
        view = clamp(whereYouAre())
        walkTo(shown)
      }
      view = clamp(view)
      paint()
    })
  })

  // The marker walks to its place, also when it moves while the page is open.
  $effect(() => {
    const to = metres
    void today
    return untrack(() => {
      const start = shown
      if (calm.matches || Math.abs(to - start) < 1) {
        walkTo(to)
        redraw()
        return
      }
      let id = 0
      const begin = performance.now() + 500
      const step = (now: number) => {
        const t = Math.min(1, Math.max(0, (now - begin) / 1800))
        walkTo(t === 1 ? to : start + (to - start) * (1 - (1 - t) ** 3))
        redraw()
        if (t < 1) id = requestAnimationFrame(step)
      }
      id = requestAnimationFrame(step)
      return () => cancelAnimationFrame(id)
    })
  })
  $effect(() => {
    void picked
    void whole
    redraw()
  })

  onMount(() => {
    const light = matchMedia('(prefers-color-scheme: light)')
    light.addEventListener('change', redraw)
    void document.fonts?.ready.then(redraw)
    return () => {
      light.removeEventListener('change', redraw)
      cancelAnimationFrame(frame)
      cancelAnimationFrame(flight)
    }
  })

  // Fingers. One finger scrolls the page, as anywhere else, and two move the map. On the
  // large map there is no page to scroll, so one is enough.
  let last: { x: number; y: number; apart: number } | null = null
  let moved = 0
  let hintTimer: ReturnType<typeof setTimeout>
  const touches = (node: HTMLElement) => {
    const middle = (e: TouchEvent) => {
      const r = node.getBoundingClientRect()
      const [a, b = a] = e.touches
      return {
        x: (a.clientX + b.clientX) / 2 - r.left,
        y: (a.clientY + b.clientY) / 2 - r.top,
        apart: Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY),
      }
    }
    const start = (e: TouchEvent) => {
      cancelAnimationFrame(flight)
      if (e.touches.length === 1) moved = 0
      last = middle(e)
    }
    const move = (e: TouchEvent) => {
      const now = middle(e)
      moved += last ? Math.hypot(now.x - last.x, now.y - last.y) : 0
      if (e.touches.length === 1 && !large) {
        if (moved > 30 && !hint) {
          hint = true
          clearTimeout(hintTimer)
          hintTimer = setTimeout(() => (hint = false), 1500)
        }
        return
      }
      e.preventDefault()
      hint = false
      if (last) {
        pan(now.x - last.x, now.y - last.y)
        if (last.apart && now.apart) zoomAt(now.apart / last.apart, now.x, now.y)
      }
      last = now
    }
    const end = (e: TouchEvent) => (last = e.touches.length ? middle(e) : null)
    // Only with Ctrl or ⌘, or on the large map, so that scrolling past does not get stuck.
    const wheel = (e: WheelEvent) => {
      if (!large && !e.ctrlKey && !e.metaKey) return
      e.preventDefault()
      cancelAnimationFrame(flight)
      zoomAt(Math.exp(-Math.min(Math.max(e.deltaY * (e.deltaMode ? 20 : 1), -120), 120) / 300), e.offsetX, e.offsetY)
    }
    node.addEventListener('touchstart', start, { passive: true })
    node.addEventListener('touchmove', move, { passive: false })
    node.addEventListener('touchend', end)
    node.addEventListener('touchcancel', end)
    node.addEventListener('wheel', wheel, { passive: false })
    return () => clearTimeout(hintTimer)
  }

  let dragging = $state(false)
  function mouse(e: PointerEvent) {
    if (e.pointerType !== 'mouse' || e.button !== 0) return
    cancelAnimationFrame(flight)
    dragging = true
    moved = 0
    canvas.setPointerCapture(e.pointerId)
  }
  function drag(e: PointerEvent) {
    if (!dragging) return
    moved += Math.hypot(e.movementX, e.movementY)
    pan(e.movementX, e.movementY)
  }
  function click(e: MouseEvent) {
    if (moved > 8) return
    let best = 24
    let found: number | null = null
    stops.forEach((p, i) => {
      const at = screen(p)
      const away = Math.hypot(at.x - e.offsetX, at.y - e.offsetY)
      if (away < best) [best, found] = [away, i]
    })
    picked = found
  }
  function keys(e: KeyboardEvent) {
    const step = 80
    const action = {
      ArrowLeft: () => pan(step, 0),
      ArrowRight: () => pan(-step, 0),
      ArrowUp: () => pan(0, step),
      ArrowDown: () => pan(0, -step),
      '+': () => zoom(1.6),
      '=': () => zoom(1.6),
      '-': () => zoom(1 / 1.6),
    }[e.key]
    if (!action || e.ctrlKey || e.metaKey) return
    e.preventDefault()
    action()
  }
  const about = $derived(picked === null ? null : stops[picked])
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && large && (large = false)} />

<div data-part="journey-map" class={['map', { large }]} bind:this={box} bind:clientWidth={width} bind:clientHeight={height}>
  <!-- The list of stops says the same in words. -->
  <canvas
    bind:this={canvas}
    {@attach touches}
    class={{ dragging }}
    tabindex="0"
    aria-label="Map of {route.name}. {distance(metres)} of {distance(route.length)} done."
    data-metres={Math.round(metres)}
    onpointerdown={mouse}
    onpointermove={drag}
    onpointerup={() => (dragging = false)}
    onpointercancel={() => (dragging = false)}
    onclick={click}
    ondblclick={(e) => zoomAt(2, e.offsetX, e.offsetY)}
    onkeydown={keys}
  ></canvas>
  <div class="marker" style:transform="translate({marker.x}px, {marker.y}px)" style:--c={colour} aria-hidden="true">
    <svg width="36" height="44" viewBox="0 0 36 44">
      <path d="M18 43C18 43 33 28 33 17A15 15 0 0 0 3 17C3 28 18 43 18 43z" />
    </svg>
    <span><Icon name={shared ? 'together' : 'steps'} size={18} /></span>
  </div>

  <div class="tools">
    <button type="button" onclick={() => zoom(2)} aria-label="Zoom in">+</button>
    <button type="button" onclick={() => zoom(0.5)} aria-label="Zoom out">−</button>
    <button type="button" onclick={() => (large = !large)} aria-label={large ? 'Smaller map' : 'Larger map'} aria-pressed={large}>
      <Icon name={large ? 'shrink' : 'grow'} size={20} />
    </button>
  </div>
  {#if !about}
    <div class="views">
      <button type="button" onclick={showMarker}>{shared ? 'Where we are' : 'Where I am'}</button>
      <button type="button" onclick={showAll}>Whole route</button>
    </div>
  {/if}
  {#if hint}<p class="hint">Use two fingers to move the map</p>{/if}
  {#if about}
    <div class="about" role="status">
      <div>
        <strong>{about.name}</strong>
        <small class="muted">{about.at ? `${distance(about.at)} from the start` : 'The start'}</small>
      </div>
      <button type="button" onclick={() => (picked = null)} aria-label="Close">×</button>
      <p>{about.about}</p>
    </div>
  {/if}
  <small class="credit">
    © <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noreferrer">OpenStreetMap contributors</a>, Natural Earth
  </small>
</div>

<style>
  .map {
    position: relative;
    height: clamp(340px, 62vh, 720px);
    border-radius: var(--radius);
    overflow: hidden;
    background: var(--map-land);
    isolation: isolate;
  }
  @media (min-width: 900px) {
    .map {
      height: clamp(420px, calc(100vh - 210px), 860px);
    }
  }
  .map.large {
    position: fixed;
    inset: 0;
    z-index: 20;
    height: auto;
    border-radius: 0;
  }
  canvas {
    position: absolute;
    inset: 0;
    display: block;
    width: 100%;
    height: 100%;
    cursor: grab;
    touch-action: pan-x pan-y;
    user-select: none;
    -webkit-user-select: none;
    -webkit-touch-callout: none;
  }
  canvas:focus-visible {
    outline-offset: -3px;
  }
  .large canvas {
    touch-action: none;
  }
  .dragging {
    cursor: grabbing;
  }
  .marker {
    position: absolute;
    top: 0;
    left: 0;
    width: 0;
    height: 0;
    pointer-events: none;
  }
  .marker svg:first-child {
    position: absolute;
    left: -18px;
    top: -43px;
    filter: drop-shadow(0 2px 3px rgb(0 0 0 / 0.35));
  }
  .marker path {
    fill: var(--c);
    stroke: #fff;
    stroke-width: 2.5;
  }
  .marker span {
    position: absolute;
    left: -13px;
    top: -39px;
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    border-radius: 50%;
    background: #fff;
    color: #14171c;
  }
  .marker span :global(path) {
    fill: none;
    stroke: currentColor;
    stroke-width: 2;
  }
  .tools,
  .views {
    position: absolute;
    display: flex;
    gap: 6px;
  }
  .tools {
    top: 12px;
    right: 12px;
    flex-direction: column;
  }
  .views {
    left: 12px;
    bottom: 30px;
  }
  .map button {
    display: grid;
    place-items: center;
    min-width: 44px;
    min-height: 44px;
    padding: 0 0.8rem;
    border: 0;
    border-radius: 14px;
    background: var(--surface);
    color: var(--text);
    box-shadow: 0 1px 4px rgb(0 0 0 / 0.25);
    font-weight: 600;
  }
  .tools button {
    padding: 0;
    font-size: 1.375rem;
  }
  .views button {
    font-size: 0.875rem;
  }
  .hint {
    position: absolute;
    inset: 0;
    display: grid;
    place-items: center;
    background: rgb(0 0 0 / 0.45);
    color: #fff;
    font-weight: 600;
    pointer-events: none;
  }
  .about {
    position: absolute;
    left: 12px;
    right: 12px;
    bottom: 34px;
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 0.25rem 0.75rem;
    max-width: 440px;
    padding: 0.75rem 0.75rem 0.9rem 1rem;
    border-radius: 16px;
    background: var(--surface);
    box-shadow: 0 4px 18px rgb(0 0 0 / 0.3);
  }
  .about div {
    display: grid;
  }
  .about button {
    box-shadow: none;
    background: var(--surface-2);
    font-size: 1.25rem;
  }
  .about p {
    grid-column: 1 / -1;
  }
  .credit {
    position: absolute;
    right: 0;
    bottom: 0;
    padding: 2px 8px;
    border-radius: 8px 0 0;
    background: color-mix(in srgb, var(--surface) 80%, transparent);
    color: var(--text);
    font-size: 0.6875rem;
  }
  .credit a {
    color: inherit;
  }
</style>
