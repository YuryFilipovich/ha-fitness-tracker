<script lang="ts">
  import { flushSync } from 'svelte'
  import { apiIfChanged, explain } from '../api'
  import Bars from '../charts/Bars.svelte'
  import { addDays } from '../exercises/log'
  import { buckets, longDate, monthTitle, plural, shortDate, weekday, type Range } from '../progress'
  import Toast, { type Message } from '../Toast.svelte'
  import { deleteRace, deleteRun } from './actions'
  import PaceChart from './PaceChart.svelte'
  import RaceCard from './RaceCard.svelte'
  import RaceForm from './RaceForm.svelte'
  import RunForm from './RunForm.svelte'
  import { distance, factorOf, inDistance, units } from '../units.svelte'
  import {
    biggestWeek,
    clockTime,
    fastest,
    longest,
    longestYet,
    mainRace,
    paceOf,
    sumMetres,
    type Race,
    type Run,
    type RunningData,
  } from './running'

  let { personId, today, onsaved }: {
    personId: number
    /** Today as the rest of the app knows it. A new day reads the runs again. */
    today?: string
    onsaved: () => void
  } = $props()

  let data = $state.raw<RunningData | null>(null)
  let error = $state('')
  let editing = $state.raw<{ run?: Run } | { race: Race | undefined } | null>(null)
  let toast = $state.raw<Message | null>(null)
  let range = $state<Range>('weeks')
  let listed = $state(12)

  let latest = 0
  let tag = ''
  async function load() {
    const request = ++latest
    try {
      const got = await apiIfChanged<RunningData>(`api/people/${personId}/running`, tag)
      if (request !== latest) return
      if (got) {
        data = got.data
        tag = got.tag
      }
      error = ''
    } catch (err) {
      if (request === latest) error = explain(err)
    }
  }
  $effect(() => {
    void today
    void load()
  })

  const runs = $derived(data?.runs ?? [])
  const race = $derived(data ? mainRace(data.races, data.today) : null)
  const others = $derived(data?.races.filter((r) => r !== race) ?? [])
  const totals = $derived.by(() => {
    if (!data) return []
    const now = data.today
    const monday = addDays(now, -weekday(now))
    const year = now.slice(0, 4)
    const count = runs.filter((r) => r.date.startsWith(year)).length
    return [
      { name: 'This week', value: sumMetres(runs, monday, now), note: `${distance(sumMetres(runs, addDays(monday, -7), addDays(monday, -1)))} last week` },
      { name: 'This month', value: sumMetres(runs, `${now.slice(0, 7)}-01`, now), note: plural(runs.filter((r) => r.date.startsWith(now.slice(0, 7))).length, 'run') },
      { name: year, value: sumMetres(runs, `${year}-01-01`, now), note: plural(count, 'run') },
    ]
  })
  const bars = $derived(
    data
      ? buckets(range, data.today).map((b) => {
          const inside = runs.filter((r) => r.date >= b.from && r.date <= b.to)
          return {
            label: b.label,
            title: b.title,
            value: inside.length ? inDistance(inside.reduce((a, r) => a + r.distance_m, 0)) : null,
            note: inside.length ? plural(inside.length, 'run') : undefined,
          }
        })
      : [],
  )
  const records = $derived.by(() => {
    const far = longest(runs)
    const week = biggestWeek(runs)
    // The same run may be the fastest over several distances. It is listed once, for the longest.
    const quick = (units.distance === 'mi' ? [2, 3, 6] : [3, 5, 10])
      .map((n) => ({ n, run: fastest(runs, Math.floor(n * factorOf(units.distance))) }))
      .filter(({ run }, i, list) => run && run !== list[i + 1]?.run)
    return [
      ...(far ? [{ name: 'Longest run', value: distance(far.distance_m, 2), date: far.date }] : []),
      ...(week ? [{ name: 'Most in a week', value: distance(week.metres), date: week.monday }] : []),
      ...quick.flatMap(({ n, run }) =>
        run ? [{ name: `Best pace over ${n} ${units.distance} or more`, value: `${clockTime(paceOf(run))} /${units.distance}`, date: run.date }] : [],
      ),
    ]
  })
  const title = $derived(units.distance === 'mi' ? 'Miles' : 'Kilometres')
  const shown = (n: number) => distance(n * factorOf(units.distance))
  const firsts = $derived(longestYet(runs))
  const months = $derived.by(() => {
    const groups: { month: string; metres: number; runs: Run[] }[] = []
    for (const r of runs.slice(0, listed)) {
      const month = r.date.slice(0, 7)
      if (groups.at(-1)?.month !== month) {
        groups.push({ month, runs: [], metres: sumMetres(runs, `${month}-01`, `${month}-31`) })
      }
      groups.at(-1)!.runs.push(r)
    }
    return groups
  })

  const edit = (what: NonNullable<typeof editing>) => {
    toast = null
    flushSync(() => (editing = what))
  }

  async function saved(text: string) {
    editing = null
    toast = { text }
    await load()
    onsaved()
  }

  async function remove(text: string, work: () => Promise<() => Promise<void>>) {
    editing = null
    try {
      const back = await work()
      toast = {
        text,
        undo: async () => {
          await back()
          await load()
          onsaved()
        },
      }
      await load()
      onsaved()
    } catch (err) {
      toast = { text: `Not deleted. ${explain(err)}` }
    }
  }
