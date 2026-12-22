<script lang="ts">
  import { api, explain } from '../api'
  import type { Person } from '../people'
  import type { Household } from './household'

  let { person, household, onchange }: { person: Person; household: Household; onchange: (h: Household) => void } =
    $props()

  let busy = $state(false)
  let error = $state('')

  async function set(joined: boolean) {
    busy = true
    error = ''
    try {
      onchange(await api<Household>(`api/people/${person.id}/household`, { method: 'PUT', body: { joined } }))
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }
</script>

<div data-part="household" class="card">
  <label>
    <span>
      <strong>Compare {person.name} with the household</strong>
      <small class="muted">
        {household.may_change
          ? 'Off until you turn it on. Only people who turned it on see each other here, and each challenge asks first.'
          : `This profile belongs to another login, so only ${person.name} can change this.`}
      </small>
    </span>
    <input
      type="checkbox"
      role="switch"
      checked={household.joined}
      disabled={busy || !household.may_change}
      onchange={(e) => {
        const wanted = e.currentTarget.checked
        e.currentTarget.checked = household.joined
        void set(wanted)
      }}
    />
  </label>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</div>

<style>
  label {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    cursor: pointer;
  }
  span {
    display: grid;
    gap: 0.25rem;
  }
  input {
    flex: none;
    appearance: none;
    position: relative;
    width: 56px;
    height: 32px;
    margin: 0;
    border-radius: 16px;
    background: var(--muted);
    cursor: pointer;
    transition: background 0.15s;
  }
  input::before {
    content: '';
    position: absolute;
    top: 4px;
    left: 4px;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background: var(--surface);
    transition: translate 0.15s;
  }
  input:checked {
    background: var(--accent);
  }
  input:checked::before {
    translate: 24px 0;
  }
  input:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
