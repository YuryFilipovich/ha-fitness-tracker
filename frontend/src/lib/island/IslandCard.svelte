<script lang="ts">
  import { plural } from '../progress'
  import { visible, type Person } from '../people'
  import { known, plan, titleOf, type Island } from './island'
  import IslandScene from './IslandScene.svelte'
  import { daysUntil, huntsNow, huntText, runs, todayText } from './words'

  /** The island on Today, with what today has added. */
  let { person, island: given, onopen }: { person: Person; island: Island; onopen: () => void } = $props()

  const island = $derived(known(given))
  const made = $derived(plan(island))
  const waiting = $derived(island.state === 'waiting')
  const text = $derived(todayText(island))
  const hunts = $derived(huntsNow(island))
  const hunt = $derived(hunts.now && huntText(hunts.now, runs(island)))
  const title = $derived(island.titles.length ? titleOf(island.titles[island.titles.length - 1], island.seed).name : `${island.may_change ? 'Your' : `${person.name}’s`} ${island.year} island`)
</script>

<button type="button" data-part="island-card" class="card" onclick={onopen}>
  <span class="picture"><IslandScene plan={made} colour={visible(person.colour)} day={island.days.length - 1} still /></span>
  <span class="text">
    <strong>{title}</strong>
    {#if waiting}
      <span>It rises from the sea on 1 January</span>
      <small class="muted">{plural(daysUntil(island), 'day')} to go</small>
    {:else}
      <span>{text.title}</span>
      <small class="muted">{text.next}</small>
      {#if hunts.ready.length && island.may_change}<span class="hunt"><b>A treasure is waiting to be opened</b></span>
      {:else if hunt && !hunts.now?.done}<span class="hunt">Treasure hunt: {hunt.task.replace(/^\w/, (c) => c.toLowerCase())}<small class="muted">{hunt.so}</small></span>{/if}
    {/if}
  </span>
</button>

<style>
  button {
    display: grid;
    width: 100%;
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
    gap: 0.125rem;
    padding: 0.875rem 1.25rem 1.1rem;
    overflow-wrap: anywhere;
  }
  .hunt {
    display: grid;
    margin-top: 0.5rem;
    padding-top: 0.5rem;
    border-top: 1px solid var(--line);
  }
  strong {
    font-size: 1.125rem;
  }
  @media (hover: hover) {
    button:hover {
      background: var(--surface-2);
    }
  }
</style>
