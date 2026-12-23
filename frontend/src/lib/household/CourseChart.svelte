<script lang="ts">
  import { addDays } from '../exercises/log'
  import { compact, shortDate, ticks } from '../progress'
  import { daysBetween } from '../running/running'
  import { formatScore, inShown, type Challenge, type Member } from './household'
  import { visible } from '../people'

  /** How a challenge went, day by day: one line per person. */
  let { challenge, members }: { challenge: Challenge; members: Member[] } = $props()

  const height = 170
  const top = 10
  const bottom = 24
  const right = 14
  let width = $state(0)
  let active = $state<number | null>(null)

  const lines = $derived(
    challenge.people.flatMap((p) => {
      const member = members.find((m) => m.id === p.person_id)
      return member && p.course?.length ? [{ member, scores: p.course, course: p.course.map((v) => inShown(v, challenge.measure)) }] : []
    }),
  )
  const days = $derived(daysBetween(challenge.from, challenge.to) + 1)
  const done = $derived(Math.max(...lines.map((l) => l.course.length), 0))
  const scale = $derived(ticks(Math.max(...lines.flatMap((l) => l.course), 1)))
  const axis = $derived((t: number) => (challenge.measure === 'usual' ? `${t}%` : compact(t)))
  const left = $derived(12 + 7 * Math.max(...scale.map((t) => axis(t).length)))
  const x = $derived((i: number) => left + ((width - left - right) * (i + 0.5)) / days)
  const y = $derived((v: number) => top + (height - top - bottom) * (1 - v / scale.at(-1)!))
  const path = $derived((course: number[]) => course.map((v, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)} ${y(v).toFixed(1)}`).join(''))

  function point(e: PointerEvent & { currentTarget: SVGSVGElement }) {
    const at = ((e.clientX - e.currentTarget.getBoundingClientRect().left - left) / (width - left - right)) * days
    active = Math.min(done - 1, Math.max(0, Math.floor(at)))
  }
  function key(e: KeyboardEvent) {
    const move = { ArrowLeft: -1, ArrowRight: 1 }[e.key]
    if (!move) return
    e.preventDefault()
    active = Math.min(done - 1, Math.max(0, (active ?? done) + move))
  }
</script>

{#if done > 0}
  <div class="plot" bind:clientWidth={width} style:height="{height}px">
    <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
    <svg
      {width}
      {height}
      role="img"
      aria-label="Scores by day. Use the left and right arrow keys to read the values."
      tabindex="0"
      onpointermove={point}
      onpointerdown={point}
      onpointerleave={() => (active = null)}
      onkeydown={key}
      onblur={() => (active = null)}
    >
      {#each scale as t}
        <line x1={left} x2={width - right} y1={y(t)} y2={y(t)} />
        <text x={left - 8} y={y(t) + 4} text-anchor="end">{axis(t)}</text>
      {/each}
      <text x={left} y={height - 6}>{shortDate(challenge.from)}</text>
      {#if days > 1}<text x={width - right} y={height - 6} text-anchor="end">{shortDate(challenge.to)}</text>{/if}
      {#if active !== null}<line class="hair" x1={x(active)} x2={x(active)} y1={top} y2={height - bottom} />{/if}
      {#each lines as l (l.member.id)}
        <path d={path(l.course)} stroke={visible(l.member.colour)} />
        {#each [active !== null && active < l.course.length ? active : l.course.length - 1] as i}
          <circle cx={x(i)} cy={y(l.course[i])} r="5" fill={visible(l.member.colour)} />
        {/each}
      {/each}
    </svg>
    {#if active !== null}
      <div class="tip" role="status" style:left="{Math.min(Math.max(x(active), 80), width - 80)}px">
        <span>{shortDate(addDays(challenge.from, active))}</span>
        {#each lines as l (l.member.id)}
          {#if active < l.course.length}
            <span><i style:background={visible(l.member.colour)}></i>{l.member.name} <b>{formatScore(l.scores[active], challenge.measure)}</b></span>
          {/if}
        {/each}
      </div>
    {/if}
  </div>
{/if}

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
  .hair {
    stroke: var(--muted);
  }
  text {
    fill: var(--muted);
    font-size: 12px;
  }
  path {
    fill: none;
    stroke-width: 2.5;
    stroke-linejoin: round;
    stroke-linecap: round;
  }
  circle {
    stroke: var(--surface);
    stroke-width: 2;
  }
  .tip {
    position: absolute;
    bottom: calc(100% - 8px);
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
  i {
    display: inline-block;
    width: 8px;
    height: 8px;
    margin-right: 0.35rem;
    border-radius: 50%;
  }
</style>
