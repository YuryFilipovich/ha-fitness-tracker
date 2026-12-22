<script lang="ts">
  import { addDays } from '../exercises/log'
  import { compact, longDate, ticks, whole, type Goal, type ProgressDay } from '../progress'

  let { goal, days, today }: { goal: Goal; days: ProgressDay[]; today: string } = $props()

  const height = 260
  const top = 12
  const bottom = 24
  const left = 44
  const right = 12
  let width = $state(0)
  let active = $state<number | null>(null)

  const first = $derived(`${goal.year}-01-01`)
  const length = $derived((Date.parse(`${goal.year + 1}-01-01`) - Date.parse(first)) / 86_400_000)

  // The total at the end of each day, up to yesterday, like the status beside it.
  const totals = $derived.by(() => {
    let sum = 0
    return days.filter((d) => d.date >= first && d.date < today).map((d) => (sum += d.steps ?? 0))
  })
  const scale = $derived(ticks(Math.max(goal.target, totals.at(-1) ?? 0)))
  const x = $derived((n: number) => left + ((width - left - right) * n) / length)
  const y = $derived((v: number) => top + (height - top - bottom) * (1 - v / scale.at(-1)!))
  const line = $derived(`M${x(0)} ${y(0)}` + totals.map((t, i) => `L${x(i + 1).toFixed(1)} ${y(t).toFixed(1)}`).join(''))
  const even = $derived((i: number) => (goal.target * (i + 1)) / length)
  const months = $derived(
    Array.from({ length: 12 }, (_, m) => ({
      at: (Date.UTC(goal.year, m, 1) - Date.UTC(goal.year, 0, 1)) / 86_400_000,
      name: new Date(Date.UTC(goal.year, m, 1)).toLocaleDateString('en-GB', { month: 'short', timeZone: 'UTC' }),
    })),
  )

  function point(e: PointerEvent & { currentTarget: SVGSVGElement }) {
    const at = (e.clientX - e.currentTarget.getBoundingClientRect().left - left) / (width - left - right)
    active = totals.length ? Math.min(totals.length - 1, Math.max(0, Math.round(at * length) - 1)) : null
  }

  function key(e: KeyboardEvent) {
    const move = { ArrowLeft: -1, ArrowRight: 1, PageUp: -30, PageDown: 30 }[e.key]
    if (!move || !totals.length) return
    e.preventDefault()
    active = Math.min(totals.length - 1, Math.max(0, (active ?? totals.length) + move))
  }
</script>

<div class="legend" aria-hidden="true">
  <span><i class="own"></i>Your steps</span>
  <span><i class="even"></i>Even pace to {compact(goal.target)}</span>
</div>
<div class="plot" bind:clientWidth={width} style:height="{height}px">
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <svg
    {width}
    {height}
    role="img"
    aria-label="Steps so far this year against an even pace. Use the left and right arrow keys to read the values."
    tabindex="0"
    onpointermove={point}
    onpointerdown={point}
    onpointerleave={() => (active = null)}
    onkeydown={key}
    onblur={() => (active = null)}
  >
    {#each scale as t}
      <line x1={left} x2={width - right} y1={y(t)} y2={y(t)} />
      <text x={left - 8} y={y(t) + 4} text-anchor="end">{compact(t)}</text>
    {/each}
    {#each months as m, i}
      {#if width > 560 || i % 3 === 0}<text x={x(m.at)} y={height - 6}>{m.name}</text>{/if}
    {/each}
    <line class="pace" x1={x(0)} y1={y(0)} x2={x(length)} y2={y(goal.target)} />
    {#if totals.length}
      <path class="wash" d="{line}L{x(totals.length)} {y(0)}Z" />
      <path class="own" d={line} />
      <circle cx={x(totals.length)} cy={y(totals.at(-1)!)} r="5" />
    {/if}
    {#if active !== null}
      <line class="hair" x1={x(active + 1)} x2={x(active + 1)} y1={top} y2={y(0)} />
      <circle cx={x(active + 1)} cy={y(totals[active])} r="5" />
    {/if}
  </svg>
  {#if active !== null}
    {const ahead = $derived(totals[active] - even(active))}
    <div class="tip" role="status" style:left="{Math.min(Math.max(x(active + 1), 100), width - 100)}px">
      <strong>{whole(totals[active])}</strong>
      <span>by {longDate(addDays(first, active))}</span>
      <span>{whole(Math.abs(ahead))} {ahead >= 0 ? 'above' : 'below'} even pace</span>
    </div>
  {/if}
</div>

<style>
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: 0.25rem 1.25rem;
    color: var(--muted);
    font-size: 0.875rem;
  }
  .legend span {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
  }
  i {
    width: 18px;
    border-top: 2px solid var(--steps);
  }
  i.even {
    border-top: 2px dashed var(--muted);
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
  line.pace {
    stroke: var(--muted);
    stroke-width: 1.5;
    stroke-dasharray: 6 4;
    shape-rendering: auto;
  }
  line.hair {
    stroke: var(--muted);
  }
  text {
    fill: var(--muted);
    font-size: 12px;
  }
  path.own {
    fill: none;
    stroke: var(--steps);
    stroke-width: 2.5;
    stroke-linejoin: round;
    stroke-linecap: round;
  }
  path.wash {
    fill: var(--steps);
    opacity: 0.12;
  }
  circle {
    fill: var(--steps);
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
