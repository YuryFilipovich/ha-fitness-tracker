<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import Trend from '../charts/Trend.svelte'
  import { addDays } from '../exercises/log'
  import Icon from '../Icon.svelte'
  import { longDate } from '../progress'
  import Toast, { type Message } from '../Toast.svelte'
  import { change, format, kinds, levels, points, type Body, type Entry } from './body'
  import BodyDialog from './BodyDialog.svelte'

  // Mounted afresh for each person, and only for the person's own login.
  let { personId, today }: {
    personId: number
    /** Only watched: the page can stay open past midnight, and then a new day can be added. */
    today: string
  } = $props()

  const path = untrack(() => `api/people/${personId}/body`)
  let body = $state.raw<Body | null>(null)
  let error = $state('')
  let editing = $state('')
  let toast = $state<Message | null>(null)
  let table = $state(false)
  const spans = [
    { days: 90, name: '3 months' },
    { days: 365, name: '1 year' },
    { days: 0, name: 'All' },
  ]
  let span = $state(90)

  async function load() {
    try {
      body = await api<Body>(path)
      error = ''
    } catch (err) {
      error = explain(err)
    }
  }
  $effect(() => {
    void today
    void load()
  })
  // A sensor may have been read since the page was last looked at.
  const look = () => document.visibilityState === 'visible' && !editing && void load()

  const charts = $derived.by(() => {
    if (!body) return []
    const { entries, today } = body
    const from = span ? addDays(today, -span) : (entries[0]?.date ?? today)
    return kinds().flatMap((kind) => {
      const all = points(entries, kind.id)
      if (!all.length) return []
      const shown = all.filter((p) => p.date >= from)
      const values = shown.flatMap((p) => [p.value, p.trend])
      return [{
        kind,
        shown,
        // One day needs some room around it.
        from: from < addDays(today, -7) ? from : addDays(today, -7),
        last: all.at(-1)!,
        moved: change(all, 30),
        levels: values.length ? levels(Math.min(...values), Math.max(...values), kind.factor) : [],
      }]
    })
  })

  /** The columns of the table: nobody needs an empty one. */
  const used = $derived(charts.map((c) => c.kind))
  const unsaved = $derived((body?.unsaved ?? []).map((u) => ({ ...u, kind: kinds().find((k) => k.id === u.field)! })))
  /** Readings that wait for someone to say which day they belong to. */
  const offered = $derived(Object.fromEntries(unsaved.flatMap((u) => (u.value === null ? [] : [[u.field, u.value]]))))
  let offering = $state(false)
  const signed = (by: number, unit: (n: number) => string) => (by < 0 ? '−' : '+') + unit(Math.abs(by))

  function saved(next: Body, before: Entry, deleted: boolean) {
    body = next
    editing = ''
    offering = false
    toast = {
      text: deleted ? 'Measurements deleted' : 'Measurements saved',
      undo: async () => {
        const { date, weight_g, fat_permille, waist_mm } = before
        body = await api<Body>(`${path}/${date}`, { method: 'PUT', body: { weight_g, fat_permille, waist_mm } })
      },
    }
  }
</script>

<svelte:document onvisibilitychange={look} />

