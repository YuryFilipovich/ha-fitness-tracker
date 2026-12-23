<script lang="ts">
  import { addDays } from '../exercises/log'
  import { shortDate, weekday, whole, type ProgressDay } from '../progress'

  let { days, today, hasGoal, onopen }: {
    days: ProgressDay[]
    today: string
    hasGoal: boolean
    onopen: (date: string) => void
  } = $props()

  const year = $derived(today.slice(0, 4))
  const byDate = $derived(new Map(days.map((d) => [d.date, d])))

  // One column per week. Days of the neighbouring years are left blank.
  const weeks = $derived.by(() => {
    const out: (string | null)[][] = []
    const first = `${year}-01-01`
    for (let monday = addDays(first, -weekday(first)); monday <= `${year}-12-31`; monday = addDays(monday, 7)) {
      out.push(Array.from({ length: 7 }, (_, i) => addDays(monday, i)).map((d) => (d.startsWith(year) ? d : null)))
    }
    return out
  })
  const monthAt = $derived(
    weeks.map((w) => {
      const first = w.find((d) => d?.endsWith('-01'))
      return first ? shortDate(first).slice(2) : ''
    }),
  )

  function level(d: ProgressDay | undefined): number {
    if (!d) return 0
    if (!hasGoal) return d.exercised ? 2 : 0
    return Number(d.target_met) + Number(d.exercised)
  }

  function describe(date: string): string {
    const d = byDate.get(date)
    const done = [
      d?.steps != null ? `${whole(d.steps)} steps${d.target_met ? ', target met' : ''}` : '',
      d?.exercised ? 'exercises logged' : '',
      d?.off ? 'day off' : '',
    ].filter(Boolean)
    return `${shortDate(date)}: ${done.join(', ') || 'nothing recorded'}`
  }

  /** Marked as off, and nothing else to show. */
  const paused = (date: string) => !!byDate.get(date)?.off && level(byDate.get(date)) === 0

  let hovered = $state('')

  /** A phone shows part of the year, so start at the current week. */
  function toToday(node: HTMLElement) {
    const now = node.querySelector<HTMLElement>('.now')
    if (now) node.scrollLeft = now.offsetLeft - node.clientWidth * 0.8
  }
</script>

<div class="scroll" {@attach toToday}>
  <div class="year" style:--weeks={weeks.length}>
    {#each weeks as week, w}
      <div class="week">
        <span class="month">{monthAt[w]}</span>
        {#each week as date}
          {#if date === null}
            <span></span>
          {:else if date > today}
            <span class="cell future"></span>
          {:else}
            <button
              type="button"
              tabindex={date === today ? 0 : -1}
              class={['cell', `level${level(byDate.get(date))}`, { now: date === today, off: paused(date) }]}
              aria-label={describe(date)}
              onpointerenter={() => (hovered = date)}
              onpointerleave={() => (hovered = '')}
              onfocus={() => (hovered = date)}
              onclick={() => onopen(date)}
            ></button>
          {/if}
        {/each}
      </div>
    {/each}
  </div>
</div>
<div class="foot muted">
  <span role="status">{hovered ? describe(hovered) : 'Choose a day to open it.'}</span>
  <span class="legend">
    {#if hasGoal}
      <span><i class="level1"></i>Step target or exercise</span>
      <span><i class="level2"></i>Both</span>
    {:else}
      <span><i class="level2"></i>Exercise logged</span>
    {/if}
    {#if days.some((d) => d.off && d.date.startsWith(year) && paused(d.date))}<span><i class="level0 off"></i>Day off</span>{/if}
  </span>
</div>

<style>
  .scroll {
    overflow-x: auto;
    padding: 3px;
    margin: -3px;
  }
  .year {
    position: relative;
    display: grid;
    grid-template-columns: repeat(var(--weeks), minmax(15px, 1fr));
    gap: 3px;
  }
  .week {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 3px;
    min-width: 0;
  }
  .month {
    height: 18px;
    color: var(--muted);
    font-size: 12px;
    line-height: 14px;
    white-space: nowrap;
  }
  .cell {
    aspect-ratio: 1;
    width: 100%;
    padding: 0;
    border: 0;
    border-radius: 4px;
  }
  .week > span:not(.cell, .month) {
    aspect-ratio: 1;
  }
  .future {
    box-shadow: inset 0 0 0 1px var(--surface-2);
  }
  .level0 {
    background: var(--surface-2);
  }
  .off {
    background: repeating-linear-gradient(135deg, var(--muted) 0 2px, var(--surface-2) 2px 5px);
  }
  .level1 {
    background: color-mix(in oklab, var(--steps) 48%, var(--surface));
  }
  .level2 {
    background: var(--steps);
  }
  .now,
  button.cell:hover {
    outline: 2px solid var(--text);
    outline-offset: 0;
  }
  .foot,
  .legend {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 0.25rem 1.25rem;
    font-size: 0.875rem;
  }
  .legend span {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
  }
  i {
    width: 12px;
    height: 12px;
    border-radius: 3px;
  }
</style>
