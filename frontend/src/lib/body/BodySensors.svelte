<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import type { Sensor } from '../people'
  import SensorField from '../SensorField.svelte'
  import type { Body } from './body'

  let { path, chosen, onsaved }: { path: string; chosen: Body['sensors']; onsaved: (next: Body) => void } = $props()

  let weight = $state(untrack(() => chosen.weight))
  let fat = $state(untrack(() => chosen.fat))
  let sensors = $state.raw<Sensor[]>([])
  let listNote = $state('')
  let error = $state('')
  let busy = $state(false)
  const changed = $derived(weight !== chosen.weight || fat !== chosen.fat)

  api<Sensor[]>('api/sensors').then(
    (list) => (sensors = list),
    (err) => (listNote = explain(err)),
  )

  /** What the chosen sensor says now, or why it cannot be used. */
  function check(kind: 'weight' | 'fat', id: string): { text: string; bad?: boolean } {
    const s = sensors.find((s) => s.entity_id === id)
    if (!s) {
      const unknown = sensors.length > 0 && id.startsWith('sensor.') && id.length > 7
      return { text: unknown ? 'Home Assistant has no sensor with this name.' : '', bad: true }
    }
    if (s[kind]) return { text: `Now: ${s.state} ${s.unit}` }
    const unit = s.unit ? `the unit “${s.unit}”` : 'no unit'
    return { text: `This sensor has ${unit}, so it cannot be saved. It needs ${kind === 'fat' ? '%' : 'kg, g, lb or st'}.`, bad: true }
  }

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (busy) return
    busy = true
    error = ''
    try {
      onsaved(await api<Body>(`${path}/sensors`, { method: 'PUT', body: { weight, fat } }))
    } catch (err) {
      error = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }
</script>

<form data-part="body-sensors" onsubmit={save}>
  <SensorField label="Weight sensor (optional)" value={weight} {sensors} note={check('weight', weight)} onchange={(v) => (weight = v)} />
  <SensorField label="Body fat sensor (optional)" value={fat} {sensors} note={check('fat', fat)} onchange={(v) => (fat = v)} />
  <small class="muted">
    {listNote || 'They usually come from the Home Assistant app on the phone. What you type yourself is never replaced. An iPhone does not tell when you stepped on the scale, so Progress asks you which day its first value belongs to. New values are saved for the day they arrive.'}
  </small>
  {#if chosen.weight || chosen.fat || weight || fat}
    <small class="muted">The sensors themselves are not private: others in your home may be able to see them in Home Assistant.</small>
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <button class={['btn', { primary: changed }]} disabled={busy || !changed}>{busy ? 'Saving…' : changed || !(weight || fat) ? 'Save sensors' : 'Sensors saved'}</button>
</form>

<style>
  form {
    display: grid;
    gap: 0.75rem;
  }
</style>
