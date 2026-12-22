<script lang="ts">
  /** Small bars without an axis. The values are also written out nearby. */
  let { values, colour, label }: { values: number[]; colour: string; label: string } = $props()

  const highest = $derived(Math.max(...values, 0))
</script>

<span class="spark" role="img" aria-label={label}>
  {#each values as v, i}
    <i
      class={{ last: i === values.length - 1 }}
      style:height="{v > 0 ? Math.max(14, (v / highest) * 100) : 8}%"
      style:background={v > 0 ? colour : undefined}
    ></i>
  {/each}
</span>

<style>
  .spark {
    display: flex;
    align-items: end;
    gap: 2px;
    height: 100%;
  }
  i {
    flex: 1;
    max-width: 24px;
    border-radius: 3px 3px 0 0;
    background: var(--surface-2);
  }
  i:not(.last) {
    opacity: 0.55;
  }
</style>
