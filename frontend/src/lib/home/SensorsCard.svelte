<script lang="ts">
  import { api, explain } from '../api'
  import type { Person } from '../people'
  import { plural } from '../progress'
  import Switch from '../Switch.svelte'
  import type { SensorsSetting } from './home'

  let { person, sensors = $bindable() }: { person: Person; sensors: SensorsSetting } = $props()

  let busy = $state(false)
  let error = $state('')

  async function set(on: boolean) {
    busy = true
    error = ''
    try {
      sensors = await api<SensorsSetting>(`api/people/${person.id}/home/sensors`, { method: 'PUT', body: { on } })
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }
</script>

<div data-part="home-sensors" class="card">
  <Switch
    title="Sensors in Home Assistant"
    about="Use {person.name}’s day on dashboards and in automations, such as a lamp that turns green at the step target. Everyone who uses this Home Assistant can see them."
    on={sensors.on}
    disabled={busy}
    onchange={set}
  />
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if sensors.on}
    <details>
      <summary>{plural(sensors.list.length, 'sensor')}</summary>
      <ul aria-label="Sensors in Home Assistant">
        {#each sensors.list as s (s.entity_id)}
          <li>
            <span>{s.name}<small class="muted">{s.entity_id}</small></span>
            <strong>{s.state}</strong>
          </li>
        {/each}
      </ul>
      <small class="muted">
        Updated every minute. Search for these names when you add a card or an automation.
        {#if !person.step_goal || !person.step_sensor}Sensors for steps need a step goal and a steps sensor.{/if}
      </small>
    </details>
  {/if}
</div>

<style>
  summary {
    min-height: 44px;
    align-content: center;
    font-weight: 600;
    cursor: pointer;
  }
  .card {
    display: grid;
    gap: 1rem;
  }
  ul {
    display: grid;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.5rem 0;
    border-top: 1px solid var(--line);
  }
  li span {
    display: grid;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  strong {
    flex: none;
  }
</style>
