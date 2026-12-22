<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import type { Person } from '../people'
  import WeeklyCard from '../weekly/WeeklyCard.svelte'
  import type { Weekly } from '../weekly/weekly'
  import type { HomeSettings } from './home'
  import RemindersCard from './RemindersCard.svelte'
  import SensorsCard from './SensorsCard.svelte'

  // Mounted afresh for each person.
  let { person, weekly, onweekly }: { person: Person; weekly: Weekly; onweekly: (w: Weekly) => void } = $props()

  let home = $state<HomeSettings | null>(null)
  let error = $state('')

  api<HomeSettings>(`api/people/${untrack(() => person.id)}/home`).then(
    (got) => (home = got),
    (err) => (error = explain(err)),
  )
</script>

<h2 class="next">Weekly summary</h2>
<WeeklyCard {person} {weekly} mayChange={home?.may_change ?? true} onchange={onweekly} />

<h2 class="next">Home Assistant</h2>
{#if error}
  <p class="error" role="alert">{error}</p>
{:else if !home}
  <p class="muted">Loading…</p>
{:else if !home.sensors || !home.reminders}
  <p data-part="reminders" class="card muted">
    Sensors and reminders belong to another login here, so only {person.name} can see and change them.
  </p>
{:else}
  <SensorsCard {person} bind:sensors={home.sensors} />
  <RemindersCard {person} saved={home.reminders} phones={home.phones ?? []} phonesError={home.phones_error} weekly={weekly.on} />
{/if}

<style>
  .next {
    margin-top: 1rem;
  }
</style>
