<script lang="ts">
  import Icon from '../Icon.svelte'
  import { visible, type Person } from '../people'
  import { longDate, plural, shortDate } from '../progress'
  import { daysBetween } from '../running/running'
  import { distance } from '../units.svelte'
  import { facts, ordinal, percent, ranking, shares, type Journey, type Route } from './journey'

  /** What a finished journey was like. It stays, so it can be opened again at any time. */
  let { person, journey: j, route, nameOf, colourOf }: {
    person: Person
    journey: Journey
    route: Route
    nameOf: (id: number) => string
    colourOf: (id: number) => string
  } = $props()

  const days = $derived(daysBetween(j.from, j.finished!) + 1)
  const race = $derived(j.kind === 'race' ? ranking(j.people) : [])
  const place = $derived(race.find((p) => p.person_id === person.id)?.rank ?? 1)
  type Row = { id: number; name: string; colour: string; metres: number; share: number; note: string }
  const rows = $derived.by((): Row[] => {
    const row = (id: number, metres: number, share: number, note: string) => ({ id, name: nameOf(id), colour: visible(colourOf(id)), metres, share, note })
    if (j.kind === 'race')
      return race.map((p) =>
        row(p.person_id, p.metres, percent(p.metres, route.length),
          p.finished ? `Arrived on ${shortDate(p.finished)}, after ${plural(daysBetween(j.from, p.finished) + 1, 'day')}` : p.status === 'left' ? 'Left the race' : 'Still on the way'),
      )
    if (j.kind === 'solo') return []
    const list = j.people.filter((p) => p.status !== 'invited').toSorted((a, b) => b.metres - a.metres)
    const parts = shares([...list.map((p) => p.metres), j.others])
    const all = list.map((p, i) => row(p.person_id, p.metres, parts[i], `${j.ride ? 'Cycled' : 'Walked'} on ${plural(p.days, 'day')}${p.status === 'left' ? ', then left' : ''}`))
    if (j.others) all.push({ id: 0, name: 'People who no longer take part', colour: 'var(--muted)', metres: j.others, share: parts.at(-1)!, note: '' })
    return all
  })
  const title = $derived(
    j.status === 'left' ? 'Journey finished' : j.kind === 'race' ? (race.length > 1 ? `You arrived ${ordinal(place)} of ${race.length}` : 'You arrived') : j.kind === 'household' ? 'You did it together' : 'You did it',
  )
  const waiting = $derived(j.kind === 'race' ? j.people.filter((p) => p.status === 'invited').map((p) => nameOf(p.person_id)) : [])
</script>

<section data-part="journey-finish" class="card" aria-label={route.name}>
  <header>
    <span class="medal"><Icon name="flag" size={30} /></span>
    <div>
      <h2>{title}</h2>
      <p><strong>{route.name}</strong>, {distance(route.length, 0)}{j.ride ? ' by bike' : ''} in <strong>{plural(days, 'day')}</strong></p>
      <p class="muted">Started on {longDate(j.from)}. Arrived on {longDate(j.finished!)}.</p>
    </div>
  </header>

  {#if rows.length}
    <div class="who">
      <h3>{j.kind === 'race' ? 'The race' : j.ride ? 'Who cycled how much' : 'Who walked how much'}</h3>
      {#if j.kind === 'household'}
        <div class="parts" aria-hidden="true">
          {#each rows as r (r.id)}<span style:flex-grow={r.metres} style:background={r.colour}></span>{/each}
        </div>
      {/if}
      <ul>
        {#each rows as r (r.id)}
          <li>
            <i style:background={r.colour}></i>
            <span>{r.name}<small class="muted">{r.note}</small></span>
            <span class="numbers"><strong>{r.share}%</strong><small>{distance(r.metres)}</small></span>
          </li>
        {/each}
      </ul>
      {#if waiting.length}<p class="muted small">Waiting for an answer from {waiting.join(' and ')}.</p>{/if}
    </div>
  {/if}

  <dl>
    {#each facts(j, route, nameOf) as f (f.label)}
      <div>
        <dt>{f.label}</dt>
        <dd><strong>{f.value}</strong>{#if f.note}<small class="muted">{f.note}</small>{/if}</dd>
      </div>
    {/each}
  </dl>
</section>

<style>
  section {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 1.5rem;
  }
  header {
    display: flex;
    align-items: center;
    gap: 1rem;
  }
  header div {
    display: grid;
    gap: 0.25rem;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  h2 {
    font-size: 1.75rem;
    line-height: 1.15;
  }
  h3 {
    margin: 0;
    font-size: 1rem;
  }
  .medal {
    display: grid;
    flex: none;
    place-items: center;
    width: 64px;
    height: 64px;
    border-radius: 50%;
    background: var(--accent);
    color: var(--on-accent);
  }
  .who {
    display: grid;
    align-content: start;
    gap: 0.75rem;
    min-width: 0;
  }
  .parts {
    display: flex;
    gap: 3px;
    height: 20px;
    overflow: hidden;
    border-radius: 10px;
  }
  .parts span {
    flex-basis: 0;
    min-width: 4px;
  }
  ul {
    display: grid;
    gap: 0.5rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    min-height: 44px;
  }
  li i {
    flex: none;
    width: 12px;
    height: 12px;
    border-radius: 50%;
  }
  li span {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  li .numbers {
    flex: none;
    text-align: end;
  }
  .numbers strong {
    font-size: 1.25rem;
  }
  small {
    display: block;
    font-size: 0.875rem;
  }
  .small {
    font-size: 0.875rem;
  }
  dl {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 9.5rem), 1fr));
    align-content: start;
    gap: 0.5rem;
    min-width: 0;
    margin: 0;
  }
  dl div {
    min-width: 0;
    padding: 0.75rem 0.9rem;
    border-radius: 14px;
    background: var(--surface-2);
    overflow-wrap: anywhere;
  }
  dt {
    font-size: 0.875rem;
    color: var(--muted);
  }
  dd {
    margin: 0.15rem 0 0;
  }
  dd strong {
    font-size: 1.125rem;
  }
  @media (min-width: 900px) {
    section:has(.who) {
      grid-template-columns: minmax(0, 5fr) minmax(0, 7fr);
    }
    header {
      grid-column: 1 / -1;
    }
  }
</style>
