<script lang="ts">
  import { ownCss } from './own-css.svelte'
</script>

{#if ownCss.left}
  <div class="bar" role="group" aria-label="CSS on trial">
    <span>{ownCss.busy ? 'Saving…' : `Keep this look? It goes back in ${ownCss.left} s.`}</span>
    <button type="button" disabled={ownCss.busy} onclick={() => ownCss.undo()}>Undo</button>
    <button type="button" class="keep" disabled={ownCss.busy} onclick={() => ownCss.keep()}>Keep</button>
  </div>
{/if}

<style>
  .bar {
    position: fixed;
    right: 16px;
    /* Above the tab bar, which is at the top on a wide screen. */
    bottom: calc(72px + env(safe-area-inset-bottom));
    left: 16px;
    z-index: 11;
    display: flex;
    align-items: center;
    gap: 4px;
    max-width: 520px;
    margin: 0 auto;
    padding: 8px 8px 8px 16px;
    border-radius: 14px;
    background: var(--text);
    color: var(--bg);
  }
  span {
    flex: 1;
    font-variant-numeric: tabular-nums;
  }
  button {
    min-width: 68px;
    min-height: 44px;
    border: 0;
    border-radius: 10px;
    background: none;
    color: inherit;
    font-weight: 700;
  }
  button:disabled {
    opacity: 0.5;
  }
  .keep {
    background: var(--accent);
    color: var(--on-accent);
  }
  @media (min-width: 720px) {
    .bar {
      bottom: 24px;
    }
  }
</style>
