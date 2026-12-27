<script lang="ts">
  import { untrack } from 'svelte'
  import type { Journey, Route } from '../journey/journey'
  import Shape from '../journey/Shape.svelte'
  import type { Person } from '../people'
  import { longDate, plural } from '../progress'
  import { distance } from '../units.svelte'
  import { companions, listed, shown, stamps, type Stamp } from './passport'
  import Postcard from './Postcard.svelte'
  import StampArt from './StampArt.svelte'

  /** The stamps and postcards of every journey. Who walked more has no place here. */
  let { person, journeys, routeOf, nameOf, mayChange, start, onmilestones }: {
    person: Person
    /** The person's own, without invitations, the newest first. */
    journeys: Journey[]
    routeOf: (j: Journey) => Route | undefined
    nameOf: (id: number) => string
    mayChange: boolean
    /** The journey to open. */
    start: number | null
    /** Asks for milestones for a route the person made. */
    onmilestones: (route: Route) => void
  } = $props()

  /** So many of the stamps ahead have a place on the page. The rest are only counted. */
  const AHEAD = 3

  const books = $derived(
    journeys.flatMap((j) => {
      const route = routeOf(j)
      if (!route) return []
      const all = stamps(j, route)
      return [{ j, route, all, got: all.filter((s) => s.date) }]
    }),
  )
  const total = $derived(books.reduce((n, b) => n + b.got.length, 0))
  const first = $derived(books.flatMap((b) => b.got.map((s) => s.date!)).sort()[0])
  const finished = $derived(books.filter((b) => b.got.some((s) => s.kind === 'end')).length)

  let chosen = $state(untrack(() => start))
  const book = $derived(books.find((b) => b.j.id === chosen) ?? books[0])
  let picked = $state('')
  const open = $derived(book?.got.find((s) => s.id === picked) ?? book?.got.at(-1))
  const place = $derived(book && open ? book.got.indexOf(open) : -1)
  const left = $derived(book?.j.status === 'left')
  const ahead = $derived(book && !left ? book.all.filter((s) => !s.date) : [])
  const names = $derived(book ? companions(book.j, person.id, nameOf) : [])
  const plain = $derived(book?.route.stops.length === 2)
  const numberOf = (s: Stamp) => book!.all.indexOf(s)

  /** Collected since this device last showed the page. They are pressed onto it one after the other. */
  let fresh = $state.raw<string[]>([])
  const collected = $derived(book ? `${book.j.id}\n${book.got.map((s) => s.id).join('\n')}` : '')
  $effect(() => {
    if (!collected) return
    const [id, ...ids] = collected.split('\n')
    untrack(() => {
      const before = shown.get(+id)
      // The first time there can be many, and only the last few are worth waiting for.
      fresh = before ? ids.filter((s) => !before.includes(s)) : ids.slice(-3)
      shown.set(+id, ids)
    })
  })

  /** How many stamps of each journey this device has not shown. The open one is being shown. */
  const unseen = $derived(new Map(books.map((b) => [b.j.id, b === book ? 0 : b.got.filter((s) => !shown.get(b.j.id)?.includes(s.id)).length])))

  let album = $state<HTMLElement>()
  function pick(s: Stamp) {
    picked = s.id
    // On a phone the postcard is above the stamps.
    album?.scrollIntoView({ block: 'nearest', behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' })
  }
  const machine = $derived(
    `P<${person.name.replace(/ł/gi, 'l').normalize('NFD').replace(/[^A-Za-z]+/g, '<')}<<${String(total).padStart(3, '0')}<STAMPS`.toUpperCase().padEnd(80, '<').slice(0, 80),
  )
</script>

<div data-part="passport" class="passport">
  <section class="holder" aria-label="Passport of {person.name}">
    <svg class="cover" viewBox="0 0 120 164" aria-hidden="true">
      <rect width="120" height="164" rx="9" fill="#5a1a2b" />
      <rect width="9" height="164" rx="4" fill="#000" opacity=".22" />
      <rect x="14" y="8" width="98" height="148" rx="5" fill="none" stroke="#e3b862" stroke-width="1" opacity=".6" />
      <g fill="none" stroke="#e3b862" stroke-width="2.2" stroke-linecap="round">
        <circle cx="63" cy="78" r="25" />
        <ellipse cx="63" cy="78" rx="11" ry="25" />
        <path d="M38 78H88M42 65H84M42 91H84" />
        <path d="M34 98C44 112 82 112 92 98M34 98l-1 8M34 98l8 1" />
      </g>
      <g fill="#e3b862" text-anchor="middle" font-weight="700">
        <text x="63" y="36" font-size="12.500" letter-spacing="2">PASSPORT</text>
        <text x="63" y="140" font-size="7" letter-spacing="1.4">VIRTUAL JOURNEYS</text>
      </g>
    </svg>
    <div class="data">
      <dl>
        <div class="name"><dt>Holder</dt><dd>{person.name}</dd></div>
        <div><dt>Stamps</dt><dd>{total}</dd></div>
        <div><dt>Finished</dt><dd>{plural(finished, 'journey')}</dd></div>
        <div><dt>First stamp</dt><dd>{first ? longDate(first) : 'Soon'}</dd></div>
      </dl>
      <p class="machine" aria-hidden="true">{machine}</p>
    </div>
  </section>

  {#if books.length > 1}
    <div class="journeys" role="group" aria-label="Journeys in the passport">
      {#each books as b (b.j.id)}
        <button type="button" aria-pressed={b === book} onclick={() => ((chosen = b.j.id), (picked = ''))}>
          <strong>{b.route.name}</strong>
          <small>{b.j.ride ? 'By bike · ' : ''}{b.got.length === b.all.length ? 'Complete' : `${b.got.length} of ${plural(b.all.length, 'stamp')}`}{unseen.get(b.j.id) ? `, ${unseen.get(b.j.id)} new` : ''}</small>
        </button>
      {/each}
    </div>
  {/if}

  {#if book}
    <section class="book" aria-label={book.route.name} bind:this={album}>
      <div class="page">
        {#if open}
          <Postcard
            stamp={open}
            journey={book.j}
            route={book.route}
            number={numberOf(open)}
            {names}
            onprevious={place > 0 ? () => (picked = book!.got[place - 1].id) : undefined}
            onnext={place < book.got.length - 1 ? () => (picked = book!.got[place + 1].id) : undefined}
          />
        {:else}
          <p class="wait">
            {#if left}You left before the first stamp.{:else}Your first stamp and postcard wait in <strong>{book.route.stops[0].name}</strong>. The journey starts on {longDate(book.j.from)}.{/if}
          </p>
        {/if}
      </div>
      <div class="page">
        <header>
          <Shape shape={book.route.shape} share={book.j.metres / book.route.length} />
          <div>
            <h2>{book.route.name}</h2>
            <p>
              {names.length > 1 ? `${listed(names)} together` : names[0]}, {distance(book.route.length, 0)}.
              {#if left}You left{book.j.left ? ` on ${longDate(book.j.left)}` : ' before the start'}.{:else if book.j.finished}{longDate(book.j.from)} to {longDate(book.j.finished)}.{:else}Since {longDate(book.j.from)}.{/if}
            </p>
          </div>
        </header>
        <ol data-part="stamps">
          {#each book.got as s (s.id)}
            <li>
              <button
                type="button"
                class={{ fresh: fresh.includes(s.id) }}
                style:--wait="{0.25 + Math.max(0, fresh.indexOf(s.id)) * 0.35}s"
                aria-pressed={s === open}
                onclick={() => pick(s)}
              >
                <StampArt stamp={s} by={book.j.ride ? 'by bike' : 'on foot'} number={numberOf(s)} />
                <span class="spoken">{s.name}, {longDate(s.date!)}</span>
              </button>
            </li>
          {/each}
          {#each ahead.slice(0, AHEAD) as s (s.id)}
            <li class="ahead">
              <span><strong>{s.name}</strong><small>{s.at ? `in ${distance(Math.max(0, s.at - book.j.metres), 0)}` : longDate(book.j.from)}</small></span>
            </li>
          {/each}
        </ol>
        {#if ahead.length > AHEAD}<p class="more">And {ahead.length - AHEAD} more on the way to {book.route.stops.at(-1)!.name}.</p>{/if}
        {#if plain}
          <div class="hint">
            <p>
              This route has no milestones, so it has only three stamps and postcards: start, halfway and finish. Each milestone adds one of both.
            </p>
            {#if book.route.mine && mayChange}
              <button type="button" class="btn primary" onclick={() => onmilestones(book!.route)}>Add milestones</button>
            {/if}
          </div>
        {/if}
      </div>
    </section>
  {/if}
</div>

<style>
  /* The stamp is a drawing, so a screen reader gets this instead. */
  .spoken {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
  /* A passport is made of paper, by day and by night, so it keeps its own colours. */
  .passport {
    --paper: #f6efdc;
    --print: #2a2433;
    --faded: #6a5f68;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 1rem;
  }
  .holder {
    display: flex;
    align-items: stretch;
    gap: 0;
    overflow: hidden;
    border-radius: 14px;
    background: var(--paper);
    color: var(--print);
  }
  .cover {
    flex: none;
    align-self: center;
    width: 112px;
    margin: 0.75rem;
    filter: drop-shadow(0 4px 8px rgb(60 20 30 / 0.4));
  }
  @media (max-width: 359px) {
    .cover {
      width: 84px;
    }
  }
  .data {
    display: grid;
    flex: 1;
    align-content: space-between;
    gap: 0.75rem;
    min-width: 0;
    padding: 1rem 1rem 0.9rem 0.5rem;
  }
  dl {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.5rem 1rem;
    margin: 0;
  }
  .name {
    grid-column: 1 / -1;
  }
  dl div:last-child {
    grid-column: 1 / -1;
  }
  dt {
    font-size: 0.8125rem;
    color: var(--faded);
  }
  dd {
    margin: 0;
    font-size: 1.0625rem;
    font-weight: 700;
  }
  .name dd {
    overflow-wrap: anywhere;
    font-size: 1.375rem;
    line-height: 1.2;
  }
  .machine {
    overflow: hidden;
    color: var(--faded);
    font: 600 0.8125rem/1 ui-monospace, 'Courier New', monospace;
    letter-spacing: 0.12em;
    white-space: nowrap;
  }
  .journeys {
    display: flex;
    gap: 0.5rem;
    overflow-x: auto;
    scrollbar-width: none;
  }
  .journeys button {
    display: grid;
    flex: none;
    max-width: 16rem;
    min-height: 52px;
    padding: 0.4rem 1rem;
    border: 2px solid transparent;
    border-radius: 14px;
    background: var(--surface);
    text-align: start;
  }
  .journeys button[aria-pressed='true'] {
    border-color: var(--accent);
  }
  .journeys strong {
    overflow: hidden;
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .journeys small {
    color: var(--muted);
  }
  .journeys button:focus-visible {
    outline-offset: -4px;
  }
  .book {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    border-radius: 14px;
    background: var(--paper);
    color: var(--print);
    scroll-margin-top: 80px;
  }
  .page {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    align-content: start;
    gap: 1rem;
    min-width: 0;
    padding: 1rem;
  }
  /* Buttons lie on paper here, also in the dark look. */
  .book :global(.btn:not(.primary)) {
    background: #e6dbbf;
    color: var(--print);
  }
  .page header {
    display: flex;
    align-items: center;
    gap: 0.9rem;
    --muted: #b9ab91;
    --text: var(--print);
  }
  .page header div {
    min-width: 0;
  }
  h2 {
    font-size: 1.375rem;
  }
  .page header p,
  .more {
    font-size: 0.9375rem;
    color: var(--faded);
  }
  ol {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
    gap: 0.75rem 0.5rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    place-items: center;
    aspect-ratio: 1;
    min-width: 0;
  }
  li button {
    width: 100%;
    padding: 4px;
    border: 0;
    border-radius: 14px;
    background: none;
    color: inherit;
  }
  li button[aria-pressed='true'] {
    --paper: #eadfc2;
    background: #eadfc2;
  }
  @media (hover: hover) {
    li button:hover {
      background: #efe6cd;
    }
  }
  .fresh :global(svg) {
    animation: press 0.38s var(--wait) cubic-bezier(0.3, 0, 0.5, 1) backwards;
  }
  @keyframes press {
    from {
      transform: scale(2.1);
      opacity: 0;
    }
    70% {
      transform: scale(0.94);
      opacity: 1;
    }
  }
  .ahead span {
    display: grid;
    place-content: center;
    width: 88%;
    aspect-ratio: 1;
    padding: 0.4rem;
    border: 2px dashed #c2b28f;
    border-radius: 50%;
    text-align: center;
    color: var(--faded);
    font-size: 0.8125rem;
    line-height: 1.2;
  }
  .ahead strong {
    display: -webkit-box;
    overflow: hidden;
    font-weight: 600;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    overflow-wrap: anywhere;
  }
  .hint {
    display: grid;
    justify-items: start;
    gap: 0.75rem;
    padding: 1rem;
    border-radius: 12px;
    background: #eadfc2;
  }
  .wait {
    padding: 2rem 0.5rem;
    text-align: center;
  }
  @media (min-width: 900px) {
    .cover {
      width: 100px;
      margin: 0.9rem 1.25rem;
    }
    .data {
      padding: 1.25rem 1.5rem 1.1rem 0.5rem;
    }
    dl {
      grid-template-columns: 1.6fr repeat(3, 1fr);
    }
    .name,
    dl div:last-child {
      grid-column: auto;
    }
    .book {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      /* The fold in the middle. */
      background: linear-gradient(90deg, transparent 47%, rgb(90 60 30 / 0.16) 49.9%, rgb(90 60 30 / 0.26) 50%, rgb(90 60 30 / 0.1) 50.6%, transparent 53%) var(--paper);
    }
    .page {
      padding: 1.75rem;
    }
    .page:first-child > :global(.postcard) {
      position: sticky;
      top: 90px;
    }
    ol {
      grid-template-columns: repeat(auto-fill, minmax(116px, 1fr));
    }
  }
</style>
