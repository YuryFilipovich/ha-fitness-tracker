<script lang="ts">
  import { onDestroy } from 'svelte'
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import type { Household } from '../household/household'
  import Icon from '../Icon.svelte'
  import { visible, type Person } from '../people'
  import { givePicture } from '../picture'
  import { dayName, longDate, plural, shortDate } from '../progress'
  import Drawing from './Drawing.svelte'
  import { finds, known, levelOn, looks, plan, rarities, rarityOf, titleOf, type Building, type FindId, type Island, type Look } from './island'
  import IslandScene from './IslandScene.svelte'
  import Neighbours from './Neighbours.svelte'
  import { islandPicture } from './picture'
  import Rarity from './Rarity.svelte'
  import type { Spot } from './scene'
  import Treasure from './Treasure.svelte'
  import { aboutSpot, buildingText, daysUntil, todayText } from './words'

  let { person, island: newest, household, onchange, onopen, onperson }: {
    person: Person
    /** The island of this year, kept up to date by the app. */
    island: Island
    household: Household | null
    onchange: (i: Island) => void
    /** Opens a day. */
    onopen: (date: string) => void
    onperson: (id: number) => void
  } = $props()

  /** An earlier year, if one is chosen. */
  let older = $state.raw<Island | null>(null)
  let error = $state('')
  const island = $derived(known(older ?? newest))
  const made = $derived(plan(island))
  const colour = $derived(visible(person.colour))
  const last = $derived(island.days.length - 1)
  const waiting = $derived(island.state === 'waiting')

  /** The day that is shown, or null for the newest one. */
  let moment = $state<number | null>(null)
  const day = $derived(Math.min(moment ?? last, last))
  const date = $derived(made.date(Math.max(0, Math.floor(day))))
  let picked = $state.raw<Spot['of'] | null>(null)
  const about = $derived(picked ? aboutSpot(picked, made, day) : null)

  // A new answer makes new things. What was picked is looked up again by its day. One day can
  // bring several finds, buildings or ships.
  $effect(() => {
    if (!picked || picked.type === 'mountains') return
    const key = (t: Spot['of']) =>
      [t.type, t.day, t.type === 'building' ? t.building.exercise : t.type === 'find' ? t.find.id : t.type === 'ship' ? t.voyage.name : ''].join()
    const [old, all] = [picked, [...made.things, ...made.riders]]
    if (!all.some((t) => t === old)) picked = all.find((t) => key(t) === key(old)) ?? null
  })

  const title = $derived.by(() => {
    const month = date.slice(0, 7)
    const known = island.titles.filter((t) => moment === null || t.month < month)
    return known.length ? titleOf(known[known.length - 1], island.seed).name : `${person.name}’s ${island.year} island`
  })
  const today = $derived(todayText(island))
  const tower = $derived(island.towers.find((t) => t.standing))
  const floors = $derived(Math.floor((tower?.days ?? 0) / 7))

  let playing = $state(false)
  let frame = 0
  function play() {
    if (playing) return stop()
    picked = null
    playing = true
    const length = Math.min(16_000, 2500 + last * 45)
    const from = day >= last ? -0.9 : day
    const start = performance.now() - length * ((from + 0.9) / (last + 0.9))
    const step = (now: number) => {
      const t = Math.min(1, (now - start) / length)
      moment = -0.9 + (last + 0.9) * t
      if (t < 1) frame = requestAnimationFrame(step)
      else stop()
    }
    frame = requestAnimationFrame(step)
  }
  function stop() {
    cancelAnimationFrame(frame)
    playing = false
    moment = day >= last ? null : Math.max(0, Math.floor(day))
  }
  onDestroy(() => cancelAnimationFrame(frame))

  let wanted = 0
  async function choose(year: number) {
    stop()
    wanted = year
    error = ''
    moment = picked = null
    if (year === newest.year) {
      older = null
      return
    }
    try {
      const got = await api<Island>(`api/people/${person.id}/island?year=${year}`)
      if (wanted === year) older = got
    } catch (err) {
      if (wanted === year) error = explain(err)
    }
  }

  /** The building whose look is being chosen. */
  let changing = $state<Building | null>(null)
  let busy = $state(false)
  let changeError = $state('')
  async function setLook(look: Look | '') {
    busy = true
    changeError = ''
    try {
      const got = await api<Island>(`api/people/${person.id}/island/buildings/${changing!.exercise}`, { method: 'PUT', body: { look } })
      onchange(got)
      changing = null
      if (older) await choose(older.year)
    } catch (err) {
      changeError = explain(err)
    } finally {
      busy = false
    }
  }

  let saveError = $state('')
  /** The picture to hold down, where the browser can neither share nor download. */
  let picture = $state('')
  async function save() {
    saveError = ''
    try {
      picture = await givePicture(islandPicture(made, day, colour, title, `${person.name} · ${longDate(date)}`))
    } catch {
      saveError = 'The picture could not be made. Try again.'
    }
  }
  // Also when the page is left while the picture is open.
  $effect(() => {
    const url = picture
    return () => URL.revokeObjectURL(url)
  })

  const open = (id: string) => island.finds.find((f) => f.id === id)
  const showFind = (id: FindId) => show([...made.things, ...made.riders].find((t) => t.type === 'find' && t.find.id === id))
  const show = (of: Spot['of'] | undefined) => {
    if (!of) return
    stop()
    moment = null
    picked = of
    document.querySelector('[data-part="island-scene"]')?.scrollIntoView({ block: 'center' })
  }
