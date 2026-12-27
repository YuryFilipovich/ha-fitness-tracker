<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import { api, explain } from '../api'
  import Choice from '../Choice.svelte'
  import { newKey } from '../key'
  import { scenes, type Scene } from '../passport/names'
  import { sceneName, sceneOf } from '../passport/passport'
  import { paint } from '../passport/scenes'
  import type { Person } from '../people'
  import { distance } from '../units.svelte'
  import { duration, loadWay, prompt, wayPath, type Journeys, type Pass, type Route, type Stop, type Way } from './journey'
  import JourneyMap from './JourneyMap.svelte'

  /** Makes a route, or changes one. A route is saved as soon as its way is known. */
  let { person, data, ride = false, route: given = null, onchange, onclose }: {
    person: Person
    data: Journeys
    /** For a journey by bike. */
    ride?: boolean
    route?: Route | null
    onchange: (d: Journeys) => void
    /** With the route to use next, or null. */
    onclose: (route: Route | null) => void
  } = $props()

  type Place = { name: string; detail: string; lat: number; lon: number }
  type End = { title: string; text: string; found: Place[] | null; chosen: Place | null; error: string }
  const end = (title: string): End => ({ title, text: '', found: null, chosen: null, error: '' })

  const uid = $props.id()
  const usual = $derived(ride ? data.usual_ride : data.usual)
  let id = $state(untrack(() => given?.id ?? ''))
  const route = $derived(data.routes.find((r) => r.id === id))
  const base = $derived(`api/people/${person.id}/`)

  // Where the way comes from.
  const canSearch = $derived(data.search.length > 0)
  let how = $state<'search' | 'file'>(untrack(() => (data.search.length ? 'search' : 'file')))
  const ends = $state([end('From'), end('To')])
  let file = $state<File | null>(null)
  let names = $state(['', ''])
  const key = newKey()
  let busy = $state('')
  let problem = $state('')

  async function find(e: SubmitEvent, at: End) {
    e.preventDefault()
    if (busy || at.text.trim().length < 2) return
    busy = at.title
    at.error = ''
    at.found = null
    try {
      const found = await api<Place[]>(`${base}journey-places`, { method: 'POST', body: { text: at.text } })
      if (!found.length) at.error = 'Nothing found. Try another spelling, or add the country.'
      if (found.length === 1) at.chosen = found[0]
      else at.found = found
    } catch (err) {
      at.error = explain(err)
    } finally {
      busy = ''
    }
  }

  async function make(e: Event) {
    e.preventDefault()
    if (busy) return
    problem = ''
    busy = 'way'
    try {
      const old = new Set(data.routes.map((r) => r.id))
      const query = new URLSearchParams({ key, start: names[0], end: names[1] })
      const next =
        how === 'file'
          ? await api<Journeys>(`${base}journey-files?${query}`, { method: 'POST', body: file })
          : await api<Journeys>(`${base}journey-routes`, { method: 'POST', body: { key, start: ends[0].chosen, end: ends[1].chosen, ride } })
      onchange(next)
      open(next.routes.find((r) => r.mine && !old.has(r.id)))
    } catch (err) {
      problem = explain(err)
    } finally {
      busy = ''
    }
  }

  // The route itself.
  let name = $state('')
  let stops = $state<Stop[]>([])
  let way = $state.raw<Way | null>(null)
  let along = $state.raw<Pass[]>([])
  let question = $state('')
  let answer = $state('')
  let problems = $state<string[]>([])
  let checked = $state(false)
  let copied = $state('')
  let copiedTimer: ReturnType<typeof setTimeout>
  let sure = $state(false)
  let field = $state<HTMLTextAreaElement>()
  const between = $derived(stops.slice(1, -1))
  /** What the map shows, with changes that are not saved yet. */
  const drawn = $derived(route && { ...route, name, stops })

  type Checked = { along: Pass[]; stops: Stop[]; problems: string[] }
  const ask = (route: string, text: string) =>
    api<Checked>(`${base}journey-routes/${route.slice(4)}/milestones`, { method: 'POST', body: { text } })

  async function open(r: Route | undefined) {
    if (!r) return
    id = r.id
    name = r.name
    stops = r.stops.map((s) => ({ ...s }))
    try {
      way = await loadWay(wayPath(r.id, person.id))
      along = (await ask(r.id, '')).along
      question = prompt(r.stops[0].name, r.stops.at(-1)!.name, r.length, along, ride)
    } catch (err) {
      problem = explain(err)
    }
  }
  onMount(() => void open(data.routes.find((r) => r.id === id)))

  /** Each step of the form begins at its top. */
  const top = (node: HTMLElement) => {
    node.parentElement!.scrollTop = 0
  }

  /** The question follows the names of the start and the end, unless it was changed by hand. */
  function rename(index: number, value: string) {
    const was = prompt(stops[0].name, stops.at(-1)!.name, route!.length, along, ride)
    stops[index].name = value
    if (question === was) question = prompt(stops[0].name, stops.at(-1)!.name, route!.length, along, ride)
  }

  async function copy() {
    copied = 'Copied'
    try {
      await navigator.clipboard.writeText(question)
    } catch {
      // Browsers allow that only on a safe address, and Home Assistant at home often has none.
      field!.select()
      if (!document.execCommand('copy')) copied = 'Selected. Copy it now.'
    }
    clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => (copied = ''), 4000)
  }

  async function check() {
    if (busy || !answer.trim()) return
    busy = 'check'
    problem = ''
    problems = []
    checked = false
    try {
      const got = await ask(id, answer)
      // The names of the start and the end may have been changed here.
      const [first, last] = [{ ...stops[0] }, { ...stops.at(-1)! }]
      stops = got.stops
      Object.assign(stops[0], { name: first.name, scene: first.scene })
      Object.assign(stops.at(-1)!, { name: last.name, scene: last.scene })
      problems = got.problems
      checked = true
      answer = ''
    } catch (err) {
      problem = explain(err)
    } finally {
      busy = ''
    }
  }

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (busy) return
    busy = 'save'
    problem = ''
    try {
      const next = await api<Journeys>(`${base}journey-routes/${id.slice(4)}`, { method: 'PUT', body: { name, stops: $state.snapshot(stops) } })
      onchange(next)
      onclose(next.routes.find((r) => r.id === id) ?? null)
    } catch (err) {
      problem = `Not saved. ${explain(err)}`
    } finally {
      busy = ''
    }
  }

  async function remove() {
    busy = 'delete'
    problem = ''
    try {
      onchange(await api<Journeys>(`${base}journey-routes/${id.slice(4)}`, { method: 'DELETE' }))
      onclose(null)
    } catch (err) {
      problem = explain(err)
      busy = ''
    }
  }
