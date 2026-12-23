<script lang="ts">
  import Icon from './Icon.svelte'

  /** Something new to look at, at the top of Today. */
  let { part, title, about, onopen }: { part: string; title: string; about: string; onopen: () => void } = $props()
</script>

<button type="button" data-part={part} onclick={onopen}>
  <span>
    <strong>{title}</strong>
    <small>{about}</small>
  </span>
  <Icon name="right" />
</button>

<style>
  button {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    min-height: 64px;
    padding: 0.75rem 1.25rem;
    border: 0;
    border-radius: var(--radius);
    background: var(--accent);
    color: var(--on-accent);
    text-align: start;
  }
  span {
    display: grid;
  }
  strong {
    font-size: 1.125rem;
  }
</style>
