<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import { addDays } from '../exercises/log'
  import Dialog from '../Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { visible, type Person } from '../people'
  import { longDate, plural, shortDate } from '../progress'
  import { daysBetween } from '../running/running'
  import { distance } from '../units.svelte'
  import { between, byShip, duration, loadPiece, loadRoutes, loadWay, nearby, percent, pieceAt, place, ranking, seen, shares, wayPath, type Journey, type Journeys, type Route, type Way } from './journey'
  import Passport from '../passport/Passport.svelte'
  import { shown as pressed, stamps } from '../passport/passport'
  import Tabs from '../Tabs.svelte'
  import Finish from './Finish.svelte'
  import JourneyForm from './JourneyForm.svelte'
  import JourneyMap from './JourneyMap.svelte'
  import Rides from './Rides.svelte'
  import RouteForm from './RouteForm.svelte'
  import Shape from './Shape.svelte'

  let { person, data, onchange }: { person: Person; data: Journeys; onchange: (d: Journeys) => void } = $props()

  let prepared = $state.raw<Route[]>([])
  const routes = $derived(prepared.length ? [...prepared, ...data.routes] : [])
  let error = $state('')
  let busy = $state(false)
  let creating = $state(false)
  /** The route that is being changed. */
  let changing = $state.raw<Route | null>(null)
  let page = $state<'map' | 'passport'>('map')
  let sure = $state(false)
  let chosen = $state<number | null>(null)
  let picked = $state<number | null>(null)
  let map = $state<JourneyMap>()

  async function load() {
    error = ''
    try {
      prepared = await loadRoutes()
    } catch (err) {
      error = explain(err)
    }
  }
  void load()

  const invitations = $derived(data.journeys.filter((j) => j.status === 'invited' && j.state !== 'finished'))
  const mine = $derived(data.journeys.filter((j) => j.status !== 'invited'))
  const current = $derived(mine.filter((j) => j.status === 'walking' && j.state !== 'finished'))
  const past = $derived(mine.filter((j) => !current.includes(j)))
  /** Finished since this device last showed it. That is worth more than what is still going on. */
  const arrived = $derived(past.find((j) => j.status === 'walking' && (seen.get(j.id) ?? Infinity) < j.metres))
  /** The journey on the map: the chosen one, or the first that is still going on. */
  const shown = $derived(mine.find((j) => j.id === chosen) ?? arrived ?? current[0] ?? past[0])
  const route = $derived(routes.find((r) => r.id === shown?.route))
  const routeOf = (j: Journey) => routes.find((r) => r.id === j.route)
  /** One unfinished journey of each kind is possible on foot, and one by bike. */
  const can = $derived(
    [false, true].flatMap((ride) =>
      (['solo', 'household', 'race'] as const)
        .filter((k) => (k === 'solo' || data.members.length > 1) && !current.some((j) => j.kind === k && j.ride === ride))
        .map((kind) => ({ kind, ride })),
    ),
  )
  /** Stamps that this device has not shown yet. */
  const waitingStamps = $derived.by(() => {
    if (page === 'passport') return 0 // there they are being shown
    return mine.reduce((n, j) => {
      const r = routeOf(j)
      const known = pressed.get(j.id) ?? []
      return n + (r ? stamps(j, r).filter((s) => s.date && !known.includes(s.id)).length : 0)
    }, 0)
  })
  const pages = $derived([
    { id: 'map', name: 'Map' },
    { id: 'passport', name: waitingStamps ? `Passport (${waitingStamps} new)` : 'Passport' },
  ] as const)
  function turnTo(id: typeof page) {
    // The marker has walked on already, so it does not do that again when the map comes back.
    if (id === 'passport' && way) before = shown!.metres
    page = id
  }
  function openPassport() {
    turnTo('passport')
    window.scrollTo(0, 0)
  }
  const how = (j: Journey) => `${{ solo: 'alone', household: 'together', race: 'race' }[j.kind]}${j.ride ? ', by bike' : ''}`
  const memberOf = (id: number) => (id === person.id ? person : data.members.find((m) => m.id === id))
  const nameOf = (id: number | null) => (id === null ? undefined : memberOf(id))?.name ?? 'Someone'
  const colourOf = (id: number) => memberOf(id)?.colour ?? '#808080'

  const where = $derived(shown && route ? between(route.stops, shown.metres) : null)
  const starts = $derived(shown?.state === 'upcoming')
  const racers = $derived(shown?.kind === 'race' ? ranking(shown.people) : [])
  const rivals = $derived(
    racers
      .filter((p) => p.person_id !== person.id)
      .map((p) => ({ id: p.person_id, name: nameOf(p.person_id), colour: visible(memberOf(p.person_id)?.colour ?? '#808080'), metres: p.metres })),
  )
  const walkers = $derived(shown?.people.filter((p) => p.status !== 'invited').toSorted((a, b) => b.metres - a.metres) ?? [])
  const parts = $derived(shown ? shares([...walkers.map((p) => p.metres), shown.others]) : [])
  const waiting = $derived(shown?.people.filter((p) => p.status === 'invited').map((p) => nameOf(p.person_id)) ?? [])

  // The map and the news belong to one journey. Right after another one is chosen they are
  // still those of the last one, so each says whose it is.
  let loadedWay = $state.raw<{ key: string; way: Way } | null>(null)
  let wayError = $state('')
  /** How far this device saw the journey last time. The marker walks on from there. */
  let before = $state(0)
  let latest = $state.raw<{ key: string; stops: number[] }>({ key: '', stops: [] })
  const key = $derived(shown && route ? `${shown.id} ${route.id}` : '')
  const way = $derived(loadedWay?.key === key ? loadedWay.way : null)
  const news = $derived(latest.key === key ? latest.stops : [])
  $effect(() => {
    if (!key) return
    untrack(() => open())
  })
  async function open() {
    const [j, r, k] = [shown!, route!, key]
    wayError = ''
    picked = null
    sure = false
    if (j.finished) chosen = j.id // it stays, although it has been seen now
    const last = seen.get(j.id)
    // A correction can move the marker back. Then there is nothing to walk again.
    before = Math.min(last ?? 0, j.metres)
    let passed = r.stops.flatMap((s, i) => (i > 0 && s.at > before && s.at <= j.metres ? [i] : []))
    // Of a long way since the last visit, such as an earlier first day, only the end is news.
    if (last === null) passed = passed.slice(-1)
    latest = { key: k, stops: passed }
    try {
      const got = await loadWay(wayPath(r.id, person.id))
      if (key === k) loadedWay = { key: k, way: got }
    } catch (err) {
      if (key === k) wayError = explain(err)
    }
  }
  $effect(() => {
    if (shown && way) seen.set(shown.id, shown.metres)
  })

  /** The village around the marker, from the detailed map. */
  let near = $state('')
  $effect(() => {
    if (!shown || !route || !way || starts || shown.state === 'finished') {
      near = ''
      return
    }
    const at = place(way, shown.metres)
    const piece = pieceAt(way, at.x, at.y)
    let stale = false
    if (way.cells.includes(piece))
      loadPiece(`${route.id}/${piece}`).then(
        (p) => {
          if (!stale) near = nearby(p.places, at) ?? ''
        },
        () => {}, // extra, the numbers are there anyway
      )
    return () => (stale = true)
  })

  async function change(j: Journey, method: 'PUT' | 'DELETE', accept?: boolean) {
    busy = true
    error = ''
    try {
      onchange(
        await api<Journeys>(`api/people/${person.id}/journeys/${j.id}`, {
          method,
          body: accept === undefined ? undefined : { accept },
        }),
      )
      chosen = accept ? j.id : null
      sure = false
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }

  /** Opens the list of milestones at the last one reached. */
  function toPlace(list: HTMLElement) {
    if (!key) return
    const item = list.children[untrack(() => where?.index ?? 0)] as HTMLElement | undefined
    if (item) list.scrollTop = item.offsetTop - list.offsetTop
  }

  function look(index: number) {
    picked = index
    map?.showStop(index)
    // On a phone the map is above the list.
    document.querySelector("[data-part='journey-map']")?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
  }
</script>

<header class="page">
  <h1>Journey</h1>
  {#if data.on && data.may_change && routes.length && mine.length && can.length}
    <button type="button" class="btn primary" onclick={() => (creating = true)}>New journey</button>
  {/if}
</header>
{#if error}
  <p class="error" role="alert">
    {error} {#if !routes.length}<button type="button" class="btn" onclick={load}>Try again</button>{/if}
  </p>
{/if}

{#each invitations as j (j.id)}
  {const r = $derived(routeOf(j))}
  {#if r}
    <section class="card invitation" aria-label="Invitation: {r.name}">
      <Shape shape={r.shape} />
      <div>
        <h2>{nameOf(j.created_by)} invites you {j.kind === 'race' ? `to a race${j.ride ? ' by bike' : ''}: ${r.name}` : `to ${j.ride ? 'cycle' : 'walk'} ${r.name} together`}</h2>
        <p class="muted">
          {#if j.kind === 'race'}
            {distance(r.length, 0)}. Each {j.ride ? 'rides' : 'walks'} the whole way. The distance you {j.ride ? 'cycle' : 'walk'} each day counts from {shortDate(j.from)}, as for everyone, and the
            others see how far you are. You can leave at any time.
          {:else}
            {distance(r.length, 0)}. The distance you {j.ride ? 'cycle' : 'walk'} each day is added from {j.from > data.today ? shortDate(j.from) : 'today'}, and the
            others see how much it is. You can leave at any time.
          {/if}
        </p>
      </div>
      {#if data.may_change}
        <div class="buttons">
          <button type="button" class="btn primary" disabled={busy} onclick={() => change(j, 'PUT', true)}>Take part</button>
          <button type="button" class="btn" disabled={busy} onclick={() => change(j, 'PUT', false)}>Decline</button>
        </div>
      {:else}
        <p class="muted">This can only be answered from {person.name}’s own login.</p>
      {/if}
    </section>
  {/if}
{/each}

{#if !mine.length && routes.length && data.on}
  <section class="card start">
    <h2>Where do you want to go?</h2>
    <p class="muted">
      Choose a real route, on foot or by bike. What you walk or cycle each day moves you along it, on real roads and paths, past towns and sights.
    </p>
    <ul class="shapes" aria-hidden="true">
      {#each routes.filter((_, i) => i % 2 === 1) as r (r.id)}<li><Shape shape={r.shape} />{r.name}</li>{/each}
    </ul>
    {#if data.may_change}
      <button type="button" class="btn primary" onclick={() => (creating = true)}>Choose a route</button>
    {:else}
      <p class="muted">Only {person.name} can start one, from their own login.</p>
    {/if}
  </section>
{/if}

{#if mine.length && routes.length}
  <Tabs label="Pages of Journey" tabs={pages} open={page} onopen={turnTo} />
{/if}

{#if page === 'passport' && mine.length && routes.length}
  <Passport
    {person}
    journeys={mine}
    {routeOf}
    {nameOf}
    mayChange={data.may_change}
    start={shown?.id ?? null}
    onmilestones={(r) => (changing = r)}
  />
{:else}
{#if current.length > 1 || (shown && past.includes(shown) && current.length)}
  <div class="range" role="group" aria-label="Journey">
    {#each current as j (j.id)}
      <button type="button" aria-pressed={j.id === shown?.id} onclick={() => (chosen = j.id)}>
        {routeOf(j)?.name ?? ''}<small>{how(j)}</small>
      </button>
    {/each}
  </div>
{/if}

{#if shown && route && where}
  {const j = $derived(shown)}
  {const r = $derived(route)}
  {#if j.finished}<Finish {person} journey={j} route={r} {nameOf} {colourOf} />{/if}
  <div class="grid">
    <div class="mapside">
      {#if way}
        {#key key}
          <JourneyMap
            bind:this={map}
            bind:picked
            route={r}
            {way}
            metres={j.metres}
            today={j.today}
            from={before}
            colour={j.kind === 'household' ? 'var(--accent)' : visible(person.colour)}
            shared={j.kind === 'household'}
            ride={j.ride}
            {rivals}
          />
        {/key}
        <p class="legend muted">
          <span><i class="done"></i>{j.ride ? 'Cycled' : 'Walked'}</span> <span><i class="recent"></i>Today</span> <span><i></i>Ahead</span>
          {#if way.ships.length}<span><i class="ship"></i>{r.own ? 'By ferry, or a gap: no distance' : 'By ship: no distance'}</span>{/if}
        </p>
      {:else}
        <div class="card empty">
          {#if wayError}
            <p class="error" role="alert">{wayError}</p>
            <button type="button" class="btn" onclick={open}>Try again</button>
          {:else}
            <p class="muted">Loading the map…</p>
          {/if}
        </div>
      {/if}
    </div>

    <div class="side">
      {#if news.length && !j.finished}
        <section class="card news" aria-label="New">
          <Icon name="flag" size={28} />
          <div>
            <h2>
              {news.length === 1 || news.length > 3
                ? `You reached ${r.stops[news.at(-1)!].name}`
                : `You passed ${new Intl.ListFormat('en-GB').format(news.map((i) => r.stops[i].name))}`}
            </h2>
            <p>{r.stops[news.at(-1)!].about}</p>
            <button type="button" class="btn" onclick={openPassport}>See your new {news.length > 1 ? 'stamps' : 'stamp'}</button>
          </div>
        </section>
      {/if}

      {#if !j.finished}
      <section data-part="journey" class="card progress" aria-label={r.name}>
        <h2>{r.name}{#if j.ride}<small class="muted">By bike</small>{/if}</h2>
        {#if starts}
          <p class="figure">{distance(r.length, 0)}</p>
          <p class="muted">Starts {j.from === addDays(data.today, 1) ? 'tomorrow' : `on ${longDate(j.from)}`}</p>
        {:else}
          <p><span class="figure">{distance(j.metres)}</span> <span class="muted">of {distance(r.length, 0)}</span></p>
          <div class="bar" role="img" aria-label="{percent(j.metres, r.length)}% done">
            <span style:width="{(j.metres / r.length) * 100}%"></span>
          </div>
          {#if j.status === 'left'}
            <p class="muted">You left this journey. What you {j.ride ? 'cycled' : 'walked'} still counts for it.</p>
          {:else}
            <p class="muted">
              {percent(j.metres, r.length)}%{near ? ` · near ${near}` : ''}{j.today >= 50 ? ` · ${distance(j.today)} today` : ''}
            </p>
          {/if}
          {#if where.next}
            <p class="next">
              <Icon name="flag" />
              <span><strong>{where.next.name}</strong> in {distance(where.next.at - j.metres)}</span>
            </p>
          {/if}
        {/if}
        {#if j.arrival && j.status === 'walking'}
          <p class="muted">
            At {j.kind === 'household' ? 'the' : 'your'} usual pace of {distance(j.usual)} a day{j.kind === 'household' ? ' together' : ''},
            you arrive around <strong>{longDate(j.arrival)}</strong>{#if daysBetween(data.today, j.arrival) >= 14}, in about {duration(daysBetween(data.today, j.arrival))}{/if}.
          </p>
          {#if j.sooner && j.today >= j.usual}
            <p class="ahead">
              <Icon name="up" />
              <span>
                {#if j.today - j.usual >= 50}<strong>{distance(j.today - j.usual)} more than usual today.</strong>{:else}<strong>A usual day is done.</strong>{/if}
                Another {distance(j.sooner)} today brings the arrival a day closer.
              </span>
            </p>
          {:else if j.sooner && j.today >= 50}
            <p class="muted">The date already counts a usual day for today, and {distance(j.usual - j.today)} of it are still to go.</p>
          {/if}
        {/if}
        {#if j.ride && j.status === 'walking'}{#key person.id}<Rides {person} brief {onchange} />{/key}{/if}
      </section>
      {/if}

      {#if j.finished}
        <!-- Finish has the numbers of everyone. -->
      {:else if j.kind === 'race'}
        <section class="card people" aria-label="Race">
          <h2>Race</h2>
          <ol class="ranks">
            {#each racers as p (p.person_id)}
              <li>
                <b>{p.rank}</b>
                <i style:background={visible(memberOf(p.person_id)?.colour ?? '#808080')}></i>
                <span>
                  {memberOf(p.person_id)?.name}{p.status === 'left' ? ', left' : ''}
                  <small class="muted">
                    {#if p.finished}Arrived on {shortDate(p.finished)}{:else if p.today >= 50}{distance(p.today)} today{/if}
                  </small>
                </span>
                <strong>{distance(p.metres)}</strong>
              </li>
            {/each}
          </ol>
          {#if waiting.length}<p class="muted small">Waiting for an answer from {waiting.join(' and ')}.</p>{/if}
        </section>
      {:else if j.kind === 'household'}
        <section class="card people" aria-label={j.ride ? 'Who rides' : 'Who walks'}>
          <h2>{j.ride ? 'Who rides' : 'Who walks'}</h2>
          <ul>
            {#each walkers as p, i (p.person_id)}
              <li>
                <i style:background={visible(memberOf(p.person_id)?.colour ?? '#808080')}></i>
                <span>{memberOf(p.person_id)?.name}{p.status === 'left' ? ', left' : ''}</span>
                {#if j.metres}<small class="muted">{parts[i]}%</small>{/if}
                <strong>{distance(p.metres)}</strong>
              </li>
            {/each}
            {#if j.others}<li><i class="grey"></i><span class="muted">People who no longer take part</span><small class="muted">{parts.at(-1)}%</small><strong>{distance(j.others)}</strong></li>{/if}
          </ul>
          {#if waiting.length}<p class="muted small">Waiting for an answer from {waiting.join(' and ')}.</p>{/if}
        </section>
      {/if}

      <section data-part="journey-stops" class="card" aria-label="Milestones">
        <div class="head">
          <h2>Milestones</h2>
          {#if r.mine && data.may_change}<button type="button" class="btn" onclick={() => (changing = r)}>Change the route</button>{/if}
        </div>
        <ol {@attach toPlace}>
          {#each r.stops as s, i (i)}
            {const reached = $derived(i === 0 ? !starts : i <= j.reached.length)}
            <li>
              <button type="button" class={{ reached }} aria-pressed={picked === i} onclick={() => look(i)}>
                <i></i>
                <span>
                  <strong>{s.name}</strong>
                  {#if way && byShip(way, r.stops, i)}<small class="muted">By ship from {r.stops[i - 1].name}</small>{/if}
                  {#if reached}
                    <small class="muted">{i === 0 ? longDate(j.from) : `Reached on ${longDate(j.reached[i - 1])}`}</small>
                    <small>{s.about}</small>
                  {/if}
                </span>
                <small class="muted">{distance(s.at, 0)}</small>
              </button>
            </li>
          {/each}
        </ol>
      </section>

      {#if data.may_change && j.status !== 'left'}
        <div class="buttons end">
          {#if sure}
            <p class="muted small">{j.kind === 'solo' || j.created_by === person.id ? 'If you delete it, its stamps and postcards go too.' : 'You keep the stamps you have.'}</p>
            {#if j.created_by === person.id}
              <button type="button" class="btn danger" disabled={busy} onclick={() => change(j, 'DELETE')}>
                {j.kind === 'solo' ? 'Delete this journey' : 'Delete for everyone'}
              </button>
            {/if}
            {#if j.kind !== 'solo'}
              <button type="button" class="btn" disabled={busy} onclick={() => change(j, 'PUT', false)}>
                {j.finished ? 'Leave' : 'Leave, and stop counting'}
              </button>
            {/if}
            <button type="button" class="btn" onclick={() => (sure = false)}>Keep</button>
          {:else}
            <button type="button" class="btn" onclick={() => (sure = true)}>
              {j.kind === 'solo' || j.created_by === person.id ? 'Delete…' : 'Leave…'}
            </button>
          {/if}
        </div>
      {/if}
      {#if j.status === 'left' && !j.finished && can.some((c) => c.kind === j.kind && c.ride === j.ride) && data.may_change}
        <button type="button" class="btn" disabled={busy} onclick={() => change(j, 'PUT', true)}>Take part again</button>
      {/if}
    </div>
  </div>
{/if}

{#if past.length && routes.length && (past.length > 1 || past[0] !== shown)}
  <h2 class="title">Earlier journeys</h2>
  <div class="cards">
    {#each past.filter((j) => j !== shown) as j (j.id)}
      {const r = $derived(routeOf(j))}
      {#if r}
        <button
          type="button"
          class="card earlier"
          onclick={() => {
            chosen = j.id
            window.scrollTo(0, 0)
          }}
        >
          <Shape shape={r.shape} share={j.metres / r.length} />
          <span>
            <strong>{r.name}</strong>
            <small class="muted">
              {j.finished ? `Arrived on ${longDate(j.finished)}` : `Left after ${distance(j.metres)}`} · {how(j)}
            </small>
          </span>
        </button>
      {/if}
    {/each}
  </div>
{/if}

{/if}

{#if changing}
  <Dialog title="Change the route" onclose={() => (changing = null)}>
    <RouteForm {person} {data} ride={shown?.ride} route={changing} {onchange} onclose={() => (changing = null)} />
  </Dialog>
{/if}
{#if creating}
  <JourneyForm
    {person}
    {data}
    {routes}
    {can}
    {onchange}
    onsaved={(d) => {
      const old = new Set(data.journeys.map((j) => j.id))
      creating = false
      chosen = d.journeys.find((j) => !old.has(j.id))?.id ?? null
      onchange(d)
    }}
    onclose={() => (creating = false)}
  />
{/if}

<style>
  .page {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
  }
  .grid,
  .side {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    align-content: start;
    gap: 1rem;
  }
  .side section {
    display: grid;
    gap: 0.75rem;
    min-width: 0;
  }
  h2 small {
    margin-left: 0.5rem;
    font-size: 0.875rem;
    font-weight: 400;
  }
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: 0.25rem 1rem;
    padding: 0.5rem 0.25rem 0;
    font-size: 0.875rem;
  }
  .legend span {
    display: flex;
    align-items: center;
    gap: 0.4rem;
  }
  .legend i {
    width: 18px;
    height: 4px;
    border-radius: 2px;
    background: var(--muted);
  }
  .legend .ship {
    height: 0;
    border-top: 3px dotted var(--text);
    border-radius: 0;
    background: none;
  }
  .legend .done {
    background: var(--steps);
  }
  .legend .recent {
    background: var(--good);
  }
  .empty {
    display: grid;
    place-content: center;
    justify-items: center;
    gap: 1rem;
    height: clamp(340px, 62vh, 720px);
  }
  .side .news {
    grid-template-columns: auto 1fr;
    align-items: start;
    background: var(--accent);
    color: var(--on-accent);
  }
  .news div {
    display: grid;
    justify-items: start;
    gap: 0.25rem;
  }
  .news .btn {
    margin-top: 0.5rem;
    background: var(--on-accent);
    color: var(--accent);
  }
  .bar {
    height: 14px;
    overflow: hidden;
    border-radius: 7px;
    background: var(--surface-2);
  }
  .bar span {
    display: block;
    min-width: 4px;
    height: 100%;
    background: var(--steps);
    transition: width 0.6s ease-out;
  }
  .next {
    display: flex;
    align-items: center;
    gap: 0.6rem;
  }
  .ahead {
    display: flex;
    gap: 0.6rem;
  }
  .ahead :global(svg) {
    flex: none;
    color: var(--good);
  }
  .next :global(svg) {
    flex: none;
    color: var(--accent);
  }
  ul,
  ol {
    display: grid;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .people li {
    display: flex;
    align-items: center;
    gap: 0.6rem;
    min-height: 36px;
  }
  .people li span {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .people i {
    flex: none;
    width: 12px;
    height: 12px;
    border-radius: 50%;
  }
  .grey {
    background: var(--muted);
  }
  .small {
    font-size: 0.875rem;
  }
  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
  }
  .ranks {
    gap: 0.5rem;
  }
  .ranks b {
    min-width: 1.25rem;
    font-size: 1.125rem;
  }
  .ranks small {
    display: block;
  }
  ol:not(.ranks) {
    max-height: 26rem;
    margin: 0 -0.6rem;
    overflow-y: auto;
    scrollbar-width: thin;
    scrollbar-color: var(--line) transparent;
  }
  ol button {
    position: relative;
    display: flex;
    align-items: baseline;
    gap: 0.75rem;
    width: 100%;
    min-height: 44px;
    padding: 0.6rem;
    border: 0;
    border-radius: 12px;
    background: none;
    text-align: start;
  }
  ol button[aria-pressed='true'] {
    background: var(--surface-2);
  }
  @media (hover: hover) {
    ol button:hover {
      background: var(--surface-2);
    }
  }
  ol i {
    flex: none;
    width: 12px;
    height: 12px;
    border: 2px solid var(--muted);
    border-radius: 50%;
  }
  .reached i {
    border-color: var(--steps);
    background: var(--steps);
  }
  ol span {
    display: grid;
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  ol button:not(.reached) strong {
    font-weight: 400;
  }
  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  .end {
    justify-content: end;
  }
  .danger {
    color: var(--danger);
  }
  .invitation {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 1rem;
    border: 2px solid var(--accent);
  }
  .invitation > div:nth-of-type(1) {
    display: grid;
    flex: 1 1 260px;
    gap: 0.25rem;
  }
  .start {
    display: grid;
    justify-items: start;
    gap: 1rem;
    max-width: 720px;
  }
  .shapes {
    display: flex;
    flex-wrap: wrap;
    gap: 1rem 1.5rem;
  }
  .shapes li {
    display: grid;
    justify-items: center;
    gap: 0.25rem;
    font-size: 0.8125rem;
    color: var(--muted);
  }
  .range {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    justify-self: start;
    max-width: 100%;
    padding: 4px;
    border-radius: 16px;
    background: var(--surface);
  }
  .range button {
    display: grid;
    min-width: 0;
    max-width: 100%;
    overflow-wrap: anywhere;
    min-height: 48px;
    padding: 0.3rem 0.9rem;
    border: 0;
    border-radius: 12px;
    background: none;
    color: var(--muted);
    text-align: start;
  }
  .range button[aria-pressed='true'] {
    background: var(--surface-2);
    color: var(--text);
    font-weight: 600;
  }
  .range small {
    font-weight: 400;
  }
  .cards {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 320px), 1fr));
    gap: 1rem;
  }
  .earlier {
    display: flex;
    align-items: center;
    gap: 1rem;
    border: 0;
    text-align: start;
  }
  .earlier span {
    display: grid;
    min-width: 0;
  }
  @media (min-width: 900px) {
    .grid {
      grid-template-columns: minmax(0, 1fr) 380px;
      align-items: start;
    }
    .mapside {
      position: sticky;
      top: 80px;
    }
    /* The large map covers the menu and the list, which it cannot do from inside this column. */
    .mapside:has(:global(.map.large)) {
      z-index: 20;
    }
  }
</style>