</script>

<header>
  <div>
    <h1>{title}</h1>
    <p class="muted">
      {#if waiting}Your first island rises from the sea on 1 January {island.year}{:else if moment !== null}{longDate(date)}{:else if island.state === 'finished'}The whole year {island.year}{:else}{person.name}’s island on day {island.days.length} of {island.year}{/if}
    </p>
  </div>
  {#if newest.years.length > 1}
    <select aria-label="Year" value={island.year} onchange={(e) => choose(Number(e.currentTarget.value))}>
      {#each newest.years as y (y)}<option value={y}>{y}</option>{/each}
    </select>
  {/if}
</header>
{#if error}<p class="error" role="alert">{error}</p>{/if}

<section data-part="island" class="card main" aria-label="The island">
  <div data-part="island-scene">
    <IslandScene
      plan={made}
      {colour}
      {day}
      {playing}
      label={waiting ? 'The sea, with a message in a bottle' : `${title}: ${plural(island.buildings.length, 'building')}, ${plural(island.finds.length, 'rare find')}, ${plural(island.towers.length, 'lighthouse')}`}
      bind:picked
    />
  </div>
  {#if about}
    <div class="about" role="status">
      <div>
        <strong>{about.title}</strong>
        {#each about.lines as line}<p class="muted">{line}</p>{/each}
      </div>
      <button type="button" class="close" onclick={() => (picked = null)} aria-label="Close"><Icon name="close" size={20} /></button>
      {#if about.find}
        {const { find, rarity } = $derived(about)}
        <ol class="sizes" aria-label="How it grows">
          {#each rarities as r, i (r.name)}
            <li class={{ now: i + 1 === rarity }}><Drawing of={find!.id} level={i + 1} {colour} size={60} hidden={i + 1 > rarity!} /><small>{r.name}</small></li>
          {/each}
        </ol>
      {/if}
      {#if about.date || (about.building && island.may_change)}
        <p class="actions">
          {#if about.date}<button type="button" class="btn" onclick={() => onopen(about.date)}>Open this day</button>{/if}
          {#if about.building && island.may_change}<button type="button" class="btn" onclick={() => (changing = about.building!)}>Change the building</button>{/if}
        </p>
      {/if}
    </div>
  {/if}
  {#if waiting}
    <div class="soon">
      <span class="figure">{plural(daysUntil(island), 'day')} to go</span>
      <p>From 1 January, every day adds a piece to your island. Walking grows forests, running makes beaches and a coastal road, exercises raise mountains and buildings, and a streak builds a lighthouse.</p>
      <p class="muted">Nothing to set up. What you do before then does not count yet.</p>
    </div>
  {:else}
    <div class="time">
      <button type="button" class="btn" onclick={play} disabled={last < 1}>{playing ? 'Stop' : 'Watch it grow'}</button>
      <input
        type="range"
        min="0"
        max={Math.max(last, 1)}
        disabled={last < 1}
        value={Math.max(0, Math.floor(day))}
        aria-label="Day"
        aria-valuetext={longDate(date)}
        oninput={(e) => {
          if (playing) stop()
          const to = Number(e.currentTarget.value)
          moment = to >= last ? null : to
          picked = null
        }}
      />
      <span class="date">{shortDate(date)}</span>
      <button type="button" class="btn" onclick={save}>Save picture</button>
    </div>
    {#if saveError}<p class="error pad" role="alert">{saveError}</p>{/if}
  {/if}
</section>

<div class="columns">
  {#if !waiting}
    {#if island.state === 'growing'}
      <section class="card" data-part="island-today">
        <h2>Today</h2>
        <p><strong>{today.title}</strong></p>
        <p class="muted">{today.next}</p>
        <h3>Lighthouse</h3>
        {#if tower}
          <p><strong>{floors ? plural(floors, 'floor') : 'The first floor is being built'}</strong></p>
          <p class="muted">{plural(7 - (tower.days % 7), 'more active day')} for the next floor</p>
          <div class="bar" aria-hidden="true">{#each { length: 7 } as _, i}<i class={{ on: i < tower.days % 7 }}></i>{/each}</div>
        {:else}
          <p class="muted">The next active day starts one. Each week of a streak adds a floor.</p>
        {/if}
        {#if !island.possible.includes('statue')}
          <p class="muted">Without a step goal for {island.year}, walking adds land and trees, but only exercises and runs make a day active. You can set a goal under Settings, People.</p>
        {/if}
      </section>
    {/if}

    <Treasure person={person.id} plan={made} {colour} onchange={(got) => (older ? (older = got) : onchange(got))} onshow={showFind} />

    <section class="card" data-part="island-buildings">
      <h2>Buildings</h2>
      {#if island.buildings.length}
        <ul>
          {#each island.buildings as b (b.exercise)}
            {const level = $derived(levelOn(b, island.today))}
            <li>
              <button type="button" onclick={() => show(made.things.find((t) => t.type === 'building' && t.building === b))}>
                <Drawing of={b.look} {level} {colour} />
                <span>
                  <strong>{b.name}</strong>
                  <small class="muted">{looks[b.look]}. {buildingText(b, island.today)}</small>
                  <span class="bar" aria-hidden="true">{#each b.levels as _, i}<i class={{ on: i < level }}></i>{/each}</span>
                </span>
              </button>
            </li>
          {/each}
        </ul>
      {:else}
        <p class="muted">Every exercise you log has a building of its own. The first set lays the first stone.</p>
      {/if}
    </section>
  {/if}

  <section class="card" data-part="island-finds">
    <h2>Rare finds</h2>
    <p class="muted">{waiting ? 'What there will be to discover' : `${island.finds.length} of ${island.possible.length} discovered`}. Each one grows with its stars: {rarities.map((r) => `${r.name.toLowerCase()} with ${r.stars}`).join(', ')}. Treasures hold stars too.</p>
    <ul class="finds">
      {#each island.possible as id (id)}
        {const found = $derived(open(id))}
        <li>
          <button
            type="button"
            disabled={!found}
            onclick={() => showFind(id)}
          >
            <Drawing of={id} level={found ? rarityOf(found.dates.length) : 2} {colour} size={80} hidden={!found} />
            <strong>{finds[id].name}</strong>
            {#if found}<Rarity stars={found.dates.length} />{:else}<small class="muted">{finds[id].how}</small>{/if}
          </button>
        </li>
      {/each}
      {#if island.voyages.length}
        <li>
          <button type="button" onclick={() => show(made.riders.find((r) => r.type === 'ship'))}>
            <Drawing of="ship" {colour} size={72} />
            <strong>{plural(island.voyages.length, 'ship')}</strong>
            <small class="muted">One for each finished journey</small>
          </button>
        </li>
      {/if}
    </ul>
  </section>

  {#if island.titles.length}
    <section class="card" data-part="island-names">
      <h2>Names so far</h2>
      <p class="muted">Each finished month gives the island a new one.</p>
      <ol>
        {#each island.titles.toReversed() as t (t.month)}
          {const name = $derived(titleOf(t, island.seed))}
          <li>
            <span class="month">{dayName(`${t.month}-01`).split(' ')[2]}</span>
            <span><strong>{name.name}</strong><small class="muted">{name.why}</small></span>
          </li>
        {/each}
      </ol>
    </section>
  {/if}
</div>

{#if household?.joined && !waiting}
  <Neighbours {person} members={household.members} {onperson} />
{/if}

{#if changing}
  <Dialog title="Building for {changing.name}" wide onclose={() => (changing = null)}>
    <p class="muted">Its size stays the same. Only you decide how your island looks.</p>
    {#if changeError}<p class="error" role="alert">{changeError}</p>{/if}
    <div class="looks">
      {#each Object.entries(looks) as [id, name] (id)}
        <button type="button" aria-pressed={changing.look === id} disabled={busy} onclick={() => setLook(id as Look)}>
          <Drawing of={id as Look} level={4} {colour} size={84} />
          {name}
        </button>
      {/each}
    </div>
    {#if changing.chosen}<button type="button" class="btn usual" disabled={busy} onclick={() => setLook('')}>Back to the usual building</button>{/if}
  </Dialog>
{/if}
{#if picture}
  <Dialog title="Save picture" onclose={() => (picture = '')}>
    <p>Touch and hold the picture to save it.</p>
    <img src={picture} alt={title} />
  </Dialog>
{/if}

<style>
  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
  }
  header > div {
    min-width: 0;
  }
  select {
    width: auto;
  }
  .main {
    padding: 0;
    overflow: hidden;
  }
  .about {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 0.5rem 1rem;
    padding: 1rem 0.75rem 1rem 1.25rem;
    border-bottom: 1px solid var(--line);
  }
  /* On the whole screen it lies over the picture. */
  .main:has(:global(.scene.large)) .about {
    position: fixed;
    left: 12px;
    right: 12px;
    bottom: calc(12px + env(safe-area-inset-bottom));
    z-index: 21;
    max-width: 440px;
    border: 0;
    border-radius: 16px;
    background: var(--surface);
    box-shadow: 0 4px 18px rgb(0 0 0 / 0.3);
  }
  .close {
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: var(--surface-2);
  }
  .sizes {
    grid-column: 1 / -1;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    max-width: 420px;
    margin: 0;
    text-align: center;
  }
  ol.sizes li {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    justify-items: center;
    gap: 0;
    padding: 0.25rem 0;
    border: 0;
    border-radius: 12px;
  }
  ol.sizes .now {
    background: var(--surface-2);
    font-weight: 600;
  }
  .actions {
    grid-column: 1 / -1;
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  .soon {
    display: grid;
    gap: 0.5rem;
    max-width: 65ch;
    padding: 1.25rem;
  }
  .time {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem;
  }
  .time .btn {
    flex: none;
  }
  .time input {
    flex: 1;
    min-width: 0;
    min-height: 44px;
    padding: 0;
    border: 0;
    background: none;
    accent-color: var(--accent);
  }
  .date {
    flex: none;
    min-width: 3.5rem;
    font-weight: 600;
    text-align: end;
  }
  @media (max-width: 599px) {
    .time {
      flex-wrap: wrap;
    }
    .time input {
      order: -2;
      flex-basis: calc(100% - 5rem);
    }
    .date {
      order: -1;
    }
    .time .btn {
      flex: 1;
    }
  }
  .pad {
    padding: 0 1.25rem 1rem;
  }
  .columns {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 1rem;
  }
  @media (min-width: 900px) {
    .columns {
      display: block;
      columns: 2;
    }
    .columns:has(> :only-child) {
      columns: 1;
    }
    .columns > :global(section) {
      break-inside: avoid;
      margin-bottom: 1rem;
    }
  }
  h3 {
    margin-top: 1rem;
    font-size: 1rem;
  }
  ul,
  ol {
    display: grid;
    gap: 0.25rem;
    margin: 0.5rem 0 0;
    padding: 0;
    list-style: none;
  }
  li button {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    width: 100%;
    padding: 0.375rem;
    border: 0;
    border-radius: 14px;
    background: none;
    text-align: start;
  }
  li button > span {
    display: grid;
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  li button:disabled {
    cursor: default;
  }
  @media (hover: hover) {
    li button:not(:disabled):hover {
      background: var(--surface-2);
    }
  }
  .bar {
    display: flex;
    gap: 4px;
    margin-top: 0.5rem;
  }
  .bar i {
    flex: 1;
    max-width: 48px;
    height: 6px;
    border-radius: 3px;
    background: var(--line);
  }
  .bar .on {
    background: var(--accent);
  }
  .finds {
    grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
  }
  .finds button {
    flex-direction: column;
    gap: 0.25rem;
    height: 100%;
    text-align: center;
    overflow-wrap: anywhere;
  }
  ol li {
    display: grid;
    grid-template-columns: 5.5rem minmax(0, 1fr);
    gap: 0.5rem;
    padding: 0.5rem 0;
  }
  ol li + li {
    border-top: 1px solid var(--line);
  }
  ol li > span {
    display: grid;
  }
  .month {
    color: var(--muted);
  }
  .looks {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
    gap: 0.5rem;
    margin: 1rem 0;
  }
  .looks button {
    display: grid;
    justify-items: center;
    align-content: end;
    gap: 0.5rem;
    padding: 0.75rem 0.25rem;
    border: 2px solid transparent;
    border-radius: 14px;
    background: var(--surface-2);
  }
  .looks [aria-pressed='true'] {
    border-color: var(--accent);
    font-weight: 600;
  }
  .usual {
    width: 100%;
  }
  img {
    display: block;
    width: 100%;
    margin-top: 1rem;
    border-radius: 14px;
  }
</style>
