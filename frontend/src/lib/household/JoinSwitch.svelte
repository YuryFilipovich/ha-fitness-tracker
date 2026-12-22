<script lang="ts">
  import { api, explain } from '../api'
  import type { Person } from '../people'
  import Switch from '../Switch.svelte'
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
  <Switch
    title="Compare {person.name} with the household"
    about={household.may_change
      ? 'Off until you turn it on. Only people who turned it on see each other here, and each challenge asks first.'
      : `This profile belongs to another login, so only ${person.name} can change this.`}
    on={household.joined}
    disabled={busy || !household.may_change}
    onchange={set}
  />
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</div>
