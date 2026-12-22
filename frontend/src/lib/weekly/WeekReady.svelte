<script lang="ts">
  import { addDays } from '../exercises/log'
  import Icon from '../Icon.svelte'
  import { shortDate } from '../progress'
  import type { Weekly } from './weekly'

  let { weekly, onopen }: { weekly: Weekly; onopen: () => void } = $props()
</script>

<button type="button" data-part="week-ready" onclick={onopen}>
  <span>
    <strong>Your week is ready</strong>
    <small>{shortDate(weekly.ready)} – {shortDate(addDays(weekly.ready, 6))}</small>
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