</script>

{#snippet picture(s: Stop)}
  <div class="picture">
    <svg viewBox="0 0 600 400" aria-hidden="true">{@html paint(sceneOf(s), s.name, `${uid}-${stops.indexOf(s)}`)}</svg>
    <select
      aria-label="Postcard of {s.name}"
      value={s.scene ?? ''}
      onchange={(e) => (s.scene = (e.currentTarget.value || undefined) as Scene | undefined)}
    >
      <option value="">Auto{s.scene ? '' : `: ${sceneName(sceneOf(s)).toLowerCase()}`}</option>
      {#each Object.entries(scenes) as [id, name] (id)}<option value={id}>{name}</option>{/each}
    </select>
  </div>
{/snippet}

{#if !route || !drawn}
  <div class="form" {@attach top}>
    {#if canSearch}
      <Choice
        label="How to make the route"
        options={[{ id: 'search', name: 'Two places' }, { id: 'file', name: 'GPX file' }]}
        chosen={how}
        onchoose={(h) => (how = h)}
      />
    {/if}
    <div class="note passport">
      <p>
        <strong>For your passport:</strong> once the way is found, add milestones to it. Each one becomes a stamp and a postcard when you reach it.
      </p>
    </div>
    {#if how === 'search'}
      <div class="two">
        {#each ends as at (at.title)}
          <form class="end" onsubmit={(e) => find(e, at)}>
            {#if at.chosen}
              <p>
                <span>{at.title}</span>
                <strong>{at.chosen.name}</strong>
                <small class="muted">{at.chosen.detail}</small>
              </p>
              <button type="button" class="btn" onclick={() => (at.chosen = null)} aria-label="Change {at.chosen.name}">Change</button>
            {:else}
              <label>
                {at.title}
                <input type="text" maxlength="200" autocomplete="off" enterkeyhint="search" placeholder="Town, country" bind:value={at.text} />
              </label>
              <button class="btn" disabled={!!busy || at.text.trim().length < 2} aria-label="Find {at.title.toLowerCase()}">
                {busy === at.title ? 'Finding…' : 'Find'}
              </button>
              {#if at.error}<p class="error wide" role="alert">{at.error}</p>{/if}
              {#if at.found?.length}
                <ul class="wide" aria-label="Found places">
                  {#each at.found as p, i (i)}
                    <li>
                      <button type="button" class="btn" onclick={() => (at.chosen = p)}>
                        <strong>{p.name}</strong><small class="muted">{p.detail}</small>
                      </button>
                    </li>
                  {/each}
                </ul>
              {/if}
            {/if}
          </form>
        {/each}
      </div>
      <p class="muted small">
        Finding a place sends its name to <strong>{data.search[0]}</strong>, and finding the way sends both places to
        <strong>{data.search[1]}</strong>. These public OpenStreetMap servers also see the internet address of your home, but no names and
        nothing you have recorded. A town is enough, so you need not give your own address. The finished route stays in this app.
      </p>
      {#if problem}<p class="error" role="alert">{problem}</p>{/if}
      <div class="foot">
        <button type="button" class="btn primary" disabled={!!busy || !ends[0].chosen || !ends[1].chosen} onclick={make}>
          {busy === 'way' ? 'Finding the way… Long ones take a minute' : ride ? 'Find the way by bike' : 'Find the way on foot'}
        </button>
        <button type="button" class="btn" onclick={() => onclose(null)}>Back</button>
      </div>
    {:else}
      <form onsubmit={make}>
        <p class="muted small">
          Choose a GPX file with a track or a route. Many route planners and sport watches can save one.
          {#if canSearch}Nothing leaves your home.{:else}The search between two places is turned off in the app’s configuration.{/if}
        </p>
        <label>
          GPX file, up to 15 MB
          <input type="file" required onchange={(e) => (file = e.currentTarget.files?.[0] ?? null)} />
        </label>
        <div class="two">
          <label>Name of the start <input type="text" maxlength="80" required bind:value={names[0]} /></label>
          <label>Name of the end <input type="text" maxlength="80" required bind:value={names[1]} /></label>
        </div>
        {#if problem}<p class="error" role="alert">{problem}</p>{/if}
        <div class="foot">
          <button class="btn primary" disabled={!!busy}>{busy === 'way' ? 'Reading the file…' : 'Make the route'}</button>
          <button type="button" class="btn" onclick={() => onclose(null)}>Back</button>
        </div>
      </form>
    {/if}
  </div>
{:else}
  <form onsubmit={save} {@attach top}>
    <p>
      <span class="figure">{distance(route.length, 0)}</span>
      {#if usual >= 100}<span class="muted">about {duration(Math.ceil(route.length / usual))} at your usual pace</span>{/if}
    </p>
    <div class="route">
      <div class="steps">
        {#if way}
          <JourneyMap route={drawn} {way} metres={0} today={0} from={0} colour="var(--steps)" shared={false} preview picked={null} />
          {#if way.ships.length}<p class="muted">Dotted parts, such as ferries or gaps in the file, count no distance.</p>{/if}
        {:else if !problem}
          <p class="muted">Loading the map…</p>
        {/if}
      </div>
      <div class="steps">
        <label>Name of the route <input type="text" maxlength="80" required bind:value={name} /></label>
        {#each [0, stops.length - 1] as i (i ? 'end' : 'start')}
          <label>
            {i ? 'End' : 'Start'}
            <input type="text" maxlength="80" required value={stops[i]?.name} oninput={(e) => rename(i, e.currentTarget.value)} />
          </label>
          {#if stops[i]}{@render picture(stops[i])}{/if}
        {/each}
      </div>
    </div>

    <section aria-label="Milestones">
      <h3>Milestones for your passport <small class="muted">optional</small></h3>
      <p class="note passport">
        {#if between.length}
          Your passport can get {between.length + 2} stamps and postcards on this route, one for each milestone and for the start and the end.
          You can choose the picture on each postcard.
        {:else}
          Your passport needs milestones: each one becomes a stamp and a postcard when you reach it. Without them, this route gives only three:
          start, halfway and finish. You can also add them later.
        {/if}
      </p>
      {#if checked}
        <p role="status">
          {between.length === 1 ? '1 milestone is' : `${between.length} milestones are`} on the way. Look at them, remove what you do not want, and
          save the route.
        </p>
      {/if}
      {#if problems.length}
        <div class="note">
          <p>Left out:</p>
          <ul class="plain">{#each problems as p, i (i)}<li>{p}</li>{/each}</ul>
        </div>
      {/if}
      {#if between.length}
        <ol>
          {#each stops as s, i (s)}
            {#if i > 0 && i < stops.length - 1}
              <li>
                <span><strong>{s.name}</strong> <small class="muted">{distance(s.at, 0)}</small><small>{s.about}</small>{@render picture(s)}</span>
                <button type="button" class="btn" onclick={() => stops.splice(i, 1)} aria-label="Remove {s.name}">×</button>
              </li>
            {/if}
          {/each}
        </ol>
      {/if}
      <details open={!between.length}>
        <summary>{between.length ? 'Replace them' : 'Get milestones'} with the help of an AI assistant</summary>
        <div class="steps">
          <p>
            1. Copy this question into any assistant, such as Claude or ChatGPT. It already has your start, your end, the length and where the
            way goes. The app itself sends nothing.
          </p>
          <textarea bind:this={field} bind:value={question} rows="6" aria-label="Question for the assistant"></textarea>
          <button type="button" class="btn" disabled={!question} onclick={copy}><span role="status">{copied || 'Copy the question'}</span></button>
          <p>2. Paste the whole answer here. The app checks that each place really is on the way. It cannot check whether the texts are true.</p>
          <textarea bind:value={answer} rows="4" maxlength="200000" aria-label="Answer of the assistant" placeholder={'[{"name": …'}></textarea>
          <button type="button" class="btn" disabled={!!busy || !answer.trim()} onclick={check}>{busy === 'check' ? 'Checking…' : 'Check the answer'}</button>
        </div>
      </details>
    </section>

    {#if !route.used}
      {#if sure}
        <div class="two">
          <button type="button" class="btn danger" disabled={!!busy} onclick={remove}>Delete this route</button>
          <button type="button" class="btn" onclick={() => (sure = false)}>Keep</button>
        </div>
      {:else}
        <button type="button" class="btn" onclick={() => (sure = true)}>Delete…</button>
      {/if}
    {/if}
    <div class="foot">
      {#if problem}<p class="error" role="alert">{problem}</p>{/if}
      <button class="btn primary" disabled={!!busy}>{busy === 'save' ? 'Saving…' : 'Save the route'}</button>
    </div>
  </form>
{/if}

<style>
  form,
  .form,
  section,
  .steps {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    align-content: start;
    gap: 1rem;
  }
  .two {
    display: grid;
    align-items: start;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 240px), 1fr));
    gap: 1rem;
  }
  .small {
    font-size: 0.875rem;
  }
  /* On a PC the names are beside the map. */
  .route {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 1rem 1.25rem;
  }
  @media (min-width: 720px) {
    .route {
      grid-template-columns: 3fr 2fr;
    }
  }
  .note {
    padding: 0.75rem 1rem;
    border-radius: 14px;
    background: var(--surface-2);
    font-size: 0.875rem;
  }
  label {
    display: grid;
    align-content: start;
    gap: 0.375rem;
    min-width: 0;
    font-size: 0.9375rem;
    font-weight: 600;
  }
  .end {
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: end;
    gap: 0.5rem;
  }
  .end p:not(.error) {
    display: grid;
  }
  .end p span {
    margin-bottom: 0.25rem;
    font-size: 0.9375rem;
    font-weight: 600;
  }
  .wide {
    grid-column: 1 / -1;
  }
  ul,
  ol {
    display: grid;
    gap: 0.375rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  ul .btn {
    display: grid;
    justify-content: start;
    justify-items: start;
    width: 100%;
    text-align: start;
    font-weight: 400;
  }
  .plain {
    overflow-wrap: anywhere;
  }
  ol li {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  ol span {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  ol small ~ small {
    display: block;
  }
  .passport strong {
    font-weight: 600;
  }
  .picture {
    display: flex;
    align-items: center;
    gap: 0.6rem;
  }
  .picture svg {
    flex: none;
    width: 60px;
    border-radius: 6px;
  }
  .picture select {
    flex: 1;
    min-width: 0;
    max-width: 16rem;
    min-height: 44px;
    padding: 0.25rem 0.5rem;
  }
  ol .picture {
    margin-top: 0.4rem;
  }
  /* A long list draws only the pictures in view. */
  ol li {
    content-visibility: auto;
    contain-intrinsic-size: auto 130px;
  }
  h3 {
    font-size: 1.0625rem;
  }
  h3 small {
    font-weight: 400;
  }
  summary {
    min-height: 44px;
    padding: 0.6rem 0;
    font-weight: 600;
    cursor: pointer;
  }
  textarea {
    resize: vertical;
    font-size: 1rem;
  }
  input[type='file'] {
    padding: 0.6rem;
  }
  .danger {
    color: var(--danger);
  }
</style>
