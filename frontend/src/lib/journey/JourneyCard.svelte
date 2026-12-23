<script lang="ts">
  import { distance } from '../units.svelte'
  import { between, loadRoutes, ordinal, percent, ranking, type Journey, type Journeys, type Route } from './journey'
  import Shape from './Shape.svelte'

  /** On Today: how far each unfinished journey is. */
  let { person, data, onopen }: { person: number; data: Journeys; onopen: () => void } = $props()

  const open = $derived(data.journeys.filter((j) => j.status === 'walking' && (j.state === 'walking' || j.finished === data.today)))
  let prepared = $state.raw<Route[]>([])
  const routes = $derived([...data.routes, ...prepared])
  /** "2nd of 3 in the race", once there is someone to race with. */
  const rank = (j: Journey) => {
    const list = j.kind === 'race' ? ranking(j.people) : []
    return list.length > 1 ? `${ordinal(list.find((p) => p.person_id === person)!.rank)} of ${list.length} in the race` : ''
  }
  $effect(() => {
    if (open.length && !prepared.length) loadRoutes().then((r) => (prepared = r), () => {})
  })
</script>

{#each open as j (j.id)}
  {const route = $derived(routes.find((r) => r.id === j.route))}
  {#if route}
    {const next = $derived(between(route.stops, j.metres).next)}
    <button type="button" data-part="journey-card" class="card" onclick={onopen}>
      <Shape shape={route.shape} share={j.metres / route.length} />
      <span>
        <strong>{route.name}</strong>
        <span>{distance(j.metres)} done, {percent(j.metres, route.length)}%</span>
        {#if rank(j)}<span>{rank(j)}</span>{/if}
        <small class="muted">
          {#if next}{next.name} in {distance(next.at - j.metres)}{:else}You have arrived{/if}
        </small>
      </span>
    </button>
  {/if}
{/each}

<style>
  button {
    display: flex;
    align-items: center;
    gap: 1rem;
    width: 100%;
    border: 0;
    text-align: start;
  }
  @media (hover: hover) {
    button:hover {
      background: var(--surface-2);
    }
  }
  button > span {
    display: grid;
    min-width: 0;
    overflow-wrap: anywhere;
  }
</style>
