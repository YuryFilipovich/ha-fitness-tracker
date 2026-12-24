<script lang="ts">
  import { rarities, rarityOf } from './island'

  /** How rare a find is, with a dot for each star. */
  let { stars }: { stars: number } = $props()

  const level = $derived(rarityOf(stars))
  const from = $derived(rarities[level - 1].stars)
  /** The stars of this size and those that lead to the next. */
  const steps = $derived(rarities[level] ? rarities[level].stars - from : 0)
</script>

<span class={['rarity', `r${level}`]}>
  <span class="name">{rarities[level - 1].name}</span>
  {#if steps}<span class="dots" role="img" aria-label="{stars - from} of {steps} stars for {rarities[level].name.toLowerCase()}">{#each { length: steps } as _, i}<i class={{ on: i < stars - from }}></i>{/each}</span>{/if}
</span>

<style>
  .rarity {
    --rare: #7d8794;
    display: inline-flex;
    align-items: center;
    gap: 0.375rem;
  }
  .r2 {
    --rare: #1f7ae0;
  }
  .r3 {
    --rare: #8f4be0;
  }
  .r4 {
    --rare: #ffc933;
  }
  .name {
    padding: 0.0625rem 0.5rem;
    border-radius: 99px;
    background: color-mix(in srgb, var(--rare) 22%, var(--surface));
    font-size: 0.75rem;
    font-weight: 600;
  }
  .r4 .name {
    background: var(--rare);
    color: #3a2b45;
  }
  .dots {
    display: inline-flex;
    gap: 3px;
  }
  i {
    width: 7px;
    height: 7px;
    border: 1.5px solid var(--rare);
    border-radius: 50%;
  }
  .on {
    background: var(--rare);
  }
</style>
