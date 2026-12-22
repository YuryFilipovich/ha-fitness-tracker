<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from './api'
  import type { Person, Sensor } from './people'

  let {
    person,
    suggestedName = '',
    onsaved,
    oncancel,
  }: {
    person?: Person
    suggestedName?: string
    onsaved: (p: Person) => void
    oncancel?: () => void
  } = $props()

  const uid = $props.id()
  const start = untrack(() => person)
  let name = $state(start?.name ?? untrack(() => suggestedName))
  let colour = $state(start?.colour ?? '#ff7a1a')
  let stepSensor = $state(start?.step_sensor ?? '')
  let distanceSensor = $state(start?.distance_sensor ?? '')
  let sleepSensor = $state(start?.sleep_sensor ?? '')
  let goal = $state(start?.step_goal ? String(start.step_goal) : '')

  let sensors = $state<Sensor[]>([])
  let sensorNote = $state('')
  let error = $state('')
  let saving = $state(false)

  api<Sensor[]>('api/sensors').then(
    (list) => (sensors = list),
    (err) => (sensorNote = explain(err)),
  )

  function reading(id: string): string {
    const s = sensors.find((s) => s.entity_id === id)
    return s ? `Now: ${s.state} ${s.unit}` : ''
  }

  async function save(e: SubmitEvent) {
    e.preventDefault()
    error = ''
    // People paste goals such as "5 000 000" or "5,000,000".
    const digits = goal.replace(/[\s.,]/g, '')
    if (digits && !/^\d+$/.test(digits)) {
      error = 'Enter the step goal as a whole number, or leave it empty.'
      return
    }
    saving = true
    try {
      const saved = await api<Person>(person ? `api/people/${person.id}` : 'api/people', {
        method: person ? 'PUT' : 'POST',
        body: {
          name,
          colour,
          step_sensor: stepSensor,
          distance_sensor: distanceSensor,
          sleep_sensor: sleepSensor,
          step_goal: digits ? Number(digits) : null,
        },
      })
      onsaved(saved)
    } catch (err) {
      error = explain(err)
    } finally {
      saving = false
    }
  }
</script>

{#snippet sensorField(label: string, id: string, value: string, set: (v: string) => void)}
  <div class="field">
    <label for={id}>{label}</label>
    <input
      {id}
      {value}
      oninput={(e) => set(e.currentTarget.value.trim())}
      list="{uid}-sensors"
      placeholder="sensor."
      autocapitalize="none"
      autocomplete="off"
      autocorrect="off"
      spellcheck="false"
    />
    {#if reading(value)}<small class="muted">{reading(value)}</small>{/if}
  </div>
{/snippet}

<form class="card" onsubmit={save}>
  <h2>{person ? `Edit ${person.name}` : 'Add a person'}</h2>

  <div class="row">
    <div class="field grow">
      <label for="{uid}-name">Name</label>
      <input id="{uid}-name" bind:value={name} required maxlength="40" autocomplete="off" />
    </div>
    <div class="field">
      <label for="{uid}-colour">Colour</label>
      <input id="{uid}-colour" type="color" bind:value={colour} />
    </div>
  </div>

  <div class="field">
    <label for="{uid}-goal">Step goal for {person?.goal_year ?? 'the year'} (optional)</label>
    <input id="{uid}-goal" bind:value={goal} inputmode="numeric" autocomplete="off" placeholder="No goal" />
  </div>

  {@render sensorField('Steps sensor', `${uid}-steps`, stepSensor, (v) => (stepSensor = v))}
  {@render sensorField('Distance sensor', `${uid}-distance`, distanceSensor, (v) => (distanceSensor = v))}
  {@render sensorField('Sleep sensor', `${uid}-sleep`, sleepSensor, (v) => (sleepSensor = v))}
  <datalist id="{uid}-sensors">
    {#each sensors as s (s.entity_id)}
      <option value={s.entity_id}>{s.name}</option>
    {/each}
  </datalist>
  <small class="muted">
    {sensorNote || 'Sensors are optional. They come from the Home Assistant app on the iPhone.'}
  </small>

  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <div class="row">
    {#if oncancel}<button type="button" class="btn" onclick={oncancel}>Cancel</button>{/if}
    <button class="btn primary grow" disabled={saving}>{saving ? 'Saving…' : 'Save person'}</button>
  </div>
</form>

<style>
  form {
    display: grid;
    gap: 1rem;
  }
  .row {
    display: flex;
    gap: 0.75rem;
  }
  .grow {
    flex: 1;
  }
  .field {
    display: grid;
    gap: 0.375rem;
    min-width: 0;
  }
  label {
    font-size: 0.9375rem;
    font-weight: 600;
  }
  input[type='color'] {
    width: 64px;
    height: 48px;
    padding: 4px;
    background: var(--bg);
    border: 1px solid var(--line);
    border-radius: 10px;
  }
</style>
