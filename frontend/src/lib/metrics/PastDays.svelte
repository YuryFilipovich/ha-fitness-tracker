<script lang="ts">
  import { tick, untrack } from 'svelte'
  import { api, explain } from '../api'
  import { clock } from '../clock.svelte'
  import { firstDate } from '../exercises/log'
  import { distance, factorOf, units } from '../units.svelte'
  import { typedNumber, typedWhole } from '../key'

  type Field = 'steps' | 'distance_km' | 'sleep_min'
  type Day = {
    date: string
    steps: number | null
    distance_km: number | null
    sleep_min: number | null
    corrected: Record<Field, boolean>
  }
  type Answer = { days: Day[]; last_sync: string | null; today: string }
  type Change = Partial<Record<Field, number | null>>

  const PAGE = 7

  let { personId, openDate = '', now, sleep: tracksSleep, off, onoff }: {
    personId: number
    openDate?: string
    /** Today as the rest of the app knows it. A new day adds yesterday to the list. */
    now?: string
    /** Without a sleep sensor, sleep is left out. */
    sleep: boolean
    /** The days off, as far as the graphs reach. */
    off: Set<string>
    /** Opens the days off, for someone who uses them. */
    onoff?: (date: string) => void
  } = $props()

  let days = $state<Day[]>([])
  let today = $state('')
  let shown = $state(PAGE)
  let lastSync = $state<string | null>(null)
  let error = $state('')
  let busy = $state(false)
  let open = $state('') // date being edited
  let undo = $state<{ date: string; change: Change } | null>(null)
  let form = $state({ steps: '', distance: '', hours: '', minutes: '' })
  let formError = $state('')

  const base = $derived(`api/people/${personId}/days`)
  const editing = $derived(days.find((d) => d.date === open))

  function shift(date: string, n: number): string {
    const d = new Date(date + 'T00:00:00Z')
    d.setUTCDate(d.getUTCDate() + n)
    return d.toISOString().slice(0, 10)
  }

  function name(date: string): string {
    if (date === shift(today, -1)) return 'Yesterday'
    return new Date(date + 'T00:00:00Z').toLocaleDateString('en-GB', {
      timeZone: 'UTC',
      weekday: 'short',
      day: 'numeric',
      month: 'short',
      year: date.slice(0, 4) === today.slice(0, 4) ? undefined : 'numeric',
    })
  }

  function syncTime(iso: string): string {
    return new Date(iso).toLocaleString('en-GB', {
      timeZone: clock.timeZone,
      day: 'numeric',
      month: 'short',
      hour: '2-digit',
      minute: '2-digit',
    })
  }

  const sleepText = (min: number) => `${Math.floor(min / 60)} h ${min % 60} min`

  async function run(work: () => Promise<void>) {
    busy = true
    error = ''
    try {
      await work()
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }

  /** Shows the days from `from` up to yesterday. */
  async function load(from?: string) {
    const got = await api<Answer>(from ? `${base}?from=${from}` : base)
    today = got.today
    lastSync = got.last_sync
    const past = got.days.filter((d) => d.date < got.today)
    const list = from ? past : past.slice(0, PAGE)
    // A day opened by its date stays, because it may be open or about to be undone.
    days = [...list, ...days.filter((d) => d.date < (list.at(-1)?.date ?? ''))]
  }

  untrack(() =>
    run(async () => {
      await load()
      if (openDate) await show(openDate)
    }),
  )

  $effect(() => {
    if (!now || open) return
    const day = now
    // Only a new day or a closed form starts this, not its own result: a lost connection
    // would otherwise make it try again without a pause.
    untrack(() => {
      if (today && day > today && !busy) run(() => load(shift(day, -shown)))
    })
  })

  const earlier = () =>
    run(async () => {
      await load(shift(today, -(shown + PAGE)))
      shown += PAGE
    })

  /** Opens any past date, also one that is not in the list. */
  function pick(e: Event & { currentTarget: HTMLInputElement }) {
    const date = e.currentTarget.value
    if (date < firstDate || date >= today) return // also while the year is being typed
    run(() => show(date))
  }

  async function show(date: string) {
    if (!days.some((d) => d.date === date)) {
      const got = await api<Answer>(`${base}?from=${date}&to=${date}`)
      days = [...days, ...got.days].sort((a, b) => b.date.localeCompare(a.date))
    }
    if (open !== date) edit(days.find((d) => d.date === date)!)
    await tick()
    document.querySelector(`[data-date="${date}"]`)?.scrollIntoView({ block: 'center' })
  }

  /** Saved in km, which need not be a round number of miles. */
  const distanceField = (km: number | null) =>
    km === null ? '' : units.distance === 'km' ? String(km) : String(Number((km / (factorOf('mi') / 1000)).toFixed(2)))

  function edit(d: Day) {
    if (open === d.date) {
      open = ''
      return
    }
    open = d.date
    formError = ''
    form = {
      steps: d.steps?.toString() ?? '',
      distance: distanceField(d.distance_km),
      hours: d.sleep_min === null ? '' : String(Math.floor(d.sleep_min / 60)),
      minutes: d.sleep_min === null ? '' : String(d.sleep_min % 60),
    }
  }

  function put(date: string, change: Change, undoable: boolean) {
    return run(async () => {
      const before = days.find((d) => d.date === date)!
      const after = await api<Day>(`${base}/${date}`, { method: 'PUT', body: change })
      const back: Change = {}
      for (const f of Object.keys(change) as Field[]) back[f] = before.corrected[f] ? (before[f] ?? 0) : null
      days = days.map((d) => (d.date === date ? after : d))
      undo = undoable ? { date, change: back } : null
      open = ''
    })
  }

  function save(e: SubmitEvent) {
    e.preventDefault()
    if (!editing) return
    const steps = typedWhole(form.steps)
    const typed = typedNumber(form.distance)
    const hours = typedNumber(form.hours)
    const minutes = typedNumber(form.minutes)
    error = ''
    formError = Number.isNaN(steps)
      ? 'Steps must be a whole number.'
      : [typed, hours, minutes].some((n) => Number.isNaN(n))
        ? 'Use numbers only.'
        : ''
    if (formError) return
    const sleep = hours === null && minutes === null ? null : Math.round((hours ?? 0) * 60 + (minutes ?? 0))
    const change: Change = {}
    if (steps !== editing.steps) change.steps = steps
    // The rounded number in the field is no change by itself.
    if (form.distance !== distanceField(editing.distance_km)) {
      change.distance_km = typed === null ? null : Number(((typed * factorOf(units.distance)) / 1000).toFixed(4))
    }
    // An emptied night means "no sleep recorded", which is stored as 0.
    if (sleep !== editing.sleep_min) change.sleep_min = sleep ?? 0
    if (Object.keys(change).length === 0) {
      open = ''
      return
    }
    put(editing.date, change, true)
  }

  function automatic(d: Day) {
    const change: Change = {}
    for (const f of Object.keys(d.corrected) as Field[]) if (d.corrected[f]) change[f] = null
    put(d.date, change, true)
  }

  const isCorrected = (d: Day) => Object.values(d.corrected).some(Boolean)
</script>

<section data-part="past-day" class="card">
  <h2>Past days</h2>
  <p class="muted small">
    {#if lastSync}Last phone sync: {syncTime(lastSync)}{:else if today}No phone sync yet{/if}
  </p>

  {#if error}
    <p class="error" role="alert">{error}</p>
    {#if !today}<button class="btn" onclick={() => run(() => load())}>Try again</button>{/if}
  {/if}

  {#if undo}
    <div class="undo" role="status">
      <span>{name(undo.date)} saved</span>
      <button class="btn" disabled={busy} onclick={() => undo && put(undo.date, undo.change, false)}>Undo</button>
    </div>
  {/if}

  <ul>
    {#each days as d (d.date)}
      <li data-date={d.date}>
        <button class="day" aria-expanded={open === d.date} onclick={() => edit(d)}>
          <span class="when">
            {name(d.date)}
            {#if isCorrected(d)}<span class="muted small">corrected by hand</span>{/if}
            {#if off.has(d.date)}<span class="muted small">day off</span>{/if}
          </span>
          <span class="what">
            {#if d.steps === null}<span class="muted">No steps saved</span>
            {:else}<strong>{d.steps.toLocaleString('en-GB')}</strong> steps{/if}
            <span class="muted small">
              {[
                d.distance_km === null ? '' : distance(d.distance_km * 1000),
                d.sleep_min === null || !tracksSleep ? '' : `sleep ${sleepText(d.sleep_min)}`,
              ]
                .filter(Boolean)
                .join(' · ')}
            </span>
          </span>
        </button>

        {#if open === d.date}
          <form onsubmit={save}>
            <label>Steps <input inputmode="numeric" autocomplete="off" bind:value={form.steps} /></label>
            <label>Distance, {units.distance} <input inputmode="decimal" autocomplete="off" bind:value={form.distance} /></label>
            {#if tracksSleep}
              <label>Sleep, hours <input inputmode="numeric" autocomplete="off" bind:value={form.hours} /></label>
              <label>Sleep, minutes <input inputmode="numeric" autocomplete="off" bind:value={form.minutes} /></label>
            {/if}
            {#if formError}<p class="error wide" role="alert">{formError}</p>{/if}
            <button class="btn primary wide" disabled={busy}>Save</button>
            {#if isCorrected(d)}
              <button type="button" class="btn wide" disabled={busy} onclick={() => automatic(d)}>
                Use the phone’s values again
              </button>
            {/if}
            {#if onoff}
              <button type="button" class="btn wide" onclick={() => onoff(d.date)}>Rest, sick or holiday?</button>
            {/if}
          </form>
        {/if}
      </li>
    {/each}
  </ul>

  {#if days.length}
    <div class="more">
      <button class="btn" disabled={busy || shown + PAGE > 365} onclick={earlier}>Earlier days</button>
      <label class="muted small">Or open a date <input type="date" min={firstDate} max={shift(today, -1)} onchange={pick} /></label>
    </div>
  {/if}
</section>

<style>
  section {
    display: grid;
    gap: 0.5rem;
  }
  .small {
    font-size: 0.875rem;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  li + li {
    border-top: 1px solid var(--line);
  }
  .day {
    display: flex;
    justify-content: space-between;
    gap: 1rem;
    width: 100%;
    min-height: 56px;
    padding: 0.5rem 0;
    border: 0;
    background: none;
    text-align: left;
    cursor: pointer;
  }
  .when,
  .what {
    display: grid;
    align-content: center;
  }
  .what {
    text-align: right;
    font-variant-numeric: tabular-nums;
    display: block;
    align-self: center;
  }
  .what .small {
    display: block;
  }
  form,
  .more {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem;
    align-items: end;
    padding: 0.25rem 0 1rem;
  }
  label {
    display: grid;
    gap: 0.25rem;
    font-size: 0.875rem;
  }
  .wide {
    grid-column: 1 / -1;
  }
  .undo {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-left: 0.75rem;
    border-radius: 12px;
    background: var(--surface-2);
  }
</style>
