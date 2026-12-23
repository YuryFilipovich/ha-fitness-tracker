<script lang="ts" generics="T extends string">
  /** A few options side by side, of which one is chosen. */
  let { label, options, chosen, onchoose }: {
    label: string
    options: readonly { id: T; name: string }[]
    chosen: T
    onchoose: (id: T) => void
  } = $props()
</script>

<div role="group" aria-label={label}>
  {#each options as o (o.id)}
    <button type="button" aria-pressed={o.id === chosen} onclick={() => onchoose(o.id)}>{o.name}</button>
  {/each}
</div>

<style>
  div {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: minmax(0, 1fr);
    gap: 4px;
    padding: 4px;
    border-radius: 14px;
    background: var(--bg);
  }
  button {
    min-height: 44px;
    padding: 0.25rem 0.5rem;
    border: 0;
    border-radius: 10px;
    background: none;
    color: var(--muted);
  }
  button[aria-pressed='true'] {
    background: var(--surface-2);
    color: var(--text);
    font-weight: 600;
  }
</style>
