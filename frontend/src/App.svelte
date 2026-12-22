<script lang="ts">
  import { api, explain } from './lib/api'
  import ExerciseLog from './lib/exercises/ExerciseLog.svelte'
  import PastDays from './lib/metrics/PastDays.svelte'
  import { phoneChoice, type Me, type Person } from './lib/people'
  import PersonForm from './lib/PersonForm.svelte'
  import Settings from './lib/Settings.svelte'
  import StepsToday from './lib/StepsToday.svelte'

  let people = $state<Person[]>([])
  let me = $state<Me>({ user: null, person_id: null })
  let personId = $state<number | null>(null)
  let tab = $state<'today' | 'days' | 'settings'>('today')
  let ready = $state(false)
  let error = $state('')
  let adding = $state(false)

  const person = $derived(people.find((p) => p.id === personId))
  const dateText = () =>
    new Date().toLocaleDateString('en-GB', {
      timeZone: 'Europe/Warsaw',
      weekday: 'long',
      day: 'numeric',
      month: 'long',
    })
  let today = $state(dateText())

  async function load() {
    error = ''
    try {
      ;[people, me] = await Promise.all([api<Person[]>('api/people'), api<Me>('api/me')])
      if (!me.user) {
        const saved = phoneChoice.get()
        me.person_id = people.some((p) => p.id === saved) ? saved : null
      }
      personId = me.person_id
      ready = true
    } catch (err) {
      error = explain(err)
    }
  }
  load()

  /** Remembers which person this login, or this phone, belongs to. */
  async function link(id: number) {
    error = ''
    try {
      if (me.user) me = await api<Me>('api/me', { method: 'PUT', body: { person_id: id } })
      else {
        phoneChoice.set(id)
        me.person_id = id
      }
      personId = id
    } catch (err) {
      error = explain(err)
      me = { ...me } // puts the select back to the saved person
    }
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
</script>

<svelte:document onvisibilitychange={() => (today = dateText())} />

<div class="app">
  {#if ready && person}
    <header>
      <div class="people" role="group" aria-label="Person">
        {#each people as p (p.id)}
          <button class="chip" aria-pressed={p.id === personId} onclick={() => (personId = p.id)}>
            <span class="dot" style:background={p.colour}></span>{p.name}
          </button>
        {/each}
      </div>
    </header>
  {/if}

  <main>
    {#if error}
      <div class="card notice" role="alert">
        <p class="error">{error}</p>
        {#if !ready}<button class="btn" onclick={load}>Try again</button>{/if}
      </div>
    {/if}

    {#if !ready}
      {#if !error}<p class="muted">Loading…</p>{/if}
    {:else if !person}
      <h1>Who is using this app?</h1>
      {#each people as p (p.id)}
        <button class="btn who" onclick={() => link(p.id)}>
          <span class="dot" style:background={p.colour}></span>{p.name}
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
    {:else if tab === 'today'}
      <h1>{today}</h1>
      {#key person.id}
        <StepsToday {person} />
        <ExerciseLog personId={person.id} />
      {/key}
    {:else if tab === 'days'}
      {#key person.id}
        <PastDays personId={person.id} />
      {/key}
    {:else}
      <Settings {people} {me} onsaved={saved} onlink={link} />
    {/if}
  </main>

  {#if ready && person}
    <nav>
      <button aria-current={tab === 'today' ? 'page' : undefined} onclick={() => (tab = 'today')}>Today</button>
      <button aria-current={tab === 'days' ? 'page' : undefined} onclick={() => (tab = 'days')}>Days</button>
      <button aria-current={tab === 'settings' ? 'page' : undefined} onclick={() => (tab = 'settings')}>
        Settings
      </button>
    </nav>
  {/if}
</div>

<style>
  .app {
    min-height: 100dvh;
    max-width: 560px;
    margin: 0 auto;
    display: flex;
    flex-direction: column;
  }
  header {
    padding: 0.75rem 1rem 0;
  }
  .people {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    min-height: 44px;
    padding: 0 1rem;
    border: 1px solid var(--line);
    border-radius: 22px;
    background: none;
    color: var(--muted);
    cursor: pointer;
  }
  .chip[aria-pressed='true'] {
    background: var(--surface-2);
    border-color: transparent;
    color: var(--text);
    font-weight: 600;
  }
  .dot {
    width: 10px;
    height: 10px;
    border-radius: 50%;
  }
  main {
    flex: 1;
    display: grid;
    align-content: start;
    gap: 0.75rem;
    padding: 1rem;
  }
  h1 {
    font-size: 1.5rem;
    line-height: 1.2;
    margin: 0.25rem 0;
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
    display: flex;
    padding-bottom: env(safe-area-inset-bottom);
    background: var(--bg);
    border-top: 1px solid var(--line);
  }
  nav button {
    flex: 1;
    min-height: 56px;
    border: 0;
    background: none;
    color: var(--muted);
    cursor: pointer;
  }
  nav button[aria-current] {
    color: var(--text);
    font-weight: 700;
    box-shadow: inset 0 3px var(--accent);
  }
</style>
