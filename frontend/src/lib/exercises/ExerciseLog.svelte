<script lang="ts">
  import { flushSync, onMount, untrack, type Snippet } from 'svelte'
  import { MediaQuery } from 'svelte/reactivity'
  import { api, ApiError, explain } from '../api'
  import Spark from '../charts/Spark.svelte'
  import type { ExerciseHistory } from '../progress'
  import ExerciseDialog from './ExerciseDialog.svelte'
  import ExerciseForm from './ExerciseForm.svelte'
  import { loadDraft, moveDraft, removeDraft, toLog, type Draft } from './draft'
  import { addDays, describe, formatDate, formatTotal, isEmpty, sameLog, sum, type Day, type DayExercise, type Log } from './log'

  let { personId, history = [], today, onsaved, onday, more }: {
    personId: number
    /** Earlier amounts by date, for the small bars. */
    history?: ExerciseHistory[]
    /** Today's date as the rest of the screen knows it. */
    today?: string
    onsaved?: () => void
    /** Tells which day is shown, and whether it can be changed right now. */
    onday?: (day: { date: string; today: string; busy: boolean }) => void
    /** List items after the exercises, for the shown date. */
    more?: Snippet<[date: string, today: string]>
  } = $props()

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
  let adding = $state(false)
  let section = $state<HTMLElement>()

  const exercise = $derived(day?.exercises.find((x) => x.slug === open))
  // On a PC the form opens beside the list instead of replacing it.
  const wide = new MediaQuery('min-width: 900px')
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
  /** Shows a date, or 'today'. */
  export async function show(date: string) {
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

  $effect(() => {
    if (day) onday?.({ date: day.date, today: day.today, busy: saving })
  })

  // A PC can stay on this screen past midnight.
  $effect(() => {
    if (!today || !day || today <= day.today || open || saving) return
    void show(untrack(() => day!.date === day!.today) ? 'today' : day.date)
  })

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
    if (!wide.current) window.scrollTo(0, 0)
  }

  /** Opens an exercise from outside this list. */
  export function edit(slug: string) {
    if (saving || loading || !day?.exercises.some((x) => x.slug === slug)) return
    openForm(slug)
    // On a PC the form opens beside the list, which can be further down.
    if (wide.current) section?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
  }

  const put = (date: string, slug: string, log: Log, expected: Log) =>
    api(`${dayPath(date)}/${slug}`, { method: 'PUT', body: { log, expected } })

  /** The seven days up to the shown one. The shown day comes from the list itself. */
  function week(x: DayExercise): number[] {
    const days = history.find((h) => h.slug === x.slug)?.days ?? {}
    return [...[-6, -5, -4, -3, -2, -1].map((n) => days[addDays(day!.date, n)] ?? 0), sum(x.log)]
  }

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
    onsaved?.()
    if (open === x.slug) open = null
    toast = {
      text: isEmpty(log) ? `${x.name} deleted` : `${x.name} saved: ${formatTotal(sum(log), x)}`,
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
      onsaved?.()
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

{#snippet form(day: Day, exercise: DayExercise)}
  {#key `${day.date} ${exercise.slug}`}
    <ExerciseForm
      {personId}
      date={day.date}
      {exercise}
      {note}
      busy={saving || loading}
      onsave={(log, base) => save(day.date, exercise, log, base)}
      onclose={() => (open = null)}
    />
  {/key}
{/snippet}

<section bind:this={section} data-part="exercises" aria-label="Exercises">
  {#if exercise && !wide.current}
    <header>
      <button type="button" class="back" aria-label="Back" onclick={() => (open = null)}>‹</button>
      <h2>{exercise.name}</h2>
    </header>
  {/if}

  {#if problem}
    <p class="problem" role="alert">
      {problem}
      <button type="button" class="btn" onclick={() => show(day?.date ?? 'today')}>Try again</button>
    </p>
  {/if}

  {#if day && exercise && !wide.current}
    {@render form(day, exercise)}
  {:else if day}
    {#if nothingLogged && !exercise}
      <p class="hint">Nothing logged on this day yet. Choose an exercise to add it.</p>
    {/if}
    <div class={['board', { split: exercise }]}>
      <ul>
        {#each day.exercises as x (x.slug)}
          {const last = $derived(week(x))}
          <li>
            <button
              type="button"
              class={['card', 'item', { selected: x.slug === open }]}
              onclick={() => openForm(x.slug)}
            >
              <span class="name">{x.name}</span>
              {#if isEmpty(x.log)}
                <span class="add">+ Add</span>
              {:else}
                <span class="amount">{formatTotal(sum(x.log), x)}</span>
              {/if}
              {#if drafts[x.slug]}
                <small class="unsaved">{drafts[x.slug]?.timer ? 'Timer running' : 'Not saved yet'}</small>
              {:else if x.log.sets.length > 1 || x.log.weights}
                <small>{describe(x.log, x.unit)}</small>
              {/if}
              {#if last.slice(0, 6).some(Boolean)}
                <span class="spark" aria-hidden="true"><Spark values={last} colour="var(--exercise)" label="" /></span>
              {/if}
            </button>
          </li>
        {/each}
        {@render more?.(day.date, day.today)}
        <li>
          <button type="button" class="own" onclick={() => (adding = true)}>+ Your own exercise</button>
        </li>
      </ul>
      {#if exercise}
        <div class="card panel">
          <header>
            <h2>{exercise.name}</h2>
            <button type="button" class="btn" onclick={() => (open = null)}>Close</button>
          </header>
          {@render form(day, exercise)}
        </div>
      {/if}
    </div>
  {:else if !problem}
    <p class="hint">Loading…</p>
  {/if}

  {#if adding}
    <ExerciseDialog
      {personId}
      onsaved={() => {
        adding = false
        void show(day!.date)
        onsaved?.()
      }}
      onclose={() => (adding = false)}
    />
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
    grid-template-columns: minmax(0, 1fr);
    gap: 12px;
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
    font: 2.2rem/1 system-ui, sans-serif;
  }
  .hint {
    color: var(--muted);
  }
  ul {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    align-content: start;
    gap: 10px;
    list-style: none;
  }
  li {
    display: grid;
  }
  .spark {
    grid-column: 1 / -1;
    align-self: end;
    height: 26px;
    margin-top: 8px;
  }
  .selected {
    outline: 2px solid var(--exercise);
  }
  .panel {
    display: grid;
    align-content: start;
    gap: 1rem;
  }
  .panel header {
    justify-content: space-between;
  }
  @media (min-width: 560px) {
    ul {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }
  @media (min-width: 900px) {
    .split {
      display: grid;
      grid-template-columns: minmax(0, 1fr) minmax(360px, 1.15fr);
      align-items: start;
      gap: 1rem;
    }
    .split ul {
      grid-template-columns: minmax(0, 1fr);
    }
    .split .spark {
      display: none;
    }
    .item {
      min-height: 72px;
    }
  }
  .item {
    display: grid;
    grid-template-columns: minmax(0, 1fr) fit-content(65%);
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
  .own {
    min-height: 60px;
    border: 2px dashed var(--line);
    border-radius: 20px;
    background: none;
    color: var(--muted);
    font: inherit;
    font-weight: 600;
  }
  .own:hover {
    color: var(--text);
  }
  .name {
    overflow-wrap: anywhere;
    font-weight: 600;
  }
  .amount {
    overflow-wrap: anywhere;
    text-align: right;
    font-size: 1.6rem;
    font-weight: 700;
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
    /* Above the tab bar, which is at the top on a wide screen. */
    bottom: calc(72px + env(safe-area-inset-bottom));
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
  @media (min-width: 720px) {
    .toast {
      bottom: 24px;
    }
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
