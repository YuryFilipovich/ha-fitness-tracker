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
    lacksWeight,
    saveDraft,
    setCurrentAmount,
    startTimer,
    stopTimer,
    timerAmount,
    toLog,
  } from './draft'
  import { toField, toSaved, units, type ShownUnit } from '../units.svelte'
  import { shownUnit, describe, emptyLog, formatAmount, formatTotal, formatDate, isEmpty, sameLog, sum, type DayExercise, type Log } from './log'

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
  const weighted = unit === 'weight'
  const found = loadDraft(...where)
  // The measure can have changed since, while nothing was saved yet.
  const kept = found && !!found.weights === weighted ? found : null

  const draft = $state(kept ?? draftFrom(untrack(() => exercise.log), undefined, weighted))
  let restored = $state(kept !== null)
  let problem = $state('')
  let changedTo = $state<Log | null>(null)
  let now = $state(Date.now())
  let field = $state<AmountInput>()

  const timed = unit === 'seconds'
  const steps = { reps: [-1, 1, 5], weight: [-1, 1, 5], seconds: [-5, 5, 15], metres: [-25, 25, 100], kilometres: [-0.5, 0.5, 1] }[unit]
  // Plates come in 2.5 kg and 5 lb.
  const weightSteps = $derived(units.weight === 'lb' ? [-5, 5, 10] : [-2.5, 2.5, 5])
  const log = $derived(toLog(draft))
  const amount = $derived(currentAmount(draft))
  const running = $derived(draft.timer !== null)
  const shown = $derived(draft.timer ? timerAmount(draft.timer, now) : amount)
  const saveTotal = $derived(sum(log) + (draft.timer ? (shown ?? 0) - (amount ?? 0) : 0))
  const fieldName = $derived(draft.mode === 'total' ? 'Total' : `Set ${draft.selected + 1}`)
  const missing = $derived(lacksWeight(draft))
  const saveText = $derived(
    weighted
      ? `${log.sets.length} ${log.sets.length === 1 ? 'set' : 'sets'}`
      : unit === 'reps' && !exercise.count_name
        ? `${formatAmount(saveTotal, unit)} reps`
        : formatTotal(saveTotal, exercise),
  )

  const signed = (by: number) => (by > 0 ? `+${by}` : `−${-by}`)
  /** Steps in what is shown, so that 45 lb and 5 lb are exactly 50 lb. */
  const stepped = (stored: number | null, by: number, shown: ShownUnit) =>
    toSaved(Math.max(0, Number(((stored === null ? 0 : Number(toField(stored, shown))) + by).toFixed(3))), shown)

  $effect(() => saveDraft(...where, $state.snapshot(draft)))

  onMount(() => {
    if (!timed) field?.focus()
  })

  $effect(() => {
    if (!running) return
    now = Date.now()
    const tick = setInterval(() => (now = Date.now()), 200)
    // Keeps the screen on where the browser allows it. The time is right either way.
    // The browser takes that back whenever the page is hidden, so it is asked for again.
    let lock: WakeLockSentinel | undefined
    let ended = false
    const stayOn = () => {
      if (document.visibilityState !== 'visible') return
      now = Date.now()
      navigator.wakeLock?.request('screen').then(
        (l) => (ended ? void l.release() : (lock = l)),
        () => {},
      )
    }
    stayOn()
    document.addEventListener('visibilitychange', stayOn)
    return () => {
      ended = true
      clearInterval(tick)
      document.removeEventListener('visibilitychange', stayOn)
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
    const shown = weighted ? null : shownUnit(unit)
    const now = currentAmount(draft)
    setCurrentAmount(draft, shown ? stepped(now, by, shown) : Math.max(0, (now ?? 0) + by))
  }

  function setWeight(grams: number | null) {
    restored = false
    draft.weights![draft.selected] = grams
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
    const filled = draftFrom(from, $state.snapshot(draft.base), weighted)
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
    Object.assign(draft, draftFrom(theirs, undefined, weighted))
  }

  function keepMine() {
    draft.base = changedTo!
    save()
  }

  function discard() {
    Object.assign(draft, draftFrom(exercise.log, undefined, weighted))
    restored = false
  }
</script>

<form
  onsubmit={(e) => {
    e.preventDefault()
    if (!busy && !missing && saveTotal > 0) save()
  }}
>
  {#if note}<p class="note" role="status">{note}</p>{/if}
  {#if restored && isDirty(draft) && !running}
    <p class="note" role="status">
      These numbers were typed earlier and not saved.
      <button type="button" class="link" onclick={discard}>Discard</button>
    </p>
  {/if}

  <div class={['top', { none: weighted && !exercise.hint }]}>
    {#if !weighted}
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
    {/if}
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
          {#if set && draft.weights?.[i]}
            <b>{set} × {toField(draft.weights[i], units.weight)}</b>
          {:else}
            <b>{running && i === draft.selected ? formatAmount(shown ?? 0, unit) : set ? formatAmount(set, weighted ? 'reps' : unit) : '–'}</b>
          {/if}
        </button>
      {/each}
      <button type="button" class="set add" disabled={!amount && !running} onclick={newSet}>+ Set</button>
    </div>
  {/if}

  {#if running}
    <output class="clock" aria-label="Timer">{formatAmount(shown ?? 0, unit)}</output>
    <button type="button" class="btn primary wide" onclick={settle}>Stop</button>
  {:else if weighted}
    <div class="pair">
      <div>
        <span class="caption" aria-hidden="true">Repetitions</span>
        <AmountInput
          bind:this={field}
          unit="reps"
          {amount}
          label="{fieldName}, repetitions"
          onchange={(n) => {
            restored = false
            setCurrentAmount(draft, n)
          }}
        />
        <div class="steps">
          {#each steps as by}<button type="button" class="btn" aria-label="{signed(by)} repetitions" onclick={() => step(by)}>{signed(by)}</button>{/each}
        </div>
      </div>
      <div>
        <span class="caption" aria-hidden="true">Weight</span>
        <AmountInput
          unit="weight"
          amount={draft.weights![draft.selected]}
          label="{fieldName}, weight in {units.weight}"
          onchange={(n) => setWeight(n || null)}
        />
        <div class="steps">
          {#each weightSteps as by}
            <button
              type="button"
              class="btn"
              aria-label="{signed(by)} {units.weight}"
              onclick={() => setWeight(stepped(draft.weights![draft.selected], by, units.weight) || null)}>{signed(by)}</button
            >
          {/each}
        </div>
      </div>
    </div>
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
        <button type="button" class="btn" onclick={() => step(by)}>{signed(by)}</button>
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

  {#if missing}<p class="note">Each set needs a weight. For exercises without one, choose Count as the measure.</p>{/if}
  {#if !changedTo}
    <button type="submit" class="btn primary wide" disabled={busy || missing || saveTotal === 0}>
      {#if busy}
        Saving…
      {:else}
        {problem ? 'Try again: save' : 'Save'}
        {saveText}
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
  .none {
    display: none;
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
    color: var(--accent-text);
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
  .pair {
    --side: 20px;
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }
  .pair > div {
    display: grid;
    gap: 8px;
    min-width: 0;
  }
  .pair :global(input) {
    font-size: clamp(1.6rem, 7vw, 2.25rem);
  }
  .pair .steps {
    gap: 4px;
  }
  .pair .btn {
    padding: 0;
  }
  .caption {
    color: var(--muted);
    font-size: 0.9rem;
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
    color: var(--accent-text);
    font: inherit;
    text-decoration: underline;
  }
</style>
