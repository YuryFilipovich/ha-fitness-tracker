<script lang="ts">
  import type { Snippet } from 'svelte'

  /** A window over the page: a sheet from below on a phone, centred on a PC. */
  let { title, onclose, children }: { title: string; onclose: () => void; children: Snippet } = $props()

  // Opened while the tap is still being handled, so that iOS shows the number pad.
  const open = (node: HTMLDialogElement) => {
    node.showModal()
    return () => node.close()
  }
  const id = $props.id()
</script>

<dialog
  data-part="dialog"
  {@attach open}
  aria-labelledby={id}
  oncancel={(e) => {
    e.preventDefault()
    onclose()
  }}
>
  <header>
    <h2 {id}>{title}</h2>
    <button type="button" class="btn" onclick={onclose}>Close</button>
  </header>
  {@render children()}
</dialog>

<style>
  dialog {
    width: min(100%, 520px);
    max-width: none;
    max-height: 94dvh;
    margin: auto auto 0;
    padding: 1.25rem 1.25rem calc(1.25rem + env(safe-area-inset-bottom));
    border: 0;
    border-radius: 24px 24px 0 0;
    background: var(--surface);
    color: var(--text);
    overflow-y: auto;
    overscroll-behavior: contain;
  }
  dialog::backdrop {
    background: rgb(0 0 0 / 0.6);
  }
  dialog[open] {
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
    margin-bottom: 1rem;
  }
  h2 {
    font-size: 1.375rem;
  }
  @media (min-width: 720px) {
    dialog {
      margin: auto;
      border-radius: 24px;
      padding: 1.5rem;
    }
  }
</style>
