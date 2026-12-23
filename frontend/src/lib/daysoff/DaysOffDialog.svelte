<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import { firstDate, addDays } from '../exercises/log'
  import Icon from '../Icon.svelte'
  import type { Person } from '../people'
  import { longDate, plural, shortDate } from '../progress'
  import { datesBetween, mostDays, periods, reasons, type DaysOff, type Period, type Reason } from './daysoff'

  let { person, date, streak, onsaved, onclose }: {
    person: Person
    /** The day it opens on. */
    date: string
    /** The active streak, which follows what is marked here. */
    streak: number
    onsaved: () => void
    onclose: () => void
  } = $props()

  type Marks = Record<string, Reason | null>
  const FEW = 6

  const path = untrack(() => `api/people/${person.id}/days-off`)
  let marked = $state.raw<DaysOff | null>(null)
  let reason = $state<Reason>('rest')
  let from = $state(untrack(() => date))
  let to = $state(untrack(() => date))
  let busy = $state(false)
  let error = $state('')
  let done = $state<{ text: string; undo: Marks | null } | null>(null)
  let all = $state(false)
  const uid = $props.id()

  const list = $derived(marked ? periods(marked.days) : [])
  const latest = $derived(marked ? addDays(marked.today, mostDays) : undefined)
  const chosen = $derived(from && to ? datesBetween(from, to) : [])

  async function load() {
    error = ''
    try {
      marked = await api<DaysOff>(path)
    } catch (err) {
      error = explain(err)
    }
  }
  load()

  async function put(days: Marks, text: string, undoable: boolean) {
    if (!marked) return
    busy = true
    error = ''
    const before = new Map(marked.days.map((d) => [d.date, d.reason]))
    // A reason that this login may not know cannot be put back.
    const known = Object.keys(days).every((d) => before.get(d) !== null)
    try {
      marked = await api<DaysOff>(path, { method: 'PUT', body: { days } })
      done = {
        text,
        undo: undoable && known ? Object.fromEntries(Object.keys(days).map((d) => [d, before.get(d) ?? null])) : null,
      }
      onsaved()
    } catch (err) {
      done = null
      error = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }

  function mark(e: SubmitEvent) {
    e.preventDefault()
    if (busy) return
    done = null
    if (!from || !to) error = 'Choose the first and the last day.'
    else if (to < from) error = 'The last day is before the first one.'
    else if (chosen.length > mostDays) error = `Mark up to ${mostDays} days at once.`
    else void put(Object.fromEntries(chosen.map((d) => [d, reason])), `${plural(chosen.length, 'day')} marked`, true)
  }

  const remove = (p: Period) =>
    put(Object.fromEntries(datesBetween(p.from, p.to).map((d) => [d, null])), `${plural(p.days, 'day')} no longer marked`, true)

  /** Years are only shown where they are not this year's. */
  function name(p: Period): string {
    const thisYear = marked!.today.slice(0, 4)
    const day = p.from.startsWith(thisYear) && p.to.startsWith(thisYear) ? shortDate : longDate
    return p.from === p.to ? day(p.from) : `${day(p.from)} – ${day(p.to)}`
  }
  const about = (p: Period) => reasons.find((r) => r.id === p.reason) ?? { name: 'Day off', icon: 'pause' as const }
</script>

<Dialog title="Rest, sick and holiday days" {onclose}>
  <div class="body">
    <p>
      A marked day pauses {marked?.may_change === false ? 'the' : 'your'} streaks instead of ending them. If the day turns out active, it still counts.
    </p>
    {#if marked?.may_change}
      <form onsubmit={mark}>
        <fieldset disabled={busy}>
          <legend>Reason</legend>
          {#each reasons as r (r.id)}
            <label class="reason">
              <input type="radio" name="{uid}-reason" value={r.id} bind:group={reason} />
              <Icon name={r.icon} />{r.name}
            </label>
          {/each}
        </fieldset>
        <div class="dates">
          <label>
            First day
            <input
              type="date"
              min={firstDate}
              max={latest}
              bind:value={from}
              onchange={() => from >= firstDate && to < from && (to = from)}
            />
          </label>
          <label>Last day <input type="date" min={firstDate} max={latest} bind:value={to} /></label>
        </div>
        <button class="btn primary" disabled={busy}>
          {chosen.length > 1 && chosen.length <= mostDays ? `Mark ${plural(chosen.length, 'day')}` : 'Mark this day'}
        </button>
      </form>
    {:else if marked}
      <p class="muted">Only {person.name} can mark days, with the Home Assistant login that belongs to this profile.</p>
    {/if}

    {#if error}
      <p class="error" role="alert">{error}</p>
      {#if !marked}<button type="button" class="btn" onclick={load}>Try again</button>{/if}
    {/if}
    {#if done}
      <div class="done" role="status">
        <span>{done.text}. Active streak: <strong>{plural(streak, 'day')}</strong></span>
        {#if done.undo}
          <button type="button" class="btn" disabled={busy} onclick={() => done?.undo && put(done.undo, 'Undone', false)}>Undo</button>
        {/if}
      </div>
    {/if}

    {#if list.length}
      <section aria-labelledby="{uid}-list">
        <h3 id="{uid}-list">Marked days</h3>
        <ul>
          {#each all ? list : list.slice(0, FEW) as p (p.from)}
            <li>
              <Icon name={about(p).icon} />
              <span class="when">
                <strong>{name(p)}</strong>
                <small class="muted">
                  {about(p).name}{p.days > 1 ? ` · ${plural(p.days, 'day')}` : ''}{p.from > marked!.today ? ' · planned' : ''}
                </small>
              </span>
              {#if marked!.may_change}
                <button type="button" class="btn" disabled={busy} aria-label="Remove {name(p)}" onclick={() => remove(p)}>Remove</button>
              {/if}
            </li>
          {/each}
        </ul>
        {#if !all && list.length > FEW}
          <button type="button" class="btn" onclick={() => (all = true)}>Show all {list.length}</button>
        {/if}
      </section>
    {/if}

    {#if marked?.may_change}
      <p class="muted small">
        {marked.private
          ? 'Others in the household can see that a day was off, but not why.'
          : 'This profile has no Home Assistant login of its own, so everyone who opens the app can see the reasons.'}
      </p>
    {/if}
  </div>
</Dialog>

<style>
  .body,
  form,
  section {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 1rem;
  }
  fieldset {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 0.5rem;
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend {
    margin-bottom: 0.375rem;
    padding: 0;
    font-size: 0.9375rem;
    font-weight: 600;
  }
  .reason {
    position: relative;
    display: grid;
    justify-items: center;
    gap: 0.25rem;
    padding: 0.75rem 0.25rem;
    border: 2px solid transparent;
    border-radius: 14px;
    background: var(--surface-2);
    font-weight: 600;
    cursor: pointer;
  }
  .reason:has(:checked) {
    border-color: var(--accent);
  }
  .reason:has(:focus-visible) {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .reason input {
    position: absolute;
    inset: 0;
    margin: 0;
    opacity: 0;
    cursor: pointer;
  }
  .dates {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.75rem;
  }
  .dates label {
    display: grid;
    gap: 0.375rem;
    min-width: 0;
    font-size: 0.9375rem;
    font-weight: 600;
  }
  .dates input {
    min-width: 0;
    font-weight: 400;
  }
  .done {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    min-height: 48px;
    padding-left: 0.9rem;
    border-radius: 14px;
    background: var(--surface-2);
  }
  h3 {
    font-size: 1rem;
  }
  section {
    gap: 0.5rem;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    min-height: 60px;
  }
  li + li {
    border-top: 1px solid var(--line);
  }
  li > :global(svg) {
    flex: none;
    color: var(--muted);
  }
  .when {
    display: grid;
    flex: 1;
    min-width: 0;
  }
  .small {
    font-size: 0.875rem;
  }
</style>
