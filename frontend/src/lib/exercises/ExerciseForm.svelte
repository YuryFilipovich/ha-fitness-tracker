<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import AmountInput from './AmountInput.svelte'
  import {
    addSet,
    changeMode,
    currentAmount,
    draftFrom,
    isDirty,
    loadDraft,
    removeDraft,
    removeSelectedSet,
    saveDraft,
    setCurrentAmount,
    startTimer,
    stopTimer,
    timerAmount,
    toLog,
  } from './draft'
  import { describe, emptyLog, formatAmount, formatDate, isEmpty, sameLog, sum, type DayExercise, type Log } from './log'

  type SaveResult = { ok: true } | { ok: false; message: string } | { ok: false; changedTo: Log }

  let { personId, date, exercise, note, busy, onsave, onclose }: {
    personId: number
    date: string
    exercise: DayExercise
    note: string
    busy: boolean
    onsave: (log: Log, base: Log) => Promise<SaveResult>
    onclose: () => void
  } = $props()

  // The form is mounted afresh for each exercise and day, so the first values are enough.
  const { slug, unit } = untrack(() => exercise)
  const where = untrack(() => [personId, date, slug] as const)
  const kept = loadDraft(...where)

  const draft = $state(kept ?? draftFrom(untrack(() => exercise.log)))
  let restored = $state(kept !== null)
  let problem = $state('')
  let changedTo = $state<Log | null>(null)
  let now = $state(Date.now())
  let field = $state<AmountInput>()

  const timed = unit === 'seconds'
  const steps = timed ? [-5, 5, 15] : [-1, 1, 5]
  const log = $derived(toLog(draft))
  const amount = $derived(currentAmount(draft))
  const running = $derived(draft.timer !== null)
  const shown = $derived(draft.timer ? timerAmount(draft.timer, now) : amount)
  const saveTotal = $derived(sum(log) + (draft.timer ? (shown ?? 0) - (amount ?? 0) : 0))
  const fieldName = $derived(draft.mode === 'total' ? 'Total' : `Set ${draft.selected + 1}`)

  $effect(() => saveDraft(...where, $state.snapshot(draft)))

  onMount(() => {
    if (!timed) field?.focus()
  })

  $effect(() => {
    if (!running) return
    now = Date.now()
    const tick = setInterval(() => (now = Date.now()), 200)
    // Keeps the screen on where the browser allows it. The time is right either way.
    let lock: WakeLockSentinel | undefined
    let ended = false
    navigator.wakeLock?.request('screen').then(
      (l) => (ended ? void l.release() : (lock = l)),
      () => {},
    )
    return () => {
      ended = true
      clearInterval(tick)
      void lock?.release()
    }
  })

  /** Every action works on settled numbers, so a running timer is stopped first. */
  function settle() {
    stopTimer(draft, Date.now())
    restored = false
  }

  function step(by: number) {
    settle()
    setCurrentAmount(draft, Math.max(0, (currentAmount(draft) ?? 0) + by))
  }

  function newSet() {
    settle()
    addSet(draft, timed ? null : currentAmount(draft))
    if (!timed) requestAnimationFrame(() => field?.focus())
  }

  function startNext() {
    settle()
    if (draft.mode === 'sets' && currentAmount(draft)) addSet(draft, null)
    startTimer(draft, Date.now())
  }

  function resume() {
    settle()
    startTimer(draft, Date.now())
  }

  function fill(from: Log) {
    settle()
    const filled = draftFrom(from, $state.snapshot(draft.base))
    Object.assign(draft, filled)
  }

  async function submit(next: Log) {
    problem = ''
    changedTo = null
    if (sameLog(next, draft.base)) {
      removeDraft(...where)
      onclose()
      return
    }
    const result = await onsave(next, $state.snapshot(draft.base))
    if (result.ok) return
    if ('changedTo' in result) changedTo = result.changedTo
    else problem = result.message
  }

  function save() {
    settle()
    void submit(toLog($state.snapshot(draft)))
  }

  function useTheirs() {
    const theirs = changedTo!
    changedTo = null
    Object.assign(draft, draftFrom(theirs))
  }

  function keepMine() {
    draft.base = changedTo!
    save()
  }

  function discard() {
    Object.assign(draft, draftFrom(exercise.log))
    restored = false
  }
</script>

<form
  onsubmit={(e) => {
    e.preventDefault()
    if (!busy && saveTotal > 0) save()
  }}