</script>

<header class="page">
  <h1>Running</h1>
  {#if data}<button type="button" class="btn primary" onclick={() => edit({})}>Log a run</button>{/if}
</header>

{#if error}
  <p class="error" role="alert">
    {error} <button type="button" class="btn" onclick={load}>Try again</button>
  </p>
{/if}

{#if data}
  <div class="grid">
    <div class="race">
      {#if race}
        <RaceCard {race} {runs} today={data.today} onedit={() => edit({ race })} />
      {:else}
        <section data-part="race" class="card start" aria-label="Next race">
          <h2>Running towards a race?</h2>
          <p class="muted">Add it to see the days left, how far your longest run gets you, and an estimated finish time.</p>
          <button type="button" class="btn" onclick={() => edit({ race: undefined })}>Add a race</button>
        </section>
      {/if}
    </div>

    <section data-part="run-totals" class="card totals" aria-label="{title} so far">
      {#each totals as t}
        <div>
          <span class="muted">{t.name}</span>
          <strong>{distance(t.value)}</strong>
          <small class="muted">{t.note}</small>
        </div>
      {/each}
    </section>

    {#if race}
      <div class="wide races">
        {#each others as r (r.id)}
          <button type="button" class="btn" onclick={() => edit({ race: r })}>{r.name}, {longDate(r.date)}</button>
        {/each}
        <button type="button" class="btn quiet" onclick={() => edit({ race: undefined })}>Add another race</button>
      </div>
    {/if}

    <div class="half">
      <Bars
        {title}
        figure={shown(bars.reduce((a, b) => a + (b.value ?? 0), 0))}
        caption={range === 'weeks' ? 'in the last 12 weeks' : 'this year'}
        {bars}
        colour="var(--run)"
        format={shown}
        axis={(n) => String(+n.toFixed(1))}
        height={220}
        empty="{title} per week appear here from the first run."
      />
      <div class="range" role="group" aria-label="{title} per">
        <button type="button" aria-pressed={range === 'weeks'} onclick={() => (range = 'weeks')}>Per week</button>
        <button type="button" aria-pressed={range === 'months'} onclick={() => (range = 'months')}>Per month</button>
      </div>
    </div>
    <div class="half"><PaceChart {runs} /></div>

    <section data-part="runs" class="card list" aria-label="All runs">
      <h2>All runs</h2>
      {#if !runs.length}
        <p class="muted">No runs yet. Type in the distance and time from your watch or phone.</p>
      {/if}
      {#each months as g (g.month)}
        <h3><span>{monthTitle(`${g.month}-01`)}</span><span class="muted">{distance(g.metres)}</span></h3>
        <ul>
          {#each g.runs as r (r.id)}
            <li>
              <button type="button" onclick={() => edit({ run: r })}>
                <span class="when">{shortDate(r.date)}</span>
                <span class="what">
                  <strong>{distance(r.distance_m, 2)}</strong>
                  {#if firsts.has(r.id)}<span class="pill">Longest yet</span>{/if}
                  {#if r.note}<small class="muted note">{r.note}</small>{/if}
                </span>
                <span class="how">
                  <span>{clockTime(r.seconds)}</span>
                  <small class="muted">{clockTime(paceOf(r))} /{units.distance}{r.pulse ? ` · ${r.pulse} bpm` : ''}</small>
                </span>
              </button>
            </li>
          {/each}
        </ul>
      {/each}
      {#if runs.length > listed}
        <button type="button" class="btn" onclick={() => (listed += 30)}>Show more</button>
      {/if}
    </section>

    <section data-part="run-records" class="card best" aria-label="Running records">
      <h2>Records</h2>
      {#if records.length}
        <dl>
          {#each records as r}
            <div>
              <dt>{r.name}</dt>
              <dd>{r.value}</dd>
              <dd class="muted">{r.name === 'Most in a week' ? `from ${longDate(r.date)}` : longDate(r.date)}</dd>
            </div>
          {/each}
        </dl>
      {:else}
        <p class="muted">Your longest and fastest runs are collected here.</p>
      {/if}
    </section>
  </div>
{:else if !error}
  <p class="muted">Loading…</p>
{/if}

{#if editing && data}
  {#if 'race' in editing}
    <RaceForm
      {personId}
      race={editing.race}
      onsaved={saved}
      ondelete={(r) => remove(`${r.name} deleted`, () => deleteRace(personId, r))}
      onclose={() => (editing = null)}
    />
  {:else}
    <RunForm
      {personId}
      today={data.today}
      run={editing.run}
      onsaved={saved}
      ondelete={(r) => remove('Run deleted', () => deleteRun(personId, r))}
      onclose={() => (editing = null)}
    />
  {/if}
{/if}
<Toast bind:message={toast} />

<style>
  .page {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
  }
  .grid {
    display: grid;
    gap: 1rem;
  }
  .grid > * {
    min-width: 0;
  }
  .race {
    display: grid;
  }
  .start {
    display: grid;
    gap: 0.75rem;
    justify-items: start;
    align-content: center;
  }
  .start p {
    max-width: 46ch;
  }
  .totals {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 0.75rem;
  }
  .totals div {
    display: grid;
    align-content: start;
    min-width: 0;
  }
  .totals strong {
    font-size: 1.375rem;
    letter-spacing: -0.02em;
  }
  .races {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  .quiet {
    background: none;
    color: var(--muted);
  }
  .half {
    display: grid;
    gap: 0.5rem;
    align-content: start;
  }
  .half:has(.range) {
    position: relative;
  }
  .range {
    display: flex;
    gap: 4px;
    padding: 4px;
    justify-self: start;
    border-radius: 14px;
    background: var(--surface);
  }
  .range button {
    min-height: 44px;
    padding: 0 1rem;
    border: 0;
    border-radius: 10px;
    background: none;
    color: var(--muted);
  }
  .range button[aria-pressed='true'] {
    background: var(--surface-2);
    color: var(--text);
    font-weight: 600;
  }
  .list,
  .best {
    display: grid;
    gap: 0.75rem;
    align-content: start;
  }
  h3 {
    display: flex;
    justify-content: space-between;
    margin-top: 0.5rem;
    font-size: 0.9375rem;
  }
  h3 .muted {
    font-weight: 400;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    border-top: 1px solid var(--line);
  }
  li button {
    display: grid;
    grid-template-columns: 4rem 1fr auto;
    align-items: center;
    gap: 0.75rem;
    width: 100%;
    min-height: 60px;
    padding: 0.4rem 0;
    border: 0;
    background: none;
    text-align: left;
  }
  @media (hover: hover) {
    li button:hover strong {
      text-decoration: underline;
    }
  }
  .when {
    color: var(--muted);
  }
  .what {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0 0.5rem;
    min-width: 0;
  }
  .note {
    flex-basis: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .pill {
    padding: 0.1rem 0.55rem;
    border-radius: 99px;
    background: color-mix(in oklab, var(--run) 24%, var(--surface));
    font-size: 0.8125rem;
    font-weight: 600;
  }
  .how {
    display: grid;
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
  dl {
    display: grid;
    gap: 1rem;
    margin: 0;
  }
  dt {
    color: var(--muted);
    font-size: 0.875rem;
  }
  dd {
    margin: 0;
    font-size: 1.375rem;
    font-weight: 700;
    letter-spacing: -0.02em;
  }
  dd.muted {
    font-size: smaller;
    font-weight: 400;
    letter-spacing: 0;
  }
  .error {
    display: flex;
    align-items: center;
    gap: 1rem;
  }
  @media (min-width: 900px) {
    .grid {
      grid-template-columns: repeat(4, minmax(0, 1fr));
    }
    .wide {
      grid-column: 1 / -1;
    }
    .race,
    .list {
      grid-column: span 3;
    }
    .half {
      grid-column: span 2;
      align-content: stretch;
    }
    .totals div {
      align-content: center;
    }
    .totals {
      grid-template-columns: 1fr;
    }
    .totals strong {
      font-size: 1.75rem;
    }
    .best {
      align-self: start;
    }
    /* The choice sits in the corner of its own card. */
    .range {
      position: absolute;
      top: 0.9rem;
      right: 5rem;
      padding: 0;
    }
  }
</style>
