<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import { clock } from '../clock.svelte'
  import Icon from '../Icon.svelte'
  import type { Plan } from './island'
  import { daylight, isSouth, scene, type Drawn, type Spot, type View } from './scene'

  /** The picture of an island. With `still`, only the picture, for a card. */
  let { plan, colour, day, label = '', still = false, playing = false, picked = $bindable(null) }: {
    plan: Plan
    colour: string
    /** The day that is shown, counted from 0. While the year is replayed, also between two days. */
    day: number
    /** What it shows, in words. A still picture has its text beside it. */
    label?: string
    still?: boolean
    playing?: boolean
    picked?: Spot['of'] | null
  } = $props()

  let width = $state(0)
  let height = $state(0)
  let view = $state.raw({ zoom: 1, x: 0, y: 0 })
  let large = $state(false)
  let hint = $state(false)
  let base: HTMLCanvasElement
  let over = $state<HTMLCanvasElement>()
  let box: HTMLDivElement
  let drawn: Drawn | null = null
  let mark = $state<{ x: number; y: number; r: number } | null>(null)
  let minute = $state(0)

  const calm = matchMedia('(prefers-reduced-motion: reduce)')
  const south = $derived(isSouth(clock.timeZone ?? ''))
  /** How light it is at home now. The year is replayed by day. */
  const light = $derived.by(() => {
    void minute
    if (playing) return 1
    const [h, m] = new Date().toLocaleTimeString('en-GB', { timeZone: clock.timeZone, hour: '2-digit', minute: '2-digit' }).split(':').map(Number)
    const today = Math.round((Date.parse(plan.island.today) - Date.parse(`${plan.island.today.slice(0, 4)}-01-01`)) / 86_400_000)
    return daylight(today, h + m / 60, south)
  })

  /** Seconds that things have been moving. It stands still during a break, so that nothing jumps after it. */
  let time = 0
  let drawnAt = performance.now()
  function fit(canvas: HTMLCanvasElement) {
    // More than two dots per pixel cannot be told apart here and would only be slow.
    const ratio = Math.min(2, window.devicePixelRatio || 1)
    const [w, h] = [Math.round(width * ratio), Math.round(height * ratio)]
    if (canvas.width !== w || canvas.height !== h) {
      canvas.width = w
      canvas.height = h
    }
    return ratio
  }
  function move() {
    const g = over?.getContext('2d')
    if (!over || !g || !drawn) return
    const ratio = fit(over)
    g.setTransform(1, 0, 0, 1, 0, 0)
    g.clearRect(0, 0, over.width, over.height)
    const now = performance.now()
    time += Math.min(200, now - drawnAt) / 1000
    drawnAt = now
    drawn.alive(g, ratio, still || calm.matches ? 3 : time)
  }
  function marked() {
    const spot = drawn?.spots.find((s) => s.of === picked || (s.of.type === 'mountains' && picked?.type === 'mountains'))
    if (!spot || !drawn) return null
    return { ...drawn.toPage(spot.x, spot.y), r: Math.max(16, spot.r * drawn.scale * 1.1) }
  }

  $effect(() => {
    if (!width || !height) return
    drawn = scene(plan, day, { width, height, ...view }, { day: light, south }, colour)
    const g = base.getContext('2d')
    if (g) drawn.paint(g, fit(base))
    move()
    void picked
    mark = untrack(marked)
  })

  // Waves and clouds need few pictures a second. Nothing moves while nobody can see it.
  let seen = false
  let used = performance.now()
  const use = () => (used = performance.now())
  onMount(() => {
    const clockwork = setInterval(() => document.visibilityState === 'visible' && minute++, 60_000)
    if (still) return () => clearInterval(clockwork)
    const watch = new IntersectionObserver(([e]) => (seen = e.isIntersecting))
    watch.observe(box)
    // A timer, because asking for every frame of the screen keeps the browser busy also in between.
    // Each picture costs the same however little moves in it, so there are half as many once
    // nobody has touched anything for a minute, and none on a page that was left open.
    let odd = false
    const motion = setInterval(() => {
      const quiet = performance.now() - used
      if (!seen || calm.matches || document.visibilityState !== 'visible' || quiet > 600_000) return
      odd = !odd
      if (quiet < 60_000 || odd) move()
    }, 50)
    return () => {
      clearInterval(clockwork)
      clearInterval(motion)
      watch.disconnect()
    }
  })

  const most = 8
  const set = (v: View) => (view = { zoom: v.zoom, x: v.x, y: v.y })
  function zoomAt(factor: number, px: number, py: number) {
    if (drawn) set(drawn.zoomed(Math.min(most, Math.max(1, view.zoom * factor)), px, py))
  }
  function pan(dx: number, dy: number) {
    if (drawn) set(drawn.within({ width, height, zoom: view.zoom, x: view.x - dx / drawn.scale, y: view.y - dy / drawn.scale }))
  }

  // As on the journey map: one finger scrolls the page and two move the picture, unless
  // it fills the screen.
  let last: { x: number; y: number; apart: number } | null = null
  let moved = 0
  let hintTimer: ReturnType<typeof setTimeout>
  const touches = (node: HTMLElement) => {
    if (still) return
    const middle = (e: TouchEvent) => {
      const r = node.getBoundingClientRect()
      const [a, b = a] = e.touches
      return { x: (a.clientX + b.clientX) / 2 - r.left, y: (a.clientY + b.clientY) / 2 - r.top, apart: Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY) }
    }
    const start = (e: TouchEvent) => {
      if (e.touches.length === 1) moved = 0
      last = middle(e)
    }
    const drag = (e: TouchEvent) => {
      const now = middle(e)
      moved += last ? Math.hypot(now.x - last.x, now.y - last.y) : 0
      if (e.touches.length === 1 && !large) {
        // Someone who zoomed in and drags with one finger wants to look around.
        if (view.zoom > 1 && moved > 30 && !hint) {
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
    const wheel = (e: WheelEvent) => {
      if (!large && !e.ctrlKey && !e.metaKey) return
      e.preventDefault()
      zoomAt(Math.exp(-Math.min(Math.max(e.deltaY * (e.deltaMode ? 20 : 1), -120), 120) / 300), e.offsetX, e.offsetY)
    }
    node.addEventListener('touchstart', start, { passive: true })
    node.addEventListener('touchmove', drag, { passive: false })
    node.addEventListener('touchend', end)
    node.addEventListener('touchcancel', end)
    node.addEventListener('wheel', wheel, { passive: false })
    return () => clearTimeout(hintTimer)
  }
  let dragging = $state(false)
  function press(e: PointerEvent) {
    if (e.pointerType !== 'mouse' || e.button !== 0) return
    dragging = true
    moved = 0
    over!.setPointerCapture(e.pointerId)
  }
  function drag(e: PointerEvent) {
    if (!dragging) return
    moved += Math.hypot(e.movementX, e.movementY)
    pan(e.movementX, e.movementY)
  }
  function tap(e: MouseEvent) {
    if (moved > 8 || !drawn) return
    let best = 1
    let found: Spot['of'] | null = null
    // What is drawn last is in front, so it wins when two are equally near.
    for (const s of drawn.spots) {
      const at = drawn.toPage(s.x, s.y)
      const away = Math.hypot(at.x - e.offsetX, at.y - e.offsetY) / Math.max(18, s.r * drawn.scale)
      if (away <= best) [best, found] = [away, s.of]
    }
    picked = found
  }
  function keys(e: KeyboardEvent) {
    const action = {
      ArrowLeft: () => pan(80, 0),
      ArrowRight: () => pan(-80, 0),
      ArrowUp: () => pan(0, 80),
      ArrowDown: () => pan(0, -80),
      '+': () => zoomAt(1.6, width / 2, height / 2),
      '=': () => zoomAt(1.6, width / 2, height / 2),
      '-': () => zoomAt(1 / 1.6, width / 2, height / 2),
    }[e.key]
    if (!action || e.ctrlKey || e.metaKey) return
    e.preventDefault()
    action()
  }
</script>

<svelte:window onpointermove={use} onpointerdown={use} onscroll={use} onfocus={use} onkeydown={(e) => {
  use()
  if (e.key === 'Escape' && large) large = false
}} />
<svelte:document onvisibilitychange={use} />

<div class={['scene', { large, still }]} bind:this={box} bind:clientWidth={width} bind:clientHeight={height}>
  <canvas bind:this={base} aria-hidden="true"></canvas>
  {#if still}
    <canvas bind:this={over} aria-hidden="true"></canvas>
  {:else}
    <!-- The lists below the picture say the same in words. -->
    <canvas
      bind:this={over}
      {@attach touches}
      class={['hand', { dragging, near: view.zoom > 1 }]}
      tabindex="0"
      aria-label={label}
      data-day={Math.floor(day)}
      onpointerdown={press}
      onpointermove={drag}
      onpointerup={() => (dragging = false)}
      onpointercancel={() => (dragging = false)}
      onclick={tap}
      ondblclick={(e) => zoomAt(2, e.offsetX, e.offsetY)}
      onkeydown={keys}
    ></canvas>
    {#if mark && picked}
      <span class="mark" style:left="{mark.x}px" style:top="{mark.y}px" style:width="{mark.r * 2}px" style:height="{mark.r * 2}px"></span>
    {/if}
    <div class="tools">
      <button type="button" onclick={() => zoomAt(1.8, width / 2, height / 2)} disabled={view.zoom >= most} aria-label="Zoom in">+</button>
      <button type="button" onclick={() => zoomAt(1 / 1.8, width / 2, height / 2)} disabled={view.zoom <= 1} aria-label="Zoom out">−</button>
      <button type="button" onclick={() => (large = !large)} aria-label={large ? 'Smaller picture' : 'Larger picture'} aria-pressed={large}>
        <Icon name={large ? 'shrink' : 'grow'} size={20} />
      </button>
    </div>
    {#if hint}<p class="hint">Use two fingers to move the island</p>{/if}
  {/if}
</div>

<style>
  .scene {
    position: relative;
    height: clamp(300px, min(58vh, 88vw), 640px);
    overflow: hidden;
    background: #45b4d8;
    isolation: isolate;
  }
  @media (min-width: 900px) {
    .scene {
      height: clamp(420px, calc(100vh - 330px), 760px);
    }
  }
  .scene.still {
    height: 100%;
    pointer-events: none;
  }
  .scene.large {
    position: fixed;
    inset: 0;
    z-index: 20;
    height: auto;
  }
  canvas {
    position: absolute;
    inset: 0;
    display: block;
    width: 100%;
    height: 100%;
  }
  .hand {
    cursor: pointer;
    touch-action: pan-x pan-y;
    user-select: none;
    -webkit-user-select: none;
    -webkit-touch-callout: none;
    -webkit-tap-highlight-color: transparent;
  }
  .hand:focus-visible {
    outline-offset: -3px;
  }
  .hand.near {
    cursor: grab;
  }
  .hand.dragging.near {
    cursor: grabbing;
  }
  .large .hand {
    touch-action: none;
  }
  .mark {
    position: absolute;
    translate: -50% -50%;
    border: 3px solid #fff;
    border-radius: 50%;
    box-shadow: 0 0 0 2px #3a2b45;
    pointer-events: none;
  }
  .tools {
    position: absolute;
    top: 12px;
    right: 12px;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .tools button {
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    padding: 0;
    border: 0;
    border-radius: 14px;
    background: var(--surface);
    color: var(--text);
    box-shadow: 0 1px 4px rgb(0 0 0 / 0.25);
    font-size: 1.375rem;
    font-weight: 600;
  }
  .tools button:disabled {
    color: var(--muted);
    cursor: default;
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
</style>