>
  {#if note}<p class="note" role="status">{note}</p>{/if}
  {#if restored && isDirty(draft) && !running}
    <p class="note" role="status">
      These numbers were typed earlier and not saved.
      <button type="button" class="link" onclick={discard}>Discard</button>
    </p>
  {/if}

  <div class="top">
    <div class="mode" role="group" aria-label="Enter as">
      {#each ['sets', 'total'] as const as mode}
        <button
          type="button"
          aria-pressed={draft.mode === mode}
          onclick={() => {
            settle()
            changeMode(draft, mode)
          }}>{mode === 'sets' ? 'Sets' : 'Total'}</button
        >
      {/each}
    </div>
    {#if exercise.hint}<p class="hint">{exercise.hint}</p>{/if}
  </div>

  {#if draft.mode === 'sets'}
    <div class="sets">
      {#each draft.sets as set, i}
        <button
          type="button"
          class="set"
          aria-pressed={i === draft.selected}
          onclick={() => {
            settle()
            draft.selected = i
          }}
        >
          <small>Set {i + 1}</small>
          <b>{running && i === draft.selected ? formatAmount(shown ?? 0, unit) : set ? formatAmount(set, unit) : '–'}</b>
        </button>
      {/each}
      <button type="button" class="set add" disabled={!amount && !running} onclick={newSet}>+ Set</button>
    </div>
  {/if}

  {#if running}
    <output class="clock" aria-label="Timer">{formatAmount(shown ?? 0, unit)}</output>
    <button type="button" class="btn primary wide" onclick={settle}>Stop</button>
  {:else}
    <AmountInput
      bind:this={field}
      {unit}
      {amount}
      label={fieldName}
      onchange={(n) => {
        restored = false
        setCurrentAmount(draft, n)
      }}
    />
    <div class="steps">
      {#each steps as by}
        <button type="button" class="btn" onclick={() => step(by)}>{by > 0 ? `+${by}` : `−${-by}`}</button>
      {/each}
    </div>
    {#if timed}
      <div class="timer">
        <button type="button" class="btn" onclick={startNext}>
          {amount && draft.mode === 'sets' ? 'Time next set' : amount ? 'Continue timer' : 'Start timer'}
        </button>
        {#if amount && draft.mode === 'sets'}
          <button type="button" class="btn" onclick={resume}>
            {slug === 'side-plank' ? 'Time other side' : `Continue set ${draft.selected + 1}`}
          </button>
        {/if}
      </div>
    {/if}
  {/if}

  {#if changedTo}
    <div class="problem" role="alert">
      <p>
        Not saved. This day was changed on another phone and now holds
        {isEmpty(changedTo) ? 'nothing' : describe(changedTo, unit)}.
      </p>
      <div class="timer">
        <button type="button" class="btn" onclick={useTheirs}>Show that</button>
        <button type="button" class="btn" onclick={keepMine}>Save mine</button>
      </div>
    </div>
  {:else if problem}
    <p class="problem" role="alert">{problem} Your numbers are still here.</p>
  {/if}

  {#if !changedTo}
    <button type="submit" class="btn primary wide" disabled={busy || saveTotal === 0}>
      {#if busy}
        Saving…
      {:else}
        {problem ? 'Try again: save' : 'Save'}
        {formatAmount(saveTotal, unit)}{unit === 'reps' ? ' reps' : ''}
      {/if}
    </button>
  {/if}

  {#if exercise.last}
    <button type="button" class="btn wide last" disabled={running} onclick={() => fill(exercise.last!.log)}>
      <span>Same as last time</span>
      <small>{describe(exercise.last.log, unit)} on {formatDate(exercise.last.date)}</small>
    </button>
  {/if}
  {#if !isEmpty(draft.base)}
    <button type="button" class="btn wide danger" disabled={busy} onclick={() => submit(emptyLog())}>Delete</button>
  {/if}
</form>

<style>
  form {
    display: grid;
    gap: 12px;
  }
  p {
    margin: 0;
  }
  .top {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .hint,
  .note {
    color: var(--muted);
    font-size: 0.9rem;
  }
  .mode {
    display: flex;
    padding: 4px;
    border-radius: 14px;
    background: var(--surface);
  }
  .mode button {
    min-width: 72px;
    min-height: 44px;
    border: 0;
    border-radius: 10px;
    background: none;
    color: var(--muted);
    font: inherit;
  }
  .mode button[aria-pressed='true'] {
    background: var(--surface-2);
    color: var(--text);
    font-weight: 600;
  }
  .sets {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .set {
    display: grid;
    place-items: center;
    min-width: 64px;
    min-height: 56px;
    padding: 4px 10px;
    border: 2px solid transparent;
    border-radius: 12px;
    background: var(--surface);
    color: var(--text);
    font: inherit;
    font-variant-numeric: tabular-nums;
  }
  .set small {
    color: var(--muted);
    font-size: 0.75rem;
  }
  .set b {
    font-size: 1.2rem;
  }
  .set[aria-pressed='true'] {
    border-color: var(--accent);
  }
  .set.add {
    color: var(--accent);
    font-weight: 600;
  }
  .set:disabled {
    opacity: 0.4;
  }
  .clock {
    display: grid;
    place-items: center;
    height: 88px;
    color: var(--accent);
    font-size: 4rem;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }
  .steps {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 8px;
  }
  .timer {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    gap: 8px;
  }
  .btn {
    min-height: 48px;
  }
  .last {
    flex-direction: column;
  }
  .btn small {
    color: var(--muted);
    font-weight: 400;
  }
  .btn:disabled {
    opacity: 0.45;
  }
  .wide {
    width: 100%;
  }
  .danger {
    color: var(--danger);
  }
  .problem {
    display: grid;
    gap: 8px;
    color: var(--danger);
  }
  .link {
    min-height: 44px;
    padding: 0 6px;
    border: 0;
    background: none;
    color: var(--accent);
    font: inherit;
    text-decoration: underline;
  }
</style>
