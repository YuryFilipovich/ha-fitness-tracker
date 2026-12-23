<script module lang="ts">
  export type Import = { id: number; source: string; created_at: string; days: number; from: string; to: string }
</script>

<script lang="ts">
  import { onDestroy, untrack } from 'svelte'
  import { api, explain } from '../api'
  import Spark from '../charts/Spark.svelte'
  import { clock } from '../clock.svelte'
  import Dialog from '../Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { newKey } from '../key'
  import type { Person } from '../people'
  import { distance } from '../units.svelte'
  import { hours, longDate, plural, whole } from '../progress'
  import type { DayValues, Found } from './days'
  import type { Answer, Ask } from './worker'

  let { person, timeZone, onsaved, onclose }: {
    person: Person
    timeZone: string
    onsaved: (list: Import[], text: string) => void
    onclose: () => void
  } = $props()

  type Metric = 'steps' | 'distance' | 'sleep'
  type Count = { empty: number; same: number; different: number; corrected: number }
  const metrics = [
    { id: 'steps', name: 'Steps', of: (d: DayValues) => d.steps, format: whole, colour: 'var(--steps)' },
    { id: 'distance', name: 'Distance', of: (d: DayValues) => d.distance_km, format: (n: number) => distance(n * 1000), colour: 'var(--steps)' },
    { id: 'sleep', name: 'Sleep', of: (d: DayValues) => d.sleep_min, format: hours, colour: 'var(--sleep)' },
  ] as const

  const path = untrack(() => `api/people/${person.id}/imports`)
  const key = newKey()
  const today = new Intl.DateTimeFormat('en-CA', { timeZone: untrack(() => timeZone) || clock.timeZone || undefined }).format(new Date())

  let worker: Worker | null = null
  let reading = $state<number | null>(null)
  let error = $state('')
  let over = $state(false)
  let found = $state.raw<Found | null>(null)
  let off = $state<string[]>([])
  let wanted = $state<Record<Metric, boolean>>({ steps: true, distance: true, sleep: untrack(() => person.sleep_sensor !== '') })
  let from = $state('')
  let counts = $state.raw<Record<Metric, Count> | null>(null)
  let replace = $state(false)
  let replaceCorrected = $state(false)
  let saving = $state(false)

  onDestroy(() => worker?.terminate())

  function ask(what: Ask) {
    worker ??= Object.assign(new Worker(new URL('./worker.ts', import.meta.url), { type: 'module' }), {
      onmessage: ({ data }: MessageEvent<Answer>) => {
        if ('progress' in data) return void (reading = data.progress)
        reading = null
        if ('error' in data) return void (error = data.error)
        const first = !found
        found = data.found
        if (first) from = found.days[0]?.date ?? ''
        if (!found.days.length) error = 'There are no finished days in this file.'
      },
      onerror: () => {
        reading = null
        error = 'This file could not be read here. Try it on a computer.'
        worker?.terminate()
        worker = null
      },
    })
    worker.postMessage(what)
  }

  function choose(files: FileList | null | undefined) {
    if (!files?.length) return
    error = ''
    found = null
    off = []
    reading = 0
    ask({ files: [...files], today, timeZone })
  }

  function toggle(id: string) {
    off = off.includes(id) ? off.filter((o) => o !== id) : [...off, id]
    ask({ off: [...off] })
  }

  const days = $derived(found?.days.filter((d) => d.date >= from) ?? [])
  const shown = $derived(
    metrics.flatMap((m) => {
      const own = days.filter((d) => m.of(d) !== null)
      return own.length ? [{ ...m, days: own.length, average: own.reduce((a, d) => a + m.of(d)!, 0) / own.length }] : []
    }),
  )
  const chosen = $derived(shown.filter((m) => wanted[m.id]))
  const sum = (what: keyof Count) => (counts ? chosen.reduce((a, m) => a + counts![m.id][what], 0) : 0)
  const writes = $derived(sum('empty') + (replace ? sum('different') : 0) + (replaceCorrected ? sum('corrected') : 0))
  /** The average of each month, so that a hole or a jump in the file is easy to see. */
  const months = $derived.by(() => {
    const main = shown[0]
    if (!main) return []
    const groups = new Map<string, number[]>()
    for (const d of days) {
      const value = main.of(d)
      const month = d.date.slice(0, 7)
      if (!groups.has(month)) groups.set(month, [])
      if (value !== null) groups.get(month)!.push(value)
    }
    return [...groups.values()].map((v) => (v.length ? v.reduce((a, n) => a + n, 0) / v.length : 0)).slice(-48)
  })

  let latest = 0
  $effect(() => {
    const list = days
    counts = null
    if (!list.length) return
    const request = ++latest
    // A date is typed digit by digit.
    const timer = setTimeout(async () => {
      try {
        const got = await api<Record<Metric, Count>>(`${path}/check`, { method: 'POST', body: { days: list } })
        if (request === latest) counts = got
      } catch (err) {
        if (request === latest) error = explain(err)
      }
    }, 150)
    return () => clearTimeout(timer)
  })

  async function save() {
    if (!found || saving) return
    saving = true
    error = ''
    try {
      const content = days
        .map((d) => ({
          date: d.date,
          steps: wanted.steps ? d.steps : null,
          distance_km: wanted.distance ? d.distance_km : null,
          sleep_min: wanted.sleep ? d.sleep_min : null,
        }))
        .filter((d) => d.steps !== null || d.distance_km !== null || d.sleep_min !== null)
      const list = await api<Import[]>(path, {
        method: 'POST',
        body: { key, source: found.source, replace, replace_corrected: replaceCorrected, days: content },
      })
      onsaved(list, `Imported from ${found.source}: ${list[0].days === 1 ? '1 day' : `${whole(list[0].days)} days`}. You can undo it below.`)
    } catch (err) {
      error = `Not imported. ${explain(err)}`
    } finally {
      saving = false
    }
  }
