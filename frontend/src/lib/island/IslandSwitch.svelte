<script lang="ts">
  import { api, explain } from '../api'
  import type { Person } from '../people'
  import Switch from '../Switch.svelte'

  let { person, may, onchange }: {
    person: Person
    /** False for a profile that belongs to another login. */
    may: boolean
    onchange: (p: Person) => void
  } = $props()

  let busy = $state(false)
  let error = $state('')

  async function set(on: boolean) {
    busy = true
    error = ''
    try {
      await api(`api/people/${person.id}/island`, { method: 'PUT', body: { on } })
      onchange({ ...person, island: on })
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }
</script>

<div data-part="island-switch" class="card">
  <Switch
    title="Island of the year"
    about={may
      ? 'An island that grows from 1 January with what you do. Switching it off loses nothing.'
      : `This profile belongs to another login, so only ${person.name} can change this.`}
    on={person.island}
    disabled={busy || !may}
    onchange={set}
  />
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</div>
