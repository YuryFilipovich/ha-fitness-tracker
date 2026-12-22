<script lang="ts">
  import { flushSync, onMount } from 'svelte'
  import { api, ApiError, explain } from '../api'
  import DaySwitch from './DaySwitch.svelte'
  import ExerciseForm from './ExerciseForm.svelte'
  import { loadDraft, moveDraft, removeDraft, toLog, type Draft } from './draft'
  import { describe, formatAmount, formatDate, isEmpty, sameLog, sum, type Day, type DayExercise, type Log } from './log'

  let { personId }: { personId: number } = $props()

  interface Toast {
    text: string
    /** Puts the day back to `log`, provided it still holds `expected`. */
    undo?: { date: string; slug: string; log: Log; expected: Log }
  }

  let day = $state<Day | null>(null)
  let open = $state<string | null>(null)
  let note = $state('')
  let problem = $state('')
  let loading = $state(false)
  let saving = $state(false)
  let toast = $state<Toast | null>(null)

  const exercise = $derived(day?.exercises.find((x) => x.slug === open))
  const nothingLogged = $derived(day !== null && day.exercises.every((x) => isEmpty(x.log)))

  // Read again whenever the list comes back, because drafts change while a form is open.
  const drafts = $derived.by((): Record<string, Draft | null> => {
    if (!day || open) return {}
    const { date, exercises } = day
    return Object.fromEntries(exercises.map((x) => [x.slug, loadDraft(personId, date, x.slug)]))
  })

  const dayPath = (date: string) => `api/people/${personId}/exercise-days/${date}`

  const isConflict = (error: unknown) => error instanceof ApiError && error.status === 409

  async function fetchDay(date: string): Promise<Day> {
    const fetched = await api<Day>(dayPath(date))
    for (const x of fetched.exercises) {
      // The save went through but its answer was lost.
      const draft = loadDraft(personId, fetched.date, x.slug)
      if (draft && !draft.timer && sameLog(toLog(draft), x.log)) removeDraft(personId, fetched.date, x.slug)
    }
    return fetched
  }

  let latest = 0
  async function show(date: string) {
    const request = ++latest
    loading = true
    problem = ''
    try {
      const next = await fetchDay(date)
      if (request !== latest) return
      note = ''
      if (open && day && next.date !== day.date) {
        const target = next.exercises.find((x) => x.slug === open)
        const outcome = target && moveDraft(personId, open, day.date, next.date, target.log)
        if (outcome === 'kept') note = `Your unsaved numbers for ${formatDate(day.date)} are kept on that day.`
        if (!target) open = null
      }
      day = next
    } catch (error) {
      if (request === latest) problem = explain(error)
    } finally {
      if (request === latest) loading = false
    }
  }

  onMount(() => {
    void show('today')
    // A phone brings back yesterday evening's screen in the morning.
    const refresh = () => {
      if (document.visibilityState !== 'visible' || open || saving) return
      void show(!day || day.date === day.today ? 'today' : day.date)
    }
    document.addEventListener('visibilitychange', refresh)
    return () => document.removeEventListener('visibilitychange', refresh)
  })

  /** Rendered within the tap itself, which iOS requires for opening the number pad. */
  function openForm(slug: string) {
    note = ''
    toast = null
    flushSync(() => (open = slug))
    window.scrollTo(0, 0)
  }

  const put = (date: string, slug: string, log: Log, expected: Log) =>
    api(`${dayPath(date)}/${slug}`, { method: 'PUT', body: { log, expected } })

  function apply(date: string, slug: string, log: Log) {
    const shown = day?.date === date ? day.exercises.find((x) => x.slug === slug) : undefined
    if (shown) shown.log = log
  }

  async function save(date: string, x: DayExercise, log: Log, base: Log) {
    saving = true
    try {
      await put(date, x.slug, log, base)
    } catch (error) {
      if (!isConflict(error)) return { ok: false as const, message: `Not saved. ${explain(error)}` }
      try {
        const current = (await fetchDay(date)).exercises.find((e) => e.slug === x.slug)!.log
        apply(date, x.slug, current)
        return { ok: false as const, changedTo: current }
      } catch (again) {
        return { ok: false as const, message: `Not saved. ${explain(again)}` }
      }
    } finally {
      saving = false
    }
    removeDraft(personId, date, x.slug)
    apply(date, x.slug, log)
    if (open === x.slug) open = null
    toast = {
      text: isEmpty(log) ? `${x.name} deleted` : `${x.name} saved: ${formatAmount(sum(log), x.unit)}`,
      undo: { date, slug: x.slug, log: base, expected: log },
    }
    return { ok: true as const }
  }

  async function undo() {
    const step = toast?.undo
    if (!step || saving) return
    saving = true
    try {
      await put(step.date, step.slug, step.log, step.expected)
      apply(step.date, step.slug, step.log)
      toast = { text: 'Undone' }
    } catch (error) {
      toast =
        isConflict(error)
          ? { text: 'Not undone: this day was changed again since.' }
          : { text: `Not undone. ${explain(error)}`, undo: step }
    } finally {
      saving = false
    }
  }

  $effect(() => {
    if (!toast || saving) return
    const timer = setTimeout(() => (toast = null), toast.undo ? 10_000 : 4_000)
    return () => clearTimeout(timer)
  })