</script>

{#snippet picker(text: string)}
  <label
    class={['drop', { over }]}
    ondragover={(e) => { e.preventDefault(); over = true }}
    ondragleave={() => (over = false)}
    ondrop={(e) => { e.preventDefault(); over = false; choose(e.dataTransfer?.files) }}
  >
    <input type="file" multiple aria-label="Choose the exported file" onchange={(e) => { choose(e.currentTarget.files); e.currentTarget.value = '' }} />
    <strong>{text}</strong>
    <span class="muted wide">or drop it here</span>
  </label>
{/snippet}

<Dialog title="Import past days for {person.name}" {onclose}>
  <div class="steps">
    {#if reading !== null}
      <div class="reading" role="status">
        <p><strong>Reading the file…</strong></p>
        <progress value={reading || undefined} max="1"></progress>
        <p class="muted small">A large Apple Health export can take a minute or two. Keep this window open.</p>
      </div>
    {:else if !found?.days.length}
      {@render picker('Choose the exported file')}
      <p class="muted small lock"><Icon name="lock" size={18} />The file stays on this device. Only the totals of each day go to your Home Assistant.</p>
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <div class="how">
        <h3>How do I get the file?</h3>
        <details>
          <summary>iPhone and Apple Watch</summary>
          <p>In <strong>Health</strong>, tap your picture, then <strong>Export All Health Data</strong>. Preparing it can take a few minutes. Save the zip file to Files, or send it to your computer, and choose it here. There is no need to unpack it.</p>
        </details>
        <details>
          <summary>Samsung Health</summary>
          <p>Open <strong>Settings</strong> in Samsung Health and choose <strong>Download personal data</strong>. It creates a folder under Downloads. Compress that folder to a zip file and choose it here.</p>
        </details>
        <details>
          <summary>Garmin</summary>
          <p>In your Garmin account, open the data management page and request an export of your data. Garmin sends a link to a zip file by email.</p>
        </details>
        <details>
          <summary>Fitbit and Google Health</summary>
          <p>Go to <strong>takeout.google.com</strong>, choose only Google Health or Fitbit, and download the zip file. If there are several parts, choose them all at once.</p>
        </details>
        <details>
          <summary>Google Fit</summary>
          <p>Go to <strong>takeout.google.com</strong>, choose only Fit, and download the zip file. It brings steps and distance, not sleep. The headings must be in English, which depends on the language of your Google Account.</p>
        </details>
        <details>
          <summary>CSV file, for anything else</summary>
          <p>One line per day. The first line names the columns. Leave out what you do not have.</p>
          <pre>date,steps,distance_km,sleep_minutes
2026-11-02,8450,6.2,432
2026-11-03,11200,8.1,405</pre>
          <p>Also understood: <code>distance_mi</code>, <code>distance_m</code> and <code>sleep_hours</code>. The records downloaded from this app work too.</p>
        </details>
      </div>
    {:else}
      <div>
        <p class="figure">{plural(days.length, 'day')}</p>
        <p class="muted">from {found.source}{#if days.length}, {longDate(days[0].date)} to {longDate(days.at(-1)!.date)}{/if}</p>
      </div>
      {#if months.length > 1}
        <div>
          <div class="months"><Spark values={months} colour={shown[0].colour} label="{shown[0].name}, average of each month" /></div>
          <small class="muted">{shown[0].name}, average of each month</small>
        </div>
      {/if}

      <fieldset>
        <legend>What to import</legend>
        {#each shown as m (m.id)}
          <label class="line">
            <input type="checkbox" bind:checked={wanted[m.id]} />
            <span>
              <strong>{m.name}</strong>
              <small class="muted">{plural(m.days, 'day')}, {m.format(m.average)} on average{#if counts?.[m.id].same} · {whole(counts[m.id].same)} already the same{/if}</small>
              {#if m.id === 'sleep' && !person.sleep_sensor}
                <small class="muted">The app hides sleep for {person.name}, because no sleep sensor is chosen. Imported nights appear once there is one.</small>
              {/if}
            </span>
          </label>
        {/each}
        <label class="since">
          <span>Start with</span>
          <input type="date" min={found.days[0].date} max={found.days.at(-1)!.date} bind:value={() => from, (v) => v && (from = v)} />
        </label>
      </fieldset>

      {#if found.sources.length > 1}
        <details>
          <summary>Phones, watches and apps in this file ({found.sources.length - off.length} of {found.sources.length} used)</summary>
          <p class="muted small">
            If two recorded at the same time, only one counts: first the watch, then the phone, then apps. Leave out what
            does not belong to {person.name} or counts wrongly.
          </p>
          {#each found.sources as s (s.id)}
            <label class="line">
              <input type="checkbox" checked={!off.includes(s.id)} onchange={() => toggle(s.id)} />
              <span>
                <strong>{s.name}</strong>
                <small class="muted">
                  {[s.steps ? `${whole(s.steps)} steps` : '', s.nights ? plural(s.nights, 'night') : ''].filter(Boolean).join(', ') || 'Distance only'},
                  {longDate(s.from)} to {longDate(s.to)}
                </small>
              </span>
            </label>
          {/each}
        </details>
      {/if}

      {#if days.length}
        <div class="look">
          <h3>Compare a few days with your phone</h3>
          <table>
            <thead><tr><td></td>{#each chosen as m}<th>{m.name}</th>{/each}</tr></thead>
            <tbody>
              {#each days.slice(-3).reverse() as d (d.date)}
                <tr><th scope="row">{longDate(d.date)}</th>{#each chosen as m}<td>{m.of(d) === null ? '–' : m.format(m.of(d)!)}</td>{/each}</tr>
              {/each}
            </tbody>
          </table>
          <p class="muted small">
            {found.source === 'Apple Health' ? 'Small differences are normal, because Health combines the watch and the phone in its own way.' : 'If they differ a lot, do not import.'}
            {#if found.impossible}{plural(found.impossible, 'impossible value')} left out.{/if}
          </p>
        </div>
      {/if}

      {#if counts && chosen.length}
        <fieldset>
          <legend>Days that already have a value</legend>
          <p>
            {sum('empty') ? `${plural(sum('empty'), 'empty value')} will be filled.` : 'Nothing is empty.'}
            {sum('different') + sum('corrected') ? 'What is already there stays, unless you choose otherwise:' : ''}
          </p>
          {#if sum('different')}
            <label class="line">
              <input type="checkbox" bind:checked={replace} />
              <span>Also replace {plural(sum('different'), 'different value')} from your sensors or an earlier import</span>
            </label>
          {/if}
          {#if sum('corrected')}
            <label class="line">
              <input type="checkbox" bind:checked={replaceCorrected} />
              <span>Also replace {plural(sum('corrected'), 'value')} you corrected by hand</span>
            </label>
          {/if}
        </fieldset>
      {/if}

      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <div class="end">
        <button type="button" class="btn primary" disabled={saving || !counts || !writes} onclick={save}>
          {saving ? 'Importing…' : counts && !writes ? 'Nothing to import' : `Import ${counts ? plural(writes, 'value') : ''}`}
        </button>
        <button type="button" class="btn" disabled={saving} onclick={() => { found = null; error = '' }}>Choose another file</button>
      </div>
      <p class="muted small">You can undo the import at any time in Settings.</p>
    {/if}
  </div>
</Dialog>

<style>
  .steps {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 1.1rem;
  }
  .drop {
    position: relative;
    display: grid;
    place-content: center;
    justify-items: center;
    gap: 0.25rem;
    min-height: 130px;
    padding: 1rem;
    border: 2px dashed var(--line);
    border-radius: 20px;
    background: var(--bg);
    text-align: center;
    cursor: pointer;
  }
  .drop.over,
  .drop:hover {
    border-color: var(--accent);
  }
  .drop:focus-within {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .drop input {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    opacity: 0;
    cursor: pointer;
  }
  @media (hover: none) {
    .drop .wide {
      display: none;
    }
  }
  .lock {
    display: flex;
    gap: 0.5rem;
  }
  .lock :global(svg) {
    flex: none;
  }
  .small {
    font-size: 0.875rem;
  }
  h3,
  legend {
    padding: 0;
    font-size: 1rem;
    font-weight: 600;
  }
  .how h3 {
    margin-bottom: 0.25rem;
  }
  details {
    border-top: 1px solid var(--line);
  }
  .how details:last-child {
    border-bottom: 1px solid var(--line);
  }
  summary {
    padding: 0.7rem 0;
    cursor: pointer;
  }
  details p,
  pre {
    margin: 0 0 0.75rem;
  }
  pre {
    overflow-x: auto;
    padding: 0.75rem;
    border-radius: 12px;
    background: var(--bg);
    font-size: 0.8125rem;
  }
  .reading {
    display: grid;
    gap: 0.75rem;
    padding: 1.5rem 0;
  }
  progress {
    width: 100%;
    height: 12px;
    accent-color: var(--accent);
  }
  .months {
    height: 56px;
  }
  fieldset {
    display: grid;
    gap: 0.25rem;
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend {
    margin-bottom: 0.25rem;
  }
  .line {
    display: flex;
    align-items: start;
    gap: 0.75rem;
    padding: 0.5rem 0;
    cursor: pointer;
  }
  .line input {
    flex: none;
    width: 24px;
    height: 24px;
    margin: 0;
    accent-color: var(--accent);
  }
  .line span {
    display: grid;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .since {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
  }
  .since span {
    font-weight: 600;
  }
  .since input {
    width: auto;
    min-width: 0;
  }
  table {
    width: 100%;
    border-collapse: collapse;
    font-variant-numeric: tabular-nums;
  }
  tbody tr {
    border-top: 1px solid var(--line);
  }
  th,
  td {
    padding: 0.45rem 0;
    font-weight: 400;
    text-align: end;
  }
  tbody th {
    text-align: start;
  }
  thead {
    color: var(--muted);
    font-size: 0.875rem;
  }
  .look {
    display: grid;
    gap: 0.4rem;
  }
  .end {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  .end .primary {
    flex: 1 1 200px;
  }
</style>
