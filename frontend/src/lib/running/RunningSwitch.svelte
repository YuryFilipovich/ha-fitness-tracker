<script lang="ts">
  import { api, explain } from '../api'
  import type { Person } from '../people'
  import Switch from '../Switch.svelte'

  let { person, onchange }: { person: Person; onchange: (p: Person) => void } = $props()

  let busy = $state(false)
  let error = $state('')

  async function set(running: boolean) {
    busy = true
    error = ''
    try {
      await api(`api/people/${person.id}/running`, { method: 'PUT', body: { running } })
      onchange({ ...person, running })
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }
</script>

<div data-part="running-switch" class="card">
  <Switch
    title="Running"
    about="Runs, races and pace, under Progress and on Today. Saved runs are kept when it is off."
    on={person.running}
    disabled={busy}
    onchange={set}
  />
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</div>
