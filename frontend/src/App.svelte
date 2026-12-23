<script lang="ts">
  import { untrack } from 'svelte'
  import { api, apiIfChanged, explain } from './lib/api'
  import type { Household } from './lib/household/household'
  import type { Island as IslandData } from './lib/island/island'
  import type { Journeys } from './lib/journey/journey'
  import { ownCss } from './lib/customcss/own-css.svelte'
  import DaysOffDialog from './lib/daysoff/DaysOffDialog.svelte'
  import TrialBar from './lib/customcss/TrialBar.svelte'
  import { clock } from './lib/clock.svelte'
  import Icon from './lib/Icon.svelte'
  import { loadRest, missing, need, parts } from './lib/parts.svelte'
  import { phoneChoice, visible, type Me, type Person } from './lib/people'
  import PersonForm from './lib/PersonForm.svelte'
  import type { Section } from './lib/Settings.svelte'
  import Tabs from './lib/Tabs.svelte'
  import type { Progress as ProgressData } from './lib/progress'
  import WeekDialog from './lib/weekly/WeekDialog.svelte'
  import type { Weekly } from './lib/weekly/weekly'
  import { units } from './lib/units.svelte'
  import Today from './lib/Today.svelte'

  let people = $state<Person[]>([])
  let me = $state<Me>({ user: null, person_id: null, time_zone: '' })
  let personId = $state<number | null>(null)
  /** At most four, so that they stay easy to tell apart and to hit on a phone. */
  const tabs = [
    { id: 'today', name: 'Today' },
    { id: 'progress', name: 'Progress' },
    { id: 'together', name: 'Together' },
    { id: 'journey', name: 'Journey' },
  ] as const
  /** The pages of Progress. */
  const pages = [
    { id: 'progress', name: 'Overview' },
    { id: 'island', name: 'Island' },
    { id: 'running', name: 'Running' },
    { id: 'days', name: 'Days' },
    { id: 'wrapped', name: 'Wrapped' },
  ] as const
  let tab = $state<(typeof tabs)[number]['id'] | (typeof pages)[number]['id'] | 'settings'>('today')
  let section = $state<Section>('features')
  /** A past day chosen in the calendar, opened under Days. */
  let openDate = $state('')
  let ready = $state(false)
  let error = $state('')
  let adding = $state(false)

  const person = $derived(people.find((p) => p.id === personId))
  // Like own CSS, the units are those of whoever uses this login or phone.
  const user = $derived(people.find((p) => p.id === me.person_id))
  $effect.pre(() => {
    units.distance = user?.distance_unit ?? 'km'
    units.weight = user?.weight_unit ?? 'kg'
  })
  /** The tab that is shown. Someone without running or an island sees the overview instead. */
  const view = $derived((tab === 'running' && person && !person.running) || (tab === 'island' && person && !person.island) ? 'progress' : tab)
  async function load() {
    error = ''
    try {
      ;[people, me] = await Promise.all([api<Person[]>('api/people'), api<Me>('api/me')])
      clock.timeZone = me.time_zone
      if (!me.user) {
        const saved = phoneChoice.get()
        me.person_id = people.some((p) => p.id === saved) ? saved : null
      }
      personId = me.person_id // starts reading the records while own CSS is on its way
      await ownCss.load(me.person_id)
      ready = true
    } catch (err) {
      error = explain(err)
    }
  }
  load()

  /** Remembers which person this login, or this device, belongs to. */
  async function link(id: number) {
    error = ''
    try {
      if (me.user) me = await api<Me>('api/me', { method: 'PUT', body: { person_id: id } })
      else {
        phoneChoice.set(id)
        me.person_id = id
      }
      personId = id
      await ownCss.load(id)
    } catch (err) {
      error = explain(err)
      me = { ...me } // puts the select back to the saved person
    }
  }

  /** A setting of a person can change the goal, the tabs and the graphs. */
  function changedPerson(p: Person) {
    saved(p)
    refresh()
  }

  function saved(p: Person) {
    const i = people.findIndex((x) => x.id === p.id)
    if (i < 0) people.push(p)
    else people[i] = p
  }

  async function savedFirst(p: Person) {
    saved(p)
    adding = false
    await link(p.id)
  }

  let progress = $state.raw<ProgressData | null>(null)
  let progressError = $state('')
  /** The first Wrapped opens on 15 December 2027. After that there is always one to see. */
  let wrappedOpen = $state(false)
  /** Comparison and challenges. The tab appears once the person has joined. */
  let household = $state.raw<Household | null>(null)
  let weekly = $state.raw<Weekly | null>(null)
  let weekOpen = $state(false)
  /** Virtual journeys. The tab appears once they are turned on, or with an invitation. */
  let journeys = $state.raw<Journeys | null>(null)
  /** The island of the year, for someone who wants it. */
  let island = $state.raw<IslandData | null>(null)
  const journeyInvitations = $derived(journeys?.journeys.filter((j) => j.status === 'invited' && j.state !== 'finished').length ?? 0)
  /** The date that the days off were opened for, or "" while they are closed. */
  let offFor = $state('')
  const off = $derived(new Set(progress?.days.filter((d) => d.off).map((d) => d.date)))
  const invitations = $derived(
    household?.challenges.filter(
      (c) => c.state !== 'finished' && c.people.some((p) => p.person_id === personId && p.status === 'invited'),
    ).length ?? 0,
  )
  const shownTabs = $derived(
    tabs.filter((t) => (t.id !== 'together' || household?.joined) && (t.id !== 'journey' || journeys?.on || journeyInvitations)),
  )
  const shownPages = $derived(pages.filter((p) => (p.id !== 'wrapped' || wrappedOpen) && (p.id !== 'running' || person?.running) && (p.id !== 'island' || person?.island)))
  /** The page of Progress that is open, if any. */
  const page = $derived(pages.find((p) => p.id === view)?.id)
  let latest = 0
  /** Belong to `progress`, `household`, `weekly`, `journeys` and `island`, so that an unchanged answer is not sent and drawn again. */
  let tags = { progress: '', household: '', weekly: '', journeys: '', island: '' }
  /** Counts the successful refreshes, also those without a change. */
  let refreshes = $state(0)

  /** Streaks, records and graphs of the shown person. */
  async function refresh(id = personId) {
    if (!id) return
    const request = ++latest
    // One that fails does not keep the others from being shown.
    let failed: unknown
    const read = <T,>(name: keyof typeof tags) =>
      apiIfChanged<T>(`api/people/${id}/${name}`, tags[name]).catch((err) => void (failed ??= err))
    const [got, home, week, walks, land] = await Promise.all([
      read<ProgressData>('progress'),
      read<Household>('household'),
      read<Weekly>('weekly'),
      read<Journeys>('journeys'),
      people.find((p) => p.id === id)?.island ? read<IslandData>('island') : null,
    ])
    if (request !== latest) return
    if (home) {
      household = home.data
      tags.household = home.tag
    }
    if (week) {
      weekly = week.data
      tags.weekly = week.tag
    }
    if (walks) {
      journeys = walks.data
      tags.journeys = walks.tag
    }
    if (land) {
      island = land.data
      tags.island = land.tag
    }
    if (got) {
      progress = got.data
      tags.progress = got.tag
      wrappedOpen = got.data.today >= '2027-12-15'
    }
    progressError = failed ? explain(failed) : ''
    if (!failed) refreshes++
    loadRest()
  }

  // The page can stay open for days, on a PC as well as in the Home Assistant app.
  // While it is hidden it asks for nothing; it catches up when it is shown again.
  $effect(() => {
    const id = personId
    progress = null
    household = null
    weekly = null
    journeys = null
    island = null
    weekOpen = false
    offFor = ''
    tags = { progress: '', household: '', weekly: '', journeys: '', island: '' }
    if (!id) return
    // Follows only the choice of a person, not every change of the people.
    untrack(() => refresh(id))
    const timer = setInterval(() => document.visibilityState === 'visible' && refresh(id), 60_000)
    return () => clearInterval(timer)
  })

  /** Shows an answer at once, also if an older one is still on its way. */
  function changed(next: Household) {
    household = next
    tags.household = ''
    refresh()
  }

  function journeysChanged(next: Journeys) {
    journeys = next
    tags.journeys = ''
    refresh()
  }

  function islandChanged(next: IslandData) {
    island = next
    tags.island = ''
    refresh()
  }

  function weeklyChanged(next: Weekly) {
    weekly = next
    tags.weekly = ''
    refresh()
  }

  // Own CSS must never take away the way back to the setting that removes it.
  $effect(() => {
    if (ready && person && tab && section && ownCss.applied) return ownCss.watch()
  })

  $effect(() => {
    if (ready && person && view !== 'today') void need(view)
  })

  function go(to: typeof tab, date = '') {
    openDate = date
    tab = to
    window.scrollTo(0, 0)
    refresh()
  }
