<script lang="ts">
  import { longDate, shortDate } from '../progress'
  import { distance, units } from '../units.svelte'
  import { clockTime, daysBetween, paceOf, paceTrend, type Run } from './running'

  /** One dot per run, faster is higher, and a line for the average of five runs. */
  let { runs }: { runs: Run[] } = $props()

  const height = 220
  const top = 14
  const bottom = 24
  const left = 44
  const right = 12
  let width = $state(0)
  let active = $state<number | null>(null)
  let table = $state(false)

  const trend = $derived(paceTrend(runs))
  const paces = $derived(trend.map((t) => paceOf(t.run)))
  const step = $derived([15, 30, 60, 120, 300].find((s) => (Math.max(...paces) - Math.min(...paces)) / s <= 4) ?? 300)
  const low = $derived(Math.floor(Math.min(...paces) / step) * step)
  const high = $derived(Math.max(Math.ceil(Math.max(...paces) / step) * step, low + step))
  const scale = $derived(Array.from({ length: Math.round((high - low) / step) + 1 }, (_, i) => low + i * step))

  const first = $derived(trend[0].run.date)
  const span = $derived(Math.max(1, daysBetween(first, trend.at(-1)!.run.date)))
  const x = $derived((date: string) =>
    trend.length === 1 || first === trend.at(-1)!.run.date
      ? (left + width - right) / 2
      : left + 6 + ((width - left - right - 12) * daysBetween(first, date)) / span,
  )
  const y = $derived((pace: number) => top + ((height - top - bottom) * (pace - low)) / (high - low))
  const line = $derived(
    trend.map((t, i) => `${i ? 'L' : 'M'}${x(t.run.date).toFixed(1)} ${y(t.average).toFixed(1)}`).join(''),
  )

  function point(e: PointerEvent & { currentTarget: SVGSVGElement }) {
    const box = e.currentTarget.getBoundingClientRect()
    const away = trend.map((t, i) =>
      Math.hypot(x(t.run.date) - (e.clientX - box.left), (y(paces[i]) - (e.clientY - box.top)) / 3),
    )
    active = away.indexOf(Math.min(...away))
  }

  function key(e: KeyboardEvent) {
    const move = { ArrowLeft: -1, ArrowRight: 1 }[e.key]
    if (!move) return
    e.preventDefault()
    active = Math.min(trend.length - 1, Math.max(0, (active ?? trend.length) + move))
  }
</script>

<section data-part="pace" class="card" aria-label="Pace">
  <header>
    <div>
      <h2>Pace</h2>
      {#if trend.length}
        <p class="figure">{clockTime(trend.at(-1)!.average)}</p>
        <p class="muted small">
          per {units.distance} {trend.length > 1 ? `on average in the last ${Math.min(5, trend.length)} runs` : 'in your first run'}
        </p>
      {/if}
    </div>
    {#if trend.length}
      <button type="button" class="view" aria-pressed={table} onclick={() => (table = !table)}>
        {table ? 'Graph' : 'Table'}
      </button>
    {/if}
  </header>
  {#if !trend.length}
    <p class="muted empty" style:height="{height}px">Your pace appears here from the first run.</p>
  {:else if table}
    <div class="scroll" style:height="{height}px">
      <table>
        <tbody>
          {#each [...trend].reverse() as t (t.run.id)}
            <tr><th scope="row">{longDate(t.run.date)}</th><td>{clockTime(paceOf(t.run))} per {units.distance}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  {:else}
    <div class="plot" bind:clientWidth={width} style:height="{height}px">
      <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
      <svg
        {width}
        {height}
        role="img"
        aria-label="Pace of each run. Use the left and right arrow keys to read the values."
        tabindex="0"
        onpointermove={point}
        onpointerdown={point}
        onpointerleave={() => (active = null)}
        onkeydown={key}
        onblur={() => (active = null)}
      >
        {#each scale as t}
          <line x1={left} x2={width - right} y1={y(t)} y2={y(t)} />
          <text x={left - 8} y={y(t) + 4} text-anchor="end">{clockTime(t)}</text>
        {/each}
        <text x={left} y={height - 6}>{shortDate(first)}</text>
        {#if trend.length > 1}
          <text x={width - right} y={height - 6} text-anchor="end">{shortDate(trend.at(-1)!.run.date)}</text>
          <path d={line} />
        {/if}
        {#each trend as t, i (t.run.id)}
          <circle cx={x(t.run.date)} cy={y(paces[i])} r={active === i ? 7 : 4.5} class={{ on: active === i }} />
        {/each}
      </svg>
      {#if active !== null && trend[active]}
        {const r = $derived(trend[active].run)}
        <div class="tip" role="status" style:left="{Math.min(Math.max(x(r.date), 84), width - 84)}px">
          <strong>{clockTime(paceOf(r))} per {units.distance}</strong>
          <span>{longDate(r.date)}</span>
          <span>{distance(r.distance_m, 2)} in {clockTime(r.seconds)}</span>
        </div>
      {/if}
    </div>
    <p class="muted small legend"><span><i class="dot"></i>One run</span><span><i class="avg"></i>Average of 5 runs</span><span>Higher is faster</span></p>
  {/if}
</section>

<style>
  section {
    display: grid;
    align-content: space-between;
    gap: 0.75rem;
    min-width: 0;
  }
  header {
    display: flex;
    justify-content: space-between;
    align-items: start;
  }
  .figure {
    margin-top: 0.35rem;
  }
  .small {
    font-size: 0.875rem;
  }
  .view {
    min-height: 44px;
    margin: -0.6rem -0.6rem 0 0;
    padding: 0 0.6rem;
    border: 0;
    border-radius: 10px;
    background: none;
    color: var(--muted);
    font-size: 0.875rem;
  }
  .empty {
    display: grid;
    place-items: center;
    text-align: center;
  }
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
  text {
    fill: var(--muted);
    font-size: 12px;
  }
  path {
    fill: none;
    stroke: var(--run);
    stroke-width: 2.5;
    stroke-linejoin: round;
    stroke-linecap: round;
  }
  circle {
    fill: color-mix(in oklab, var(--run) 50%, var(--surface));
    stroke: var(--surface);
    stroke-width: 1.5;
  }
  circle.on {
    fill: var(--run);
  }
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: 0.25rem 1rem;
  }
  .legend span {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
  }
  i.dot {
    width: 9px;
    height: 9px;
    border-radius: 50%;
    background: color-mix(in oklab, var(--run) 50%, var(--surface));
  }
  i.avg {
    width: 18px;
    border-top: 2.5px solid var(--run);
  }
  .tip {
    position: absolute;
    top: -8px;
    z-index: 5;
    display: grid;
    width: max-content;
    padding: 0.5rem 0.75rem;
    border-radius: 12px;
    background: var(--text);
    color: var(--bg);
    font-size: 0.8125rem;
    transform: translate(-50%, -60%);
    pointer-events: none;
  }
  .tip strong {
    font-size: 1rem;
  }
  .scroll {
    overflow-y: auto;
  }
  table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.9375rem;
    font-variant-numeric: tabular-nums;
  }
  th {
    font-weight: 400;
    text-align: left;
    color: var(--muted);
  }
  td {
    text-align: right;
  }
  th,
  td {
    padding: 0.4rem 0.25rem;
    border-bottom: 1px solid var(--line);
  }
</style>
