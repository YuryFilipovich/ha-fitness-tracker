<script lang="ts">
  import { longDate, shortDate } from '../progress'

  /** Dots for single values and a line for their trend, on a time axis. */
  let { title, points, from, to, levels, format, height = 220 }: {
    title: string
    points: { date: string; value: number; trend: number }[]
    from: string
    to: string
    /** Where the horizontal lines are, lowest first. */
    levels: number[]
    format: (n: number) => string
    height?: number
  } = $props()

  const top = 12
  const bottom = 26
  const right = 14
  let width = $state(0)
  let active = $state<number | null>(null)

  const days = (a: string, b: string) => (Date.parse(b) - Date.parse(a)) / 86_400_000
  const length = $derived(Math.max(1, days(from, to)))
  const left = $derived(14 + 7 * Math.max(...levels.map((l) => format(l).length)))
  const x = $derived((date: string) => left + ((width - left - right) * days(from, date)) / length)
  const y = $derived((v: number) => top + (height - top - bottom) * (1 - (v - levels[0]) / (levels.at(-1)! - levels[0])))
  const line = $derived(points.map((p, i) => `${i ? 'L' : 'M'}${x(p.date).toFixed(1)} ${y(p.trend).toFixed(1)}`).join(''))
  const labels = $derived.by(() => {
    const count = Math.max(2, Math.min(6, Math.floor((width - left) / 90)))
    return Array.from({ length: count }, (_, i) => new Date(Date.parse(from) + ((length * i) / (count - 1)) * 86_400_000).toISOString().slice(0, 10))
  })
  const shown = $derived(active === null ? undefined : points[active])

  function point(e: PointerEvent & { currentTarget: SVGSVGElement }) {
    const at = e.clientX - e.currentTarget.getBoundingClientRect().left
    let best = 0
    points.forEach((p, i) => {
      if (Math.abs(x(p.date) - at) < Math.abs(x(points[best].date) - at)) best = i
    })
    active = points.length ? best : null
  }

  function key(e: KeyboardEvent) {
    const move = { ArrowLeft: -1, ArrowRight: 1 }[e.key]
    if (!move || !points.length) return
    e.preventDefault()
    active = Math.min(points.length - 1, Math.max(0, (active ?? points.length) + move))
  }
</script>

<div class="plot" bind:clientWidth={width} style:height="{height}px">
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <svg
    {width}
    {height}
    role="img"
    aria-label="{title}. Use the left and right arrow keys to read the values."
    tabindex="0"
    onpointermove={point}
    onpointerdown={point}
    onpointerleave={() => (active = null)}
    onkeydown={key}
    onblur={() => (active = null)}
  >
    {#each levels as l}
      <line x1={left} x2={width - right} y1={y(l)} y2={y(l)} />
      <text x={left - 8} y={y(l) + 4} text-anchor="end">{format(l)}</text>
    {/each}
    {#each labels as date, i}
      <text x={x(date)} y={height - 6} text-anchor={i === 0 ? 'start' : i === labels.length - 1 ? 'end' : 'middle'}>{shortDate(date)}</text>
    {/each}
    {#each points as p (p.date)}<circle class="dot" cx={x(p.date)} cy={y(p.value)} r={points.length > 60 ? 2 : 3} />{/each}
    <path d={line} />
    {#if points.length === 1}<circle class="end" cx={x(points[0].date)} cy={y(points[0].trend)} r="5" />{/if}
    {#if shown}
      <line class="hair" x1={x(shown.date)} x2={x(shown.date)} y1={top} y2={height - bottom} />
      <circle class="end" cx={x(shown.date)} cy={y(shown.trend)} r="5" />
    {/if}
  </svg>
  {#if shown}
    <div class="tip" role="status" style:left="{Math.min(Math.max(x(shown.date), 86), width - 86)}px">
      <strong>{format(shown.value)}</strong>
      <span>{longDate(shown.date)}</span>
      <span>Trend {format(shown.trend)}</span>
    </div>
  {/if}
</div>

<style>
  .plot {
    position: relative;
    min-width: 0;
  }
  svg {
    position: absolute;
    display: block;
    border-radius: 8px;
    touch-action: pan-y;
  }
  line {
    stroke: var(--line);
    shape-rendering: crispEdges;
  }
  line.hair {
    stroke: var(--muted);
  }
  text {
    fill: var(--muted);
    font-size: 12px;
  }
  path {
    fill: none;
    stroke: var(--body);
    stroke-width: 2.5;
    stroke-linejoin: round;
    stroke-linecap: round;
  }
  circle {
    fill: var(--body);
  }
  .dot {
    opacity: 0.45;
  }
  .end {
    stroke: var(--surface);
    stroke-width: 2;
  }
  .tip {
    position: absolute;
    top: 0;
    z-index: 5;
    display: grid;
    width: max-content;
    padding: 0.5rem 0.75rem;
    border-radius: 12px;
    background: var(--text);
    color: var(--bg);
    font-size: 0.8125rem;
    transform: translateX(-50%);
    pointer-events: none;
  }
  .tip strong {
    font-size: 1rem;
  }
</style>
