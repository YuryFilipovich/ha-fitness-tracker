<script lang="ts" generics="T extends string">
  /** Pages within a tab. On a narrow phone the row scrolls, with the open one in view. */
  let { label, tabs, open, needed, onopen }: {
    label: string
    tabs: readonly { id: T; name: string }[]
    open: T
    /** A page that own CSS must not make unreachable. */
    needed?: T
    onopen: (id: T) => void
  } = $props()

  let row: HTMLElement
  $effect(() => {
    void open
    const [chosen, box] = [row.querySelector('[aria-current]')?.getBoundingClientRect(), row.getBoundingClientRect()]
    if (chosen) row.scrollLeft += chosen.x + chosen.width / 2 - box.x - box.width / 2
  })
</script>

<nav data-part="tabs" aria-label={label} bind:this={row}>
  {#each tabs as t (t.id)}
    <button
      type="button"
      data-tab={t.id}
      data-needed={t.id === needed ? '' : undefined}
      aria-current={t.id === open ? 'page' : undefined}
      onclick={() => onopen(t.id)}>{t.name}</button
    >
  {/each}
</nav>

<style>
  nav {
    display: flex;
    gap: 2px;
    max-width: 100%;
    padding: 4px;
    border-radius: 14px;
    background: var(--surface);
    overflow-x: auto;
    scrollbar-width: none;
  }
  button {
    flex: 1 0 auto;
    min-height: 44px;
    padding: 0 0.4rem;
    border: 0;
    border-radius: 10px;
    background: none;
    color: var(--muted);
    font-size: 0.875rem;
  }
  button[aria-current] {
    background: var(--surface-2);
    color: var(--text);
    font-weight: 600;
  }
  button:focus-visible {
    outline-offset: -2px;
  }
  @media (min-width: 720px) {
    nav {
      justify-self: start;
    }
    button {
      padding: 0 1.25rem;
      font-size: 0.95rem;
    }
  }
</style>
