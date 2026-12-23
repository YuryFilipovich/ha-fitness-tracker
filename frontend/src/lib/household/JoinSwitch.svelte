<script lang="ts">
  import { api } from '../api'
  import type { Person } from '../people'
  import SettingSwitch from '../SettingSwitch.svelte'
  import type { Household } from './household'

  let { person, household, onchange }: { person: Person; household: Household; onchange: (h: Household) => void } =
    $props()
</script>

<SettingSwitch
  part="household"
  title="Compare with the household"
  about={household.may_change
    ? 'Adds the Together tab, with challenges. Only people who turned it on see each other.'
    : `This profile belongs to another login, so only ${person.name} can change this.`}
  on={household.joined}
  disabled={!household.may_change}
  save={async (joined) => onchange(await api<Household>(`api/people/${person.id}/household`, { method: 'PUT', body: { joined } }))}
/>
