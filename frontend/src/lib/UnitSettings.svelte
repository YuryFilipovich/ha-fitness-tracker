<script lang="ts">
  import { api, explain } from './api'
  import type { Person } from './people'

  /** `owner` is whoever uses this login or phone. The units follow them to every profile they look at. */
  let { owner, onchange }: { owner: Person; onchange: (p: Person) => void } = $props()

  let busy = $state(false)
  let error = $state('')
  const uid = $props.id()

  const choices = [
    { key: 'distance_unit', name: 'Distance', options: [['km', 'Kilometres'], ['mi', 'Miles']] },
    { key: 'weight_unit', name: 'Weight', options: [['kg', 'Kilograms'], ['lb', 'Pounds']] },
  ] as const

  async function set(change: Partial<Pick<Person, 'distance_unit' | 'weight_unit'>>) {
    const { distance_unit, weight_unit } = { ...owner, ...change }
    busy = true
    error = ''
    try {
      await api(`api/people/${owner.id}/units`, { method: 'PUT', body: { distance_unit, weight_unit } })
      onchange({ ...owner, distance_unit, weight_unit })
    } catch (err) {
      error = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }
</script>

<div data-part="units" class="card">
  {#each choices as c (c.key)}
    <div class="line">
      <strong id="{uid}-{c.key}">{c.name}</strong>
      <div class="choice" role="group" aria-labelledby="{uid}-{c.key}">
        {#each c.options as [value, name]}
          <button type="button" aria-pressed={owner[c.key] === value} disabled={busy} onclick={() => owner[c.key] !== value && set({ [c.key]: value })}>
            {name}
          </button>
        {/each}
      </div>
    </div>
  {/each}
  <p class="muted small">
    For <strong>{owner.name}</strong> on every device, and for nobody else. Saved records stay as they are, so you can switch back at any time.
    With pounds, the waist is in inches.
  </p>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</div>

<style>
  .card {
    display: grid;
    gap: 0.75rem;
  }
  .line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem 1rem;
  }
  .choice {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 4px;
    padding: 4px;
    width: min(100%, 280px);
    border-radius: 14px;
    background: var(--bg);
  }
  .choice button {
    min-height: 44px;
    padding: 0 0.75rem;
    border: 0;
    border-radius: 10px;
    background: none;
    font-weight: 600;
    cursor: pointer;
  }
  .choice button[aria-pressed='true'] {
    background: var(--surface-2);
  }
  .small {
    font-size: 0.875rem;
  }
</style>
