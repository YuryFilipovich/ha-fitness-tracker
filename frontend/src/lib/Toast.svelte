<script module lang="ts">
  export type Message = { text: string; undo?: () => Promise<void> }
</script>

<script lang="ts">
  import { explain } from './api'

  /** A message at the bottom that goes away by itself, with an optional Undo. */
  let { message = $bindable() }: { message: Message | null } = $props()
  let busy = $state(false)

  $effect(() => {
    if (!message || busy) return
    const timer = setTimeout(() => (message = null), message.undo ? 10_000 : 4_000)
    return () => clearTimeout(timer)
  })

  async function undo() {
    const step = message?.undo
    if (!step || busy) return
    busy = true
    try {
      await step()
      message = { text: 'Undone' }
    } catch (err) {
      message = { text: `Not undone. ${explain(err)}`, undo: step }
    } finally {
      busy = false
    }
  }
</script>

{#if message}
  <div data-part="message" class="toast" role="status">
    <span>{message.text}</span>
    {#if message.undo}<button type="button" disabled={busy} onclick={undo}>Undo</button>{/if}
  </div>
{/if}

<style>
  .toast {
    position: fixed;
    right: 16px;
    /* Above the tab bar, which is at the top on a wide screen. */
    bottom: calc(72px + env(safe-area-inset-bottom));
    left: 16px;
    z-index: 10;
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 52px;
    max-width: 480px;
    margin: 0 auto;
    padding: 0 8px 0 16px;
    border-radius: 14px;
    background: var(--text);
    color: var(--bg);
  }
  @media (min-width: 720px) {
    .toast {
      bottom: 24px;
    }
  }
  button {
    min-width: 72px;
    min-height: 44px;
    border: 0;
    background: none;
    color: inherit;
    font-weight: 700;
    text-decoration: underline;
  }
</style>