</script>

<section aria-label="Exercises">
  {#if exercise}
    <header>
      <button type="button" class="back" aria-label="Back" onclick={() => (open = null)}>‹</button>
      <h2>{exercise.name}</h2>
    </header>
  {/if}

  {#if day}
    <DaySwitch date={day.date} today={day.today} disabled={saving} onchange={show} />
  {/if}
  {#if problem}
    <p class="problem" role="alert">
      {problem}
      <button type="button" class="btn" onclick={() => show(day?.date ?? 'today')}>Try again</button>
    </p>
  {/if}

  {#if day && exercise}
    {#key `${day.date} ${exercise.slug}`}
      <ExerciseForm
        {personId}
        date={day.date}
        {exercise}
        {note}
        busy={saving || loading}
        onsave={(log, base) => save(day!.date, exercise!, log, base)}
        onclose={() => (open = null)}
      />
    {/key}
  {:else if day}
    {#if nothingLogged}
      <p class="hint">Nothing logged on this day yet. Tap an exercise to add it.</p>
    {/if}
    <ul>
      {#each day.exercises as x (x.slug)}
        <li>
          <button type="button" class="card" onclick={() => openForm(x.slug)}>
            <span class="name">{x.name}</span>
            {#if isEmpty(x.log)}
              <span class="add">+ Add</span>
            {:else}
              <span class="amount">{formatAmount(sum(x.log), x.unit)}</span>
            {/if}
            {#if drafts[x.slug]}
              <small class="unsaved">{drafts[x.slug]?.timer ? 'Timer running' : 'Not saved yet'}</small>
            {:else if x.log.sets.length > 1}
              <small>{describe(x.log, x.unit)}</small>
            {/if}
          </button>
        </li>
      {/each}
    </ul>
  {:else if !problem}
    <p class="hint">Loading…</p>
  {/if}

  {#if toast}
    <div class="toast" role="status">
      <span>{toast.text}</span>
      {#if toast.undo}
        <button type="button" disabled={saving} onclick={undo}>Undo</button>
      {/if}
    </div>
  {/if}
</section>

<style>
  section {
    display: grid;
    gap: 12px;
    padding-bottom: 80px;
    touch-action: manipulation;
  }
  header {
    display: flex;
    align-items: center;
    gap: 4px;
  }
  h2,
  p,
  ul {
    margin: 0;
    padding: 0;
  }
  .back {
    width: 44px;
    height: 44px;
    margin-left: -12px;
    border: 0;
    background: none;
    color: var(--accent);
    font-size: 2.2rem;
    line-height: 1;
  }
  .hint {
    color: var(--muted);
  }
  ul {
    display: grid;
    gap: 8px;
    list-style: none;
  }
  .card {
    display: grid;
    grid-template-columns: 1fr auto;
    align-items: center;
    column-gap: 12px;
    width: 100%;
    min-height: 60px;
    border: 0;
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .name {
    font-weight: 600;
  }
  .amount {
    font-size: 1.6rem;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }
  .add {
    color: var(--accent);
    font-weight: 600;
  }
  small {
    grid-column: 1 / -1;
    color: var(--muted);
  }
  small.unsaved {
    color: var(--accent);
  }
  .problem {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    color: var(--danger);
  }
  .toast {
    position: fixed;
    right: 16px;
    /* Above the tab bar. */
    bottom: calc(68px + env(safe-area-inset-bottom));
    left: 16px;
    z-index: 10;
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 52px;
    max-width: 480px;
    margin: 0 auto;
    padding: 0 8px 0 16px;
    border-radius: 14px;
    background: var(--text);
    color: var(--bg);
  }
  .toast button {
    min-width: 72px;
    min-height: 44px;
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    font-weight: 700;
    text-decoration: underline;
  }
</style>
