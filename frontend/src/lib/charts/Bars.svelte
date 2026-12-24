<script module lang="ts">
  export type Bar = { label: string; title: string; value: number | null; note?: string }
</script>

<script lang="ts">
  import { ticks } from '../progress'

  let {
    title,
    figure,
    caption,
    bars,
    colour,
    format,
    axis = format,
    kind = 'number',
    target,
    empty,
    height = 200,
    fill = false,
  }: {
    title: string
    /** The number the card leads with, and what it means. */
    figure?: string
    caption?: string
    bars: Bar[]
    colour: string
    format: (n: number) => string
    axis?: (n: number) => string
    kind?: Parameters<typeof ticks>[1]
    target?: { value: number; name: string }
    /** Shown instead of the graph while nothing is recorded. */
    empty: string
    height?: number
    /** The card may be taller than its content; the graph then grows from `height` to fill it. */
    fill?: boolean
  } = $props()

  const top = 18
  const bottom = 24
  let width = $state(0)
  let room = $state(0)
  const tall = $derived(fill ? Math.max(height, room) : height)
  let active = $state<number | null>(null)
  let table = $state(false)

  const highest = $derived(Math.max(0, ...bars.map((b) => b.value ?? 0)))
  const scale = $derived(ticks(Math.max(highest, highest ? (target?.value ?? 0) : 0), kind))
  const y = $derived((n: number) => top + (tall - top - bottom) * (1 - n / (scale.at(-1) || 1)))
  const left = $derived(12 + 7 * Math.max(...scale.map((t) => axis(t).length)))
  const band = $derived(Math.max(0, width - left) / bars.length)
  const thick = $derived(Math.min(24, Math.max(3, band - Math.max(2, band * 0.3))))
  const x = $derived((i: number) => left + band * (i + 0.5))
  // As many labels as fit, counted back from the newest bar.
  const every = $derived(Math.ceil(58 / Math.max(band, 1)))

  /** Round at the data end, square on the baseline. */
  function shape(i: number, value: number): string {
    const h = Math.max(y(0) - y(value), value > 0 ? 2 : 0)
    const r = Math.min(4, h, thick / 2)
    const a = x(i) - thick / 2
    return `M${a} ${y(0)}v${-(h - r)}q0 ${-r} ${r} ${-r}h${thick - 2 * r}q${r} 0 ${r} ${r}v${h - r}z`
  }

  function point(e: PointerEvent & { currentTarget: SVGSVGElement }) {
    const i = Math.floor((e.clientX - e.currentTarget.getBoundingClientRect().left - left) / band)
    active = i >= 0 && i < bars.length ? i : null
  }

  function key(e: KeyboardEvent) {
    const move = { ArrowLeft: -1, ArrowRight: 1 }[e.key]
    if (!move) return
    e.preventDefault()
    active = Math.min(bars.length - 1, Math.max(0, (active ?? bars.length) + move))
  }
</script>

<section data-part="chart" class={["card", { fill }]} aria-label={title}>
  <header>
    <div>
      <h2>{title}</h2>
      {#if figure && highest > 0}<p class="figure">{figure}</p>{/if}
      {#if caption && highest > 0}<p class="muted small">{caption}</p>{/if}
      {#if target && highest > 0}<p class="muted small key"><i></i>{target.name}</p>{/if}
    </div>
    {#if highest > 0}
      <button type="button" class="view" aria-pressed={table} onclick={() => (table = !table)}>
        {table ? 'Graph' : 'Table'}
      </button>
    {/if}
  </header>

  {#if highest === 0}
    <div class="empty" style:min-height="{height}px">
      <div class="ghost" aria-hidden="true">
        {#each [35, 55, 45, 70, 60, 85, 75] as h}<span style:height="{h}%"></span>{/each}
      </div>
      <p class="muted">{empty}</p>
    </div>
  {:else if table}
    <div class="scroll" style:height={fill ? undefined : `${height}px`} style:min-height="{height}px">
      <table>
        <tbody>
          {#each [...bars].reverse() as b}
            <tr>
              <th scope="row">{b.title}</th>
              <td>{b.value === null ? 'No data' : format(b.value)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {:else}
    <div class="plot" bind:clientWidth={width} bind:clientHeight={room} style:min-height="{height}px">
      <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
      <svg
        {width}
        height={tall}
        role="img"
        aria-label="{title}. Use the left and right arrow keys to read the values."
        tabindex="0"
        onpointermove={point}
        onpointerdown={point}
        onpointerleave={() => (active = null)}
        onkeydown={key}
        onblur={() => (active = null)}
      >
        {#each scale as t}
          <line x1={left} x2={width} y1={y(t)} y2={y(t)} class={{ base: t === 0 }} />
          <text x={left - 8} y={y(t) + 4} text-anchor="end">{axis(t)}</text>
        {/each}
        {#each bars as b, i}
          {#if b.value !== null}
            <path d={shape(i, b.value)} fill={colour} opacity={active === null || active === i ? 1 : 0.45} />
          {/if}
          {#if (bars.length - 1 - i) % every === 0}
            <text x={Math.min(x(i), width - 20)} y={tall - 6} text-anchor="middle">{b.label}</text>
          {/if}
        {/each}
        {#if target}
          <line class="target" x1={left} x2={width} y1={y(target.value)} y2={y(target.value)} />
        {/if}
      </svg>
      {#if active !== null}
        {const b = $derived(bars[active])}
        <div class="tip" role="status" style:left="{Math.min(Math.max(x(active), 84), width - 84)}px">
          <strong>{b.value === null ? 'No data' : format(b.value)}</strong>
          <span>{b.title}</span>
          {#if b.note}<span>{b.note}</span>{/if}
          {#if target}<span>{target.name}</span>{/if}
        </div>
      {/if}
    </div>
  {/if}
</section>

<style>
  section {
    display: grid;
    align-content: space-between;
    gap: 0.75rem;
    min-width: 0;
  }
  section.fill {
    grid-template-rows: auto minmax(0, 1fr);
  }
  /* The rows of the table scroll and must not make the card taller. */
  .fill .scroll {
    contain: size;
  }
  header {
    display: flex;
    justify-content: space-between;
    align-items: start;
    gap: 0.75rem;
  }
  .figure {
    margin-top: 0.35rem;
  }
  .small {
    font-size: 0.875rem;
  }
  .key {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .key i {
    width: 18px;
    border-top: 2px dashed var(--muted);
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
  .view:hover {
    color: var(--text);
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
  line.base {
    stroke: var(--muted);
    opacity: 0.5;
  }
  line.target {
    stroke: var(--muted);
    stroke-width: 1.5;
    stroke-dasharray: 6 4;
  }
  text {
    fill: var(--muted);
    font-size: 12px;
  }
  path {
    transition: opacity 0.12s;
  }
  .tip {
    position: absolute;
    bottom: calc(100% - 14px);
    z-index: 5;
    display: grid;
    width: max-content;
    max-width: 180px;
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
  .empty {
    display: grid;
    align-content: center;
    justify-items: center;
    gap: 1rem;
    text-align: center;
  }
  .empty p {
    max-width: 32ch;
  }
  .ghost {
    display: flex;
    align-items: end;
    gap: 8px;
    height: 72px;
  }
  .ghost span {
    width: 14px;
    border-radius: 4px 4px 0 0;
    background: var(--surface-2);
  }
</style>
