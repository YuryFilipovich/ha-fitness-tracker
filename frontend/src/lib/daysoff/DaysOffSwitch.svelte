<script lang="ts">
  import { api, explain } from '../api'
  import type { Person } from '../people'
  import Switch from '../Switch.svelte'

  let { person, onchange }: { person: Person; onchange: (p: Person) => void } = $props()

  let busy = $state(false)
  let error = $state('')

  async function set(days_off: boolean) {
    busy = true
    error = ''
    try {
      await api(`api/people/${person.id}/days-off-shown`, { method: 'PUT', body: { days_off } })
      onchange({ ...person, days_off })
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }
</script>

<div data-part="days-off-switch" class="card">
  <Switch
    title="Rest, sick and holiday days for {person.name}"
    about="A button under your streak marks days that pause it. When it is off, marked days are kept and still pause your streaks."
    on={person.days_off}
    disabled={busy}
    onchange={set}
  />
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</div>