{#if error}
  <p class="card error" role="alert">{error} <button type="button" class="btn" onclick={load}>Try again</button></p>
{:else if body?.on}
  <section data-part="body" class="card" aria-label="Measurements">
    <header>
      <div>
        <h2>Weight, body fat and waist</h2>
        <p class="muted private"><Icon name="lock" size={16} />Only your login sees this</p>
      </div>
      <button type="button" class="btn primary" onclick={() => (editing = body!.today)}>Add measurements</button>
    </header>
    {#if unsaved.length}
      <div class="unsaved">
        <div>
          {#each unsaved as u (u.field)}
            <p>
              {#if u.value === null}
                <strong>{u.kind.name}:</strong> the sensor has no value that can be saved right now.
              {:else}
                <strong>{u.kind.name}: {format(u.value, u.kind)}</strong> from the sensor, not saved yet.
              {/if}
            </p>
          {/each}
          {#if unsaved.some((u) => u.reason === 'undated')}
            <p class="muted small">The sensor does not say when you measured, and its first value can be old. Save it for the right day here. New values are saved by themselves on the day they arrive.</p>
          {:else if unsaved.some((u) => u.reason === 'restart')}
            <p class="muted small">Home Assistant was restarted, so it is not clear whether this is new. It is saved by itself once the phone sends it again.</p>
          {/if}
        </div>
        {#if Object.keys(offered).length}
          <button type="button" class="btn" onclick={() => ((offering = true), (editing = body!.today))}>Choose the day</button>
        {/if}
      </div>
    {/if}
    {#if charts.length}
      <div class="tools">
        <div class="range" role="group" aria-label="Period of the measurements">
          {#each spans as s}
            <button type="button" aria-pressed={span === s.days} onclick={() => (span = s.days)}>{s.name}</button>
          {/each}
        </div>
        <button type="button" class="view" aria-pressed={table} onclick={() => (table = !table)}>{table ? 'Graph' : 'All entries'}</button>
      </div>
      {#if table}
        <div class="scroll">
          <table>
            <thead><tr><th>Day</th>{#each used as k}<th>{k.name}</th>{/each}<td></td></tr></thead>
            <tbody>
              {#each [...body.entries].reverse() as e (e.date)}
                <tr>
                  <th scope="row">{longDate(e.date)}</th>
                  {#each used as k}<td>{e[k.id] === null ? '–' : format(e[k.id]!, k)}</td>{/each}
                  <td><button type="button" class="view" aria-label="Edit {longDate(e.date)}" onclick={() => (editing = e.date)}>Edit</button></td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {:else}
        <div class="charts">
          {#each charts as c (c.kind.id)}
            <div class="chart">
              <h3>{c.kind.name}</h3>
              <p class="figure">{format(c.last.trend, c.kind)}</p>
              <p class="muted small">
                Average of the week up to {longDate(c.last.date)}{#if c.moved}, {signed(c.moved.by, (n) => format(n, c.kind))} since {longDate(c.moved.since)}{/if}
              </p>
              {#if c.shown.length}
                <Trend title={c.kind.name} points={c.shown} from={c.from} to={body.today} levels={c.levels} format={(n) => format(n, c.kind)} />
              {:else}
                <p class="muted none">Nothing measured in the last {span === 90 ? '3 months' : 'year'}.</p>
              {/if}
            </div>
          {/each}
        </div>
        <p class="muted small key"><span><i></i>Trend: average of 7 days</span><span><b></b>Single measurements</span></p>
      {/if}
    {:else}
      <p class="muted">Your trend starts with the first entry. Weight goes up and down from day to day, so the line shows the average of a week.</p>
    {/if}
  </section>
{/if}
{#if body && editing}
  <BodyDialog {path} {body} date={editing} offered={offering ? offered : {}} onsaved={saved} onclose={() => ((editing = ''), (offering = false))} />
{/if}
<Toast bind:message={toast} />

<style>
  section {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 1rem;
  }
  header,
  .tools {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
  }
  .unsaved {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.875rem 1rem;
    border-radius: 14px;
    background: var(--bg);
  }
  .unsaved > div {
    flex: 1 1 260px;
    display: grid;
    gap: 0.25rem;
  }
  .private {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    font-size: 0.875rem;
  }
  .range {
    display: flex;
    gap: 4px;
    padding: 4px;
    border-radius: 14px;
    background: var(--bg);
  }
  .range button,
  .view {
    min-height: 44px;
    padding: 0 0.9rem;
    border: 0;
    border-radius: 10px;
    background: none;
    color: var(--muted);
  }
  .view {
    padding: 0 0.5rem;
  }
  .range button[aria-pressed='true'] {
    background: var(--surface-2);
    color: var(--text);
    font-weight: 600;
  }
  .charts {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 400px), 1fr));
    gap: 1.5rem;
  }
  .chart {
    min-width: 0;
  }
  h3 {
    font-size: 1rem;
  }
  .small {
    font-size: 0.875rem;
  }
  .chart .small {
    margin-bottom: 0.75rem;
  }
  .none {
    padding: 2rem 0;
  }
  .key,
  .key span {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.25rem 1.25rem;
  }
  .key span {
    gap: 0.5rem;
  }
  .key i {
    width: 18px;
    border-top: 2.5px solid var(--body);
  }
  .key b {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--body);
    opacity: 0.45;
  }
  .scroll {
    max-height: 420px;
    overflow: auto;
  }
  table {
    width: 100%;
    border-collapse: collapse;
    font-variant-numeric: tabular-nums;
  }
  tr {
    border-bottom: 1px solid var(--line);
  }
  th {
    font-weight: 400;
    text-align: start;
  }
  td,
  thead th:not(:first-child) {
    text-align: end;
  }
  thead {
    color: var(--muted);
    font-size: 0.875rem;
  }
  thead th,
  tbody th {
    padding: 0.35rem 0;
  }
</style>
