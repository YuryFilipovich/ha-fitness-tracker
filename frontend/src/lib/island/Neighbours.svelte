<script lang="ts">
  import { api } from '../api'
  import type { Member } from '../household/household'
  import { visible, type Person } from '../people'
  import { known, plan, titleOf, type Island } from './island'
  import IslandScene from './IslandScene.svelte'

  /** The islands of the others who compare themselves with the household. */
  let { person, members, onperson }: { person: Person; members: Member[]; onperson: (id: number) => void } = $props()

  const others = $derived(members.filter((m) => m.id !== person.id).map((m) => m.id).join())
  let islands = $state.raw<{ id: number; island: Island }[]>([])
  $effect(() => {
    const ids = others.split(',').filter(Boolean).map(Number)
    let gone = false
    // They are an extra: without an answer the row is simply shorter.
    Promise.all(ids.map((id) => api<Island>(`api/people/${id}/island`).then((island) => ({ id, island: known(island) }), () => null))).then((all) => {
      if (!gone) islands = all.filter((n) => n !== null).filter((n) => n.island.on && n.island.days.length > 0)
    })
    return () => (gone = true)
  })
</script>

{#if islands.length}
  <h2>Neighbours</h2>
  <div class="row" data-part="island-neighbours">
    {#each islands as n (n.id)}
      {const m = $derived(members.find((x) => x.id === n.id))}
      {#if m}
        <button type="button" class="card" onclick={() => onperson(n.id)}>
          <span class="picture"><IslandScene plan={plan(n.island)} colour={visible(m.colour)} day={n.island.days.length - 1} still /></span>
          <span class="text">
            <strong>{m.name}</strong>
            {#if n.island.titles.length}<small class="muted">{titleOf(n.island.titles[n.island.titles.length - 1], n.island.seed).name}</small>{/if}
          </span>
        </button>
      {/if}
    {/each}
  </div>
{/if}

<style>
  .row {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 260px), 1fr));
    gap: 1rem;
  }
  button {
    display: grid;
    padding: 0;
    border: 0;
    text-align: start;
    overflow: hidden;
  }
  .picture {
    display: block;
    aspect-ratio: 16 / 10;
  }
  .text {
    display: grid;
    padding: 0.75rem 1.25rem 1rem;
    overflow-wrap: anywhere;
  }
</style>
