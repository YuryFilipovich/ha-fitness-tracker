<script lang="ts">
  import { distance } from '../units.svelte'
  import { between, loadRoutes, percent, type Journeys, type Route } from './journey'
  import Shape from './Shape.svelte'

  /** On Today: how far each unfinished journey is. */
  let { data, onopen }: { data: Journeys; onopen: () => void } = $props()

  const open = $derived(data.journeys.filter((j) => j.status === 'walking' && (j.state === 'walking' || j.finished === data.today)))
  let routes = $state.raw<Route[]>([])
  $effect(() => {
    if (open.length && !routes.length) loadRoutes().then((r) => (routes = r), () => {})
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
  }
</style>
