<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'

  /**
   * A window over the page: a sheet from below on a phone, centred on a PC. The title
   * stays in view while the rest scrolls, and so does an element with the class "foot".
   */
  let { title, wide = false, onclose, children }: {
    title: string
    /** More room on a PC, for what fits in two columns. */
    wide?: boolean
    onclose: () => void
    children: Snippet
  } = $props()

  // Opened while the tap is still being handled, so that iOS shows the number pad.
  const open = (node: HTMLDialogElement) => {
    const before = document.activeElement
    node.showModal()
    return () => {
      node.close()
      // The window is already off the page here, so the browser does not do this itself.
      // Safari ignores it until the page behind the window has been drawn as usable again.
      requestAnimationFrame(() => {
        if (document.activeElement === document.body && before instanceof HTMLElement) before.focus({ preventScroll: true })
      })
    }
  }
  const id = $props.id()
</script>

<dialog
  data-part="dialog"
  class={{ wide }}
  {@attach open}
  aria-labelledby={id}
  oncancel={(e) => {
    e.preventDefault()
    onclose()
  }}
>
  <header>
    <h2 {id}>{title}</h2>
    <button type="button" aria-label="Close" title="Close" onclick={onclose}><Icon name="close" /></button>
  </header>
  <div class="body">{@render children()}</div>
</dialog>

<style>
  dialog {
    --side: 1.25rem;
    --end: calc(1.25rem + env(safe-area-inset-bottom));
    width: min(100%, 520px);
    max-width: none;
    max-height: 94dvh;
    margin: auto auto 0;
    padding: 0;
    border: 0;
    border-radius: 24px 24px 0 0;
    background: var(--surface);
    color: var(--text);
    overflow: hidden;
  }
  dialog.wide {
    width: min(100%, 780px);
  }
  dialog::backdrop {
    background: rgb(0 0 0 / 0.6);
  }
  dialog[open] {
    display: flex;
    flex-direction: column;
    animation: rise 0.2s ease-out;
  }
  @keyframes rise {
    from {
      transform: translateY(24px);
      opacity: 0;
    }
  }
  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 1rem 0.875rem 0.75rem var(--side);
  }
  header button {
    flex: none;
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: var(--surface-2);
  }
  .body {
    /* Shadows and outlines at the edge of a field need a little room. */
    padding: 0.25rem var(--side) var(--end);
    overflow-y: auto;
    overscroll-behavior: contain;
    scrollbar-width: thin;
    scrollbar-color: var(--line) transparent;
  }
  .body:has(:global(.foot)) {
    padding-bottom: 0;
    scroll-padding-bottom: 7rem;
  }
  .body :global(.foot) {
    position: sticky;
    bottom: 0;
    z-index: 1;
    display: grid;
    gap: 0.5rem;
    margin: 0 calc(-1 * var(--side));
    padding: 0.75rem var(--side) var(--end);
    border-top: 1px solid var(--line);
    background: var(--surface);
  }
  h2 {
    font-size: 1.375rem;
  }
  @media (min-width: 720px) {
    dialog {
      margin: auto;
      border-radius: 24px;
      --side: 1.5rem;
    }
  }
</style>
