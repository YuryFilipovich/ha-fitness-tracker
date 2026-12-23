<script lang="ts">
  import { tick, untrack } from 'svelte'
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import { addDays } from '../exercises/log'
  import { newKey } from '../key'
  import { visible, type Person } from '../people'
  import { plural, shortDate } from '../progress'
  import { distance } from '../units.svelte'
  import { duration, type Journey, type Journeys, type Route } from './journey'
  import RouteForm from './RouteForm.svelte'
  import Shape from './Shape.svelte'

  let { person, data, routes, can, onsaved, onchange, onclose }: {
    person: Person
    data: Journeys
    routes: Route[]
    /** The kinds of which there is no unfinished journey. */
    can: Journey['kind'][]
    onsaved: (d: Journeys) => void
    /** The routes changed, and the form stays open. */
    onchange: (d: Journeys) => void
    onclose: () => void
  } = $props()

  const key = newKey()
  const others = untrack(() => data.members.filter((m) => m.id !== person.id))
  const kinds = {
    solo: { name: 'Alone', about: 'Your own distance counts' },
    household: { name: 'Together', about: 'Everyone’s distance is added up' },
    race: { name: 'Race', about: 'Each walks the whole way. Who arrives first?' },
  }
  let kind = $state<Journey['kind']>(untrack(() => can[0]))
  let route = $state('')
  let from = $state(untrack(() => data.today))
  let invited = $state(others.map((m) => m.id))
  let busy = $state(false)
  let problem = $state('')
  /** Making a new route, or changing one. */
  let making = $state<{ route: Route | null } | null>(null)
  const chosen = $derived(routes.find((r) => r.id === route))

  const ownRoute = (r: Route) =>
    `${r.mine ? 'Your own route' : 'Made at home'}${r.stops.length > 2 ? `, ${plural(r.stops.length - 2, 'milestone')}` : ''}${r.mine && !r.used ? '. Only you see it until you invite someone to it' : ''}.`

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (busy) return
    problem = !route ? 'Choose a route.' : kind !== 'solo' && !invited.length ? 'Choose at least one other person.' : ''
    if (problem) return
    busy = true
    try {
      onsaved(
        await api<Journeys>(`api/people/${person.id}/journeys`, {
          method: 'POST',
          body: { key, route, kind, from, people: kind !== 'solo' ? $state.snapshot(invited) : [] },
        }),
      )
    } catch (err) {
      problem = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={making ? (making.route ? 'Change the route' : 'Your own route') : 'New journey'} {onclose}>
  {#if making}
    <RouteForm
      {person}
      {data}
      route={making.route}
      {onchange}
      onclose={(r) => {
        if (r) route = r.id
        making = null
        void tick().then(() => document.querySelector('.route:has(:checked)')?.scrollIntoView({ block: 'center' }))
      }}
    />
  {/if}
  <form onsubmit={save} hidden={!!making}>
    {#if can.length > 1}
      <div class="two" role="group" aria-label="Who walks">
        {#each can as k (k)}
          <button
            type="button"
            class="btn choice"
            aria-pressed={kind === k}
            onclick={() => {
              kind = k
              if (k !== 'solo' && from < data.today) from = data.today
            }}
          >
            <strong>{kinds[k].name}</strong><small class="muted">{kinds[k].about}</small>
          </button>
        {/each}
      </div>
    {:else}
      <p class="muted"><strong>{kinds[kind].name}:</strong> {kinds[kind].about}</p>
    {/if}

    <fieldset class="routes">
      <legend>Route</legend>
      <button type="button" class="btn" onclick={() => (making = { route: null })}>Make your own route</button>
      {#each routes.toSorted((a, b) => Number(!!b.own) - Number(!!a.own)) as r (r.id)}
        <div class="route">
          <label>
            <input type="radio" name="route" value={r.id} bind:group={route} />
            <Shape shape={r.shape} />
            <span>
              <strong>{r.name}</strong>
              <small>
                {distance(r.length, 0)}{#if kind !== 'household' && data.usual >= 100}, about {duration(Math.ceil(r.length / data.usual))} at your usual pace{/if}
              </small>
              <small class="muted">{r.own ? ownRoute(r) : r.about}</small>
            </span>
          </label>
          {#if r.mine}
            <button type="button" class="btn" onclick={() => (making = { route: r })} aria-label="Change {r.name}">Change</button>
          {/if}
        </div>
      {/each}
    </fieldset>

    {#if kind !== 'solo'}
      <fieldset>
        <legend>Invite</legend>
        {#each others as m (m.id)}
          <label class="person">
            <input type="checkbox" value={m.id} bind:group={invited} />
            <i style:background={visible(m.colour)}></i>{m.name}
          </label>
        {/each}
        <small class="muted">They choose for themselves. {kind === 'race'
            ? 'Everyone’s distance counts from the same first day, even if they answer later.'
            : 'Their distance counts from the day they join.'}</small>
      </fieldset>
    {/if}

    <label class="day">
      First day
      <input type="date" required min={kind !== 'solo' ? data.today : '2000-01-01'} max={addDays(data.today, 366)} bind:value={from} />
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
  form[hidden] {
    display: none;
  }
  .two {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 150px), 1fr));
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
  .route {
    display: flex;
    align-items: stretch;
    gap: 0.5rem;
  }
  .routes label {
    position: relative;
    flex: 1;
    min-width: 0;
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
    overflow-wrap: anywhere;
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
