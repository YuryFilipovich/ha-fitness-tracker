<script lang="ts">
  import { formatTotal } from '../exercises/log'
  import { apiIfChanged } from '../api'
  import Icon from '../Icon.svelte'
  import { plural, shortDate, weekday } from '../progress'
  import { remaining, type WeeklyGoals } from './goals'

  let { personId, date, today, refreshes, onopen }: {
    personId: number
    /** The day on the screen. The rings show its week, up to that day. */
    date: string
    today: string
    refreshes: number
    /** Opens an exercise to log it. */
    onopen: (slug: string) => void
  } = $props()

  let week = $state.raw<WeeklyGoals | null>(null)
  let tag = ''
  let asked = ''
  $effect(() => {
    if (!refreshes) return
    const wanted = date
    if (asked !== wanted) tag = ''
    asked = wanted
    apiIfChanged<WeeklyGoals>(`api/people/${personId}/weekly-goals?date=${wanted}`, tag).then(
      (got) => {
        if (!got || asked !== wanted) return
        week = got.data
        tag = got.tag
      },
      () => {}, // the last rings stay; the screen already says when there is no connection
    )
  })

  const left = $derived(6 - weekday(date))
  const reached = $derived(week?.goals.filter((g) => g.done >= g.target).length ?? 0)
  const R = 34
  const round = 2 * Math.PI * R
</script>

{#if week?.on && week.goals.length}
  <section data-part="weekly-goals" class="card" aria-label="Weekly goals">
    <header>
      <h2>{week.from <= today && date === today ? 'This week' : `Week of ${shortDate(week.from)}`}</h2>
      <p class="muted">
        {#if reached === week.goals.length}
          {week.goals.length === 1 ? 'Goal reached' : 'All goals reached'}
        {:else if date !== today}
          Up to {shortDate(date)}
        {:else}
          {left ? `${plural(left + 1, 'day')} left with today` : 'Last day'}
        {/if}
      </p>
    </header>
    <ul>
      {#each week.goals as g (g.exercise_id)}
        {const share = $derived(g.done / g.target)}
        {const percent = $derived(share >= 1 ? 100 : Math.min(99, Math.floor(share * 100)))}
        <li>
          <button type="button" onclick={() => onopen(g.slug)} aria-label="{g.name}: {percent}%, {formatTotal(g.done, g)} of {formatTotal(g.target, g)}">
            <span class="dial">
              <svg viewBox="0 0 80 80" aria-hidden="true">
                <circle cx="40" cy="40" r={R} class="track" />
                {#if share > 0}<circle cx="40" cy="40" r={R} class="fill" stroke-dasharray="{round * Math.min(1, share)} {round}" />{/if}
              </svg>
              {#if share >= 1}<Icon name="check" size={28} />{:else}<strong>{percent}%</strong>{/if}
            </span>
            <span class="text">
              <strong>{g.name}</strong>
              <span>{formatTotal(g.done, g)} of {formatTotal(g.target, g)}</span>
              <small class="muted">{remaining(g)}</small>
            </span>
          </button>
        </li>
      {/each}
    </ul>
  </section>
{/if}

<style>
  section {
    display: grid;
    gap: 0.75rem;
    min-width: 0;
  }
  header {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: 0.25rem 1rem;
  }
  ul {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 230px), 1fr));
    gap: 0.25rem 1rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  button {
    display: flex;
    align-items: center;
    gap: 0.9rem;
    width: 100%;
    padding: 0.4rem;
    border: 0;
    border-radius: 14px;
    background: none;
    text-align: start;
  }
  @media (hover: hover) {
    button:hover {
      background: var(--surface-2);
    }
  }
  .dial {
    flex: none;
    position: relative;
    display: grid;
    place-items: center;
    width: 76px;
    height: 76px;
    color: var(--good);
  }
  .dial strong {
    color: var(--text);
    font-size: 1.0625rem;
    letter-spacing: -0.02em;
  }
  .dial svg:first-child {
    position: absolute;
    inset: 0;
    transform: rotate(-90deg);
  }
  circle {
    fill: none;
    stroke-width: 8;
  }
  .track {
    stroke: var(--surface-2);
  }
  button:hover .track {
    stroke: var(--line);
  }
  .fill {
    stroke: var(--exercise);
    stroke-linecap: round;
    transition: stroke-dasharray 0.6s ease-out;
  }
  .text {
    display: grid;
    min-width: 0;
    overflow-wrap: anywhere;
    line-height: 1.3;
  }
</style>
