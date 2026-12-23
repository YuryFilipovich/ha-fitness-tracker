<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import { addDays } from '../exercises/log'
  import { newKey } from '../key'
  import { visible, type Person } from '../people'
  import { shortDate } from '../progress'
  import { distance } from '../units.svelte'
  import { duration, type Journeys, type Route } from './journey'
  import Shape from './Shape.svelte'

  let { person, data, routes, canSolo, canShare, onsaved, onclose }: {
    person: Person
    data: Journeys
    routes: Route[]
    /** False while there is an unfinished journey of that kind. */
    canSolo: boolean
    canShare: boolean
    onsaved: (d: Journeys) => void
    onclose: () => void
  } = $props()

  const key = newKey()
  const others = untrack(() => data.members.filter((m) => m.id !== person.id))
  let kind = $state<'solo' | 'household'>(untrack(() => (canSolo ? 'solo' : 'household')))
  let route = $state('')
  let from = $state(untrack(() => data.today))
  let invited = $state(others.map((m) => m.id))
  let busy = $state(false)
  let problem = $state('')
  const chosen = $derived(routes.find((r) => r.id === route))

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (busy) return
    problem = !route ? 'Choose a route.' : kind === 'household' && !invited.length ? 'Choose at least one other person.' : ''
    if (problem) return
    busy = true
    try {
      onsaved(
        await api<Journeys>(`api/people/${person.id}/journeys`, {
          method: 'POST',
          body: { key, route, kind, from, people: kind === 'household' ? $state.snapshot(invited) : [] },
        }),
      )
    } catch (err) {
      problem = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }
</script>

<Dialog title="New journey" {onclose}>
  <form onsubmit={save}>
    {#if canSolo && canShare}
      <div class="two" role="group" aria-label="Who walks">
        <button type="button" class="btn choice" aria-pressed={kind === 'solo'} onclick={() => (kind = 'solo')}>
          <strong>Alone</strong><small class="muted">Your own distance counts</small>
        </button>
        <button
          type="button"
          class="btn choice"
          aria-pressed={kind === 'household'}
          onclick={() => {
            kind = 'household'
            if (from < data.today) from = data.today
          }}
        >
          <strong>Together</strong><small class="muted">Everyone’s distance is added up</small>
        </button>
      </div>
    {:else}
      <p class="muted">
        {kind === 'solo' ? 'You walk this one alone.' : 'You walk this one together: everyone’s distance is added up.'}
      </p>
    {/if}

    <fieldset class="routes">
      <legend>Route</legend>
      {#each routes as r (r.id)}
        <label>
          <input type="radio" name="route" value={r.id} bind:group={route} />
          <Shape shape={r.shape} />
          <span>
            <strong>{r.name}</strong>
            <small>
              {distance(r.length, 0)}{#if kind === 'solo' && data.usual >= 100}, about {duration(Math.ceil(r.length / data.usual))} at your usual pace{/if}
            </small>
            <small class="muted">{r.about}</small>
          </span>
        </label>
      {/each}
    </fieldset>

    {#if kind === 'household'}
      <fieldset>
        <legend>Invite</legend>
        {#each others as m (m.id)}
          <label class="person">
            <input type="checkbox" value={m.id} bind:group={invited} />
            <i style:background={visible(m.colour)}></i>{m.name}
          </label>
        {/each}
        <small class="muted">They choose for themselves. Their distance counts from the day they join.</small>
      </fieldset>
    {/if}

    <label class="day">
      First day
      <input type="date" required min={kind === 'household' ? data.today : '2000-01-01'} max={addDays(data.today, 366)} bind:value={from} />
      {#if kind === 'solo'}<small class="muted">An earlier day counts what you have already walked since then.</small>{/if}
    </label>

    {#if problem}<p class="error" role="alert">{problem}</p>{/if}
    <button class="btn primary" disabled={busy}>
      {busy ? 'Saving…' : `${from > data.today ? `Start on ${shortDate(from)}` : 'Start'}${chosen ? `: ${chosen.name}` : ''}`}
    </button>
  </form>
</Dialog>

<style>
  form {
    display: grid;
    gap: 1.25rem;
  }
  .two {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.5rem;
  }
  .choice {
    display: grid;
    align-content: center;
    border: 2px solid transparent;
  }
  .choice small {
    font-weight: 400;
  }
  .choice[aria-pressed='true'] {
    border-color: var(--accent);
  }
  fieldset {
    display: grid;
    gap: 0.5rem;
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend,
  .day {
    margin-bottom: 0.375rem;
    padding: 0;
    font-size: 0.9375rem;
    font-weight: 600;
  }
  .day {
    display: grid;
    gap: 0.375rem;
    margin: 0;
  }
  .day small {
    font-weight: 400;
  }
  .routes label {
    position: relative;
    display: flex;
    align-items: center;
    gap: 0.9rem;
    padding: 0.6rem 0.9rem;
    border: 2px solid transparent;
    border-radius: 14px;
    background: var(--surface-2);
    cursor: pointer;
  }
  .routes label:has(:checked) {
    border-color: var(--accent);
  }
  .routes label:has(:focus-visible) {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .routes input {
    position: absolute;
    opacity: 0;
  }
  .routes span {
    display: grid;
    min-width: 0;
  }
  .person {
    display: flex;
    align-items: center;
    gap: 0.6rem;
    min-height: 44px;
  }
  .person input {
    width: 22px;
    height: 22px;
    margin: 0;
    accent-color: var(--accent);
  }
  i {
    width: 12px;
    height: 12px;
    border-radius: 50%;
  }
</style>
