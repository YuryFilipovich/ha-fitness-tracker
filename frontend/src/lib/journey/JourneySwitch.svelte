<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import { typedNumber } from '../key'
  import type { Person } from '../people'
  import Switch from '../Switch.svelte'
  import { toField, toSaved, units } from '../units.svelte'
  import type { Journeys } from './journey'

  let { person, data, onchange }: { person: Person; data: Journeys; onchange: (d: Journeys) => void } = $props()

  let busy = $state(false)
  let error = $state('')
  const unit = $derived(units.distance === 'mi' ? 'in' : 'cm')
  const filled = () => (data.step.source === 'typed' ? toField(data.step.mm, unit, 'single', 1) : '')
  let field = $state(untrack(filled))
  // Follows the saved value, not every new answer, which would wipe out what is being typed.
  const kept = $derived(filled())
  $effect(() => {
    field = kept
  })
  const uid = $props.id()

  async function save(on: boolean, step_mm: number | null) {
    busy = true
    error = ''
    try {
      onchange(await api<Journeys>(`api/people/${person.id}/journeys`, { method: 'PUT', body: { on, step_mm } }))
    } catch (err) {
      error = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }
  const savedLength = () => (data.step.source === 'typed' ? data.step.mm : null)

  function typed() {
    if (field === filled()) return
    if (!field.trim()) return void save(data.on, null)
    const n = typedNumber(field)
    if (!n) error = 'Enter the length of a step as a number, or leave it empty.'
    else void save(data.on, toSaved(n, unit, 'single'))
  }
</script>

<div data-part="journey-switch" class="card">
  <Switch
    title="Virtual journeys"
    about={data.may_change
      ? 'Adds the Journey tab, where your distance moves you along a real route. To stop counting in a shared journey, leave it first.'
      : `This profile belongs to another login, so only ${person.name} can change this.`}
    on={data.on}
    disabled={busy || !data.may_change}
    onchange={(on) => save(on, savedLength())}
  />
  {#if data.on && data.may_change && (data.step.used || data.step.source === 'typed' || !person.distance_sensor)}
    <div class="step">
      <label for={uid}>Length of a step, {unit}</label>
      <input
        id={uid}
        inputmode="decimal"
        autocomplete="off"
        placeholder={toField(data.step.mm, unit, 'single', 1)}
        bind:value={field}
        disabled={busy}
        onchange={typed}
      />
      <small class="muted">
        Turns steps into a distance on days without one.
        {data.step.source === 'measured'
          ? 'Empty: worked out from your days that have both.'
          : 'Empty: worked out from your own days once seven have both, and a common length until then.'}
      </small>
    </div>
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</div>

<style>
  .card {
    display: grid;
    gap: 1rem;
  }
  .step {
    display: grid;
    grid-template-columns: 1fr 7rem;
    align-items: center;
    gap: 0.375rem 1rem;
  }
  label {
    font-weight: 600;
  }
  small {
    grid-column: 1 / -1;
  }
</style>