</script>

{#snippet waiting()}
  {#if !progressError && missing.part !== view}<p class="muted">Loading…</p>{/if}
{/snippet}

<svelte:document onvisibilitychange={() => document.visibilityState === 'visible' && refresh()} />

<div class="app" data-tab={ready && person ? view : undefined}>
  {#if ready && person}
    <header data-part="header">
      <div class="people" role="group" aria-label="Person">
        {#each people as p (p.id)}
          <button class="chip" aria-pressed={p.id === personId} onclick={() => (personId = p.id)}>
            <span class="dot" style:background={visible(p.colour)}></span>{p.name}
          </button>
        {/each}
      </div>
      <button class="gear" data-tab="settings" data-needed aria-label="Settings" title="Settings" aria-current={view === 'settings' ? 'page' : undefined} onclick={() => go('settings')}>
        <Icon name="settings" size={24} />
      </button>
    </header>
  {/if}

  <main data-part="main">
    {#if error}
      <div class="card notice" role="alert">
        <p class="error">{error}</p>
        {#if !ready}<button class="btn" onclick={load}>Try again</button>{/if}
      </div>
    {/if}

    {#if ownCss.hidden && ready && person}
      <div class="card notice" role="alert">
        <p>Your own CSS hides buttons that are needed to change it back, so the app shows its default look.</p>
        {#if view !== 'settings' || section !== 'app'}<button class="btn" onclick={() => { section = 'app'; go('settings') }}>Open Settings</button>{/if}
      </div>
    {/if}

    {#if !ready}
      {#if !error}<p class="muted">Loading…</p>{/if}
    {:else if !person}
      <div class="narrow first">
        <h1>Who is using this app?</h1>
        {#each people as p (p.id)}
          <button class="btn who" onclick={() => link(p.id)}>
            <span class="dot" style:background={visible(p.colour)}></span>{p.name}
          </button>
        {/each}
        {#if people.length === 0 || adding}
          <PersonForm
            suggestedName={me.user?.name}
            onsaved={savedFirst}
            oncancel={people.length ? () => (adding = false) : undefined}
          />
        {:else}
          <button class="btn" onclick={() => (adding = true)}>I am someone else</button>
        {/if}
      </div>
    {:else}
      {#if progressError && view !== 'settings'}<p class="error" role="alert">{progressError}</p>{/if}
      {#if page}<Tabs label="Pages of Progress" tabs={shownPages} open={page} onopen={(id) => go(id)} />{/if}
      {#if missing.part && missing.part === view}
        <div class="card notice" role="alert">
          <p class="error">This page could not be loaded. There is no connection, or the app was updated while this page was open.</p>
          <button class="btn" onclick={() => location.reload()}>Load the app again</button>
        </div>
      {/if}
      {#key person.id}
        {#if view === 'today'}
          <Today {person} {progress} {refreshes} {weekly} {journeys} island={person.island ? island : null} onjourney={() => go('journey')} onisland={() => go('island')} onwrapped={wrappedOpen ? () => go('wrapped') : undefined} onweek={() => (weekOpen = true)} onsaved={() => refresh()} onopen={(date) => go('days', date)} onoff={(date) => (offFor = date)} />
        {:else if view === 'progress'}
          {#if progress && parts.progress}
            <parts.progress personId={person.id} own={me.user !== null && me.person_id === person.id} {progress} onweek={weekly?.ready ? () => (weekOpen = true) : undefined} sleep={person.sleep_sensor !== ''} onopen={(date) => (date === progress!.today ? go('today') : go('days', date))} onoff={person.days_off ? () => (offFor = progress!.today) : undefined} />
          {:else}
            {@render waiting()}
          {/if}
        {:else if view === 'running'}
          {#if parts.running}
            <parts.running personId={person.id} today={progress?.today} onsaved={() => refresh()} />
          {:else}
            {@render waiting()}
          {/if}
        {:else if view === 'island'}
          {#if island && parts.island}
            <parts.island {person} {island} {household} onchange={islandChanged} onopen={(date) => (date === progress?.today ? go('today') : go('days', date))} onperson={(id) => (personId = id)} />
          {:else}
            {@render waiting()}
          {/if}
        {:else if view === 'together'}
          {#if household && parts.together}
            <parts.together {person} {household} onchange={changed} />
          {:else}
            {@render waiting()}
          {/if}
        {:else if view === 'journey'}
          {#if journeys && parts.journey}
            <parts.journey {person} data={journeys} onchange={journeysChanged} />
          {:else}
            {@render waiting()}
          {/if}
        {:else if view === 'wrapped'}
          {#if parts.wrapped}
            <parts.wrapped {person} />
          {:else}
            {@render waiting()}
          {/if}
        {:else if view === 'days'}
          {#if parts.days}
            <div class="narrow"><parts.days personId={person.id} {openDate} now={progress?.today} sleep={person.sleep_sensor !== ''} {off} onoff={person.days_off ? (date) => (offFor = date) : undefined} /></div>
          {:else}
            {@render waiting()}
          {/if}
        {:else if parts.settings}
          <div class="narrow"><parts.settings bind:section {people} {me} {person} {household} {weekly} {journeys} onjourneys={journeysChanged} onhousehold={changed} onweekly={weeklyChanged} onexercises={() => refresh()} onsaved={changedPerson} onlink={link} /></div>
        {:else}
          {@render waiting()}
        {/if}
      {/key}
    {/if}
  </main>

  {#if ready && person}
    <nav data-part="nav" aria-label="Main">
      {#each shownTabs as t (t.id)}
        <button
          data-tab={t.id}
          data-needed={t.id === 'today' ? '' : undefined}
          aria-current={view === t.id || (t.id === 'progress' && page) ? 'page' : undefined}
          onclick={() => go(t.id)}
        >
          <Icon name={t.id} />{t.name}
          {#if t.id === 'together' && invitations}<span class="count" aria-label="{invitations} new">{invitations}</span>{/if}
          {#if t.id === 'journey' && journeyInvitations}<span class="count" aria-label="{journeyInvitations} new">{journeyInvitations}</span>{/if}
        </button>
      {/each}
    </nav>
  {/if}
  {#if weekOpen && person && weekly?.ready}
    <WeekDialog {person} {weekly} onseen={() => refresh()} onclose={() => (weekOpen = false)} />
  {/if}
  {#if offFor && person}
    <DaysOffDialog {person} date={offFor} streak={progress?.streaks.active.current ?? 0} onsaved={() => refresh()} onclose={() => (offFor = '')} />
  {/if}
  <TrialBar />
</div>

<style>
  .app {
    min-height: 100dvh;
    display: flex;
    flex-direction: column;
    /* The page only moves up and down. What is wider scrolls inside its own card. */
    overflow-x: clip;
  }
  header {
    display: flex;
    align-items: start;
    gap: 0.5rem;
    padding: 0.75rem 1rem 0;
  }
  .gear {
    flex: none;
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: none;
    color: var(--muted);
  }
  .gear[aria-current] {
    background: var(--surface-2);
    color: var(--accent);
  }
  .people {
    flex: 1;
    display: flex;
    flex-wrap: wrap;
    gap: 0.25rem;
  }
  .chip {
    overflow-wrap: anywhere;
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    min-height: 44px;
    padding: 0 0.9rem 0 0.5rem;
    border: 0;
    border-radius: 22px;
    background: none;
    color: var(--muted);
    text-align: start;
  }
  .chip[aria-pressed='true'] {
    background: var(--surface-2);
    color: var(--text);
    font-weight: 600;
  }
  .chip:not([aria-pressed='true']) .dot {
    opacity: 0.6;
  }
  .dot {
    flex: none;
    width: 28px;
    height: 28px;
    border: 7px solid var(--surface-2);
    border-radius: 50%;
  }
  .chip[aria-pressed='true'] .dot {
    border-color: var(--bg);
  }
  main {
    flex: 1;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    align-content: start;
    gap: 1rem;
    width: 100%;
    /* Room for the undo message below the last card. */
    padding: 1rem 1rem 80px;
  }
  .narrow {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 0.75rem;
    width: 100%;
    max-width: 760px;
    margin: 0 auto;
  }
  .narrow.first {
    max-width: 560px;
  }
  .notice {
    display: grid;
    gap: 0.75rem;
  }
  .who {
    justify-content: flex-start;
    gap: 0.75rem;
  }
  nav {
    position: sticky;
    bottom: 0;
    z-index: 8;
    display: flex;
    padding-bottom: env(safe-area-inset-bottom);
    background: var(--bg);
    border-top: 1px solid var(--line);
  }
  nav button {
    position: relative;
    flex: 1;
    min-width: 0;
    padding: 0;
    display: grid;
    justify-items: center;
    align-content: center;
    gap: 2px;
    min-height: 60px;
    border: 0;
    background: none;
    color: var(--muted);
    font-size: 0.75rem;
  }
  .count {
    position: absolute;
    top: 6px;
    left: calc(50% + 8px);
    min-width: 18px;
    border-radius: 9px;
    background: var(--accent);
    color: var(--on-accent);
    font-size: 0.75rem;
    font-weight: 700;
    line-height: 18px;
    text-align: center;
  }
  nav button[aria-current] {
    color: var(--text);
    font-weight: 700;
  }
  nav button[aria-current] :global(svg) {
    color: var(--accent);
  }

  /* On a PC the tabs and people share one bar at the top. */
  @media (min-width: 720px) {
    .app {
      display: grid;
      grid-template: 'nav people' auto 'main main' 1fr / auto minmax(0, 1fr);
      padding: 0 max(1.5rem, calc((100% - 1320px) / 2));
    }
    header,
    nav {
      position: sticky;
      top: 0;
      z-index: 8;
      display: flex;
      align-items: center;
      min-height: 68px;
      padding: 0;
      background: var(--bg);
      border: 0;
    }
    header {
      grid-area: people;
      justify-content: end;
    }
    .people {
      justify-content: end;
    }
    nav {
      grid-area: nav;
      gap: 0.25rem;
    }
    nav button {
      flex: none;
      grid-auto-flow: column;
      align-items: center;
      gap: 0.5rem;
      min-height: 44px;
      padding: 0 1rem;
      border-radius: 14px;
      font-size: 1rem;
    }
    .count {
      position: static;
    }
    nav button[aria-current] {
      background: var(--surface-2);
    }
    main {
      grid-area: main;
      padding: 0.75rem 0 3rem;
    }
  }
  /* Home Assistant's own menu takes part of a PC window. With four tabs and a few
     people one bar gets too narrow, so the people move above it. */
  @media (min-width: 720px) and (max-width: 1000px) {
    .app {
      grid-template: 'people' auto 'nav' auto 'main' 1fr / minmax(0, 1fr);
    }
    header {
      position: static;
      min-height: 0;
      padding-top: 0.75rem;
    }
    header,
    .people {
      justify-content: start;
    }
  }
</style>
