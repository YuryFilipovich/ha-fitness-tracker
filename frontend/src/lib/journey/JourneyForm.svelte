<script lang="ts">
  import { tick, untrack } from 'svelte'
  import { api, explain } from '../api'
  import Choice from '../Choice.svelte'
  import Dialog from '../Dialog.svelte'
  import { addDays } from '../exercises/log'
  import Icon from '../Icon.svelte'
  import { newKey } from '../key'
  import { visible, type Person } from '../people'
  import { plural, shortDate } from '../progress'
  import { distance } from '../units.svelte'
  import { duration, type Journey, type Journeys, type Route } from './journey'
  import Rides from './Rides.svelte'
  import RouteForm from './RouteForm.svelte'
  import Shape from './Shape.svelte'

  let { person, data, routes, can, onsaved, onchange, onclose }: {
    person: Person
    data: Journeys
    routes: Route[]
    /** The kinds of which there is no unfinished journey, on foot and by bike. */
    can: Pick<Journey, 'kind' | 'ride'>[]
    onsaved: (d: Journeys) => void
    /** The routes changed, and the form stays open. */
    onchange: (d: Journeys) => void
    onclose: () => void
  } = $props()

  const key = newKey()
  const others = untrack(() => data.members.filter((m) => m.id !== person.id))
  let ride = $state(untrack(() => can[0].ride))
  let kind = $state<Journey['kind']>(untrack(() => can[0].kind))
  const kinds = $derived({
    solo: { name: 'Alone', about: ride ? 'Your own rides count' : 'Your own distance counts' },
    household: { name: 'Together', about: ride ? 'Everyone’s rides are added up' : 'Everyone’s distance is added up' },
    race: { name: 'Race', about: `Each ${ride ? 'rides' : 'walks'} the whole way. Who arrives first?` },
  })
  /** The kinds that are free on foot, or by bike. */
  const free = $derived(can.filter((c) => c.ride === ride).map((c) => c.kind))
  const bothWays = $derived(can.some((c) => c.ride) && can.some((c) => !c.ride))
  const usual = $derived(ride ? data.usual_ride : data.usual)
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
          body: { key, route, kind, ride, from, people: kind !== 'solo' ? $state.snapshot(invited) : [] },
        }),
      )
    } catch (err) {
      problem = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={making ? (making.route ? 'Change the route' : 'Your own route') : 'New journey'} wide {onclose}>
  {#if making}
    <RouteForm
      {person}
      {data}
      {ride}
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
    <div class="who">
      {#if bothWays}
        <Choice
          label="On foot or by bike"
          options={[{ id: 'foot', name: 'Walking' }, { id: 'bike', name: 'Cycling' }]}
          chosen={ride ? 'bike' : 'foot'}
          onchoose={(by) => {
            ride = by === 'bike'
            if (!free.includes(kind)) kind = free[0]
            if (kind !== 'solo' && from < data.today) from = data.today
          }}
        />
      {:else}
        <p><strong>{ride ? 'Cycling' : 'Walking'}</strong></p>
      {/if}
      <p class="muted">
        {ride
          ? 'Only the rides you log count, indoors and outdoors. Your steps do not move it.'
          : 'Counts what you walk and run each day. Rides do not move it.'}
      </p>
      {#if ride}<Rides {person} {onchange} />{/if}
    </div>
    <div class="who">
      {#if free.length > 1}
        <Choice
          label={ride ? 'Who rides' : 'Who walks'}
          options={free.map((id) => ({ id, name: kinds[id].name }))}
          chosen={kind}
          onchoose={(k) => {
            kind = k
            if (k !== 'solo' && from < data.today) from = data.today
          }}
        />
      {/if}
      <p class="muted">{#if free.length === 1}<strong>{kinds[kind].name}:</strong>{/if} {kinds[kind].about}</p>
    </div>

    <fieldset class="routes">
      <legend>Route</legend>
      <div class="grid">
        <button type="button" class="new" onclick={() => (making = { route: null })}><Icon name="plus" />Make your own route</button>
        {#each routes.toSorted((a, b) => Number(!!b.own) - Number(!!a.own)) as r (r.id)}
          <div class="route">
            <label>
              <input type="radio" name="route" value={r.id} bind:group={route} />
              <Shape shape={r.shape} />
              <span>
                <strong>{r.name}</strong>
                <small class="muted">
                  {distance(r.length, 0)}{kind !== 'household' && usual >= 100 ? ` · about ${duration(Math.ceil(r.length / usual))}` : ''}
                </small>
              </span>
            </label>
            {#if r.mine}
              <button type="button" onclick={() => (making = { route: r })} aria-label="Change {r.name}">Change</button>
            {/if}
          </div>
        {/each}
      </div>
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
      <span>First day</span>
      <input type="date" required min={kind !== 'solo' ? data.today : '2000-01-01'} max={addDays(data.today, 366)} bind:value={from} />
      {#if kind === 'solo'}<small class="muted">An earlier day counts what you have already {ride ? 'cycled' : 'walked'} since then.</small>{/if}
    </label>

    <div class="foot">
      {#if problem}
        <p class="error" role="alert">{problem}</p>
      {:else}
        <p class="muted small">
          {chosen ? (chosen.own ? ownRoute(chosen) : chosen.about) : 'Choose a route.'}
          {#if chosen}
            {#if chosen.stops.length > 2}
              Your passport can get {chosen.stops.length} stamps and postcards on it.
            {:else}
              It has no milestones, so your passport gets only three stamps and postcards: start, halfway and finish.
              {#if chosen.mine}<button type="button" class="link" onclick={() => (making = { route: chosen })}>Add milestones</button>{/if}
            {/if}
          {/if}
        </p>
      {/if}
      <button class="btn primary" disabled={busy}>
        {busy ? 'Saving…' : `${from > data.today ? `Start on ${shortDate(from)}` : 'Start'}${chosen ? `: ${chosen.name}` : ''}`}
      </button>
    </div>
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
  .link {
    padding: 0;
    border: 0;
    background: none;
    color: var(--accent-text);
    font-weight: 600;
    text-decoration: underline;
  }
  .who,
  .grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 0.5rem;
  }
  .who p,
  .small {
    font-size: 0.875rem;
  }
  @media (min-width: 720px) {
    .grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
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
    grid-template-columns: 1fr minmax(0, 12rem);
    align-items: center;
    gap: 0.375rem 1rem;
    margin: 0;
  }
  .day small {
    grid-column: 1 / -1;
    font-weight: 400;
  }
  .route,
  .new {
    position: relative;
    display: flex;
    align-items: center;
    min-height: 60px;
    border: 2px solid transparent;
    border-radius: 14px;
    background: var(--surface-2);
  }
  .new {
    justify-content: center;
    gap: 0.5rem;
    border: 2px dashed var(--line);
    background: none;
    font-weight: 600;
  }
  .route:has(:checked) {
    border-color: var(--accent);
  }
  .route:has(input:focus-visible) {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .route label {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    align-self: stretch;
    gap: 0.75rem;
    padding: 0.375rem 0.75rem;
    cursor: pointer;
  }
  .route label :global(svg) {
    width: 48px;
    height: 48px;
  }
  .route input {
    position: absolute;
    opacity: 0;
  }
  .route span {
    display: grid;
    min-width: 0;
    overflow-wrap: anywhere;
    line-height: 1.3;
  }
  .route > button {
    align-self: stretch;
    padding: 0 0.875rem;
    border: 0;
    border-radius: 12px;
    background: none;
    font-size: 0.875rem;
    font-weight: 600;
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
