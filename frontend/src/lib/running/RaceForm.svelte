<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import { newKey, typedNumber } from '../key'
  import type { Race } from './running'

  let { personId, race, onsaved, ondelete, onclose }: {
    personId: number
    race?: Race
    onsaved: (text: string) => void
    ondelete: (race: Race) => void
    onclose: () => void
  } = $props()

  const presets = [
    { name: '5 km', km: '5' },
    { name: '10 km', km: '10' },
    { name: 'Half marathon', km: '21.0975' },
    { name: 'Marathon', km: '42.195' },
  ]
  const metresOf = (km: string) => Math.round((typedNumber(km) ?? 0) * 1000)

  const start = untrack(() => race)
  const key = newKey()
  const uid = $props.id()
  let name = $state(start?.name ?? '')
  let date = $state(start?.date ?? '')
  let distance = $state(start ? String(start.distance_m / 1000) : '21.0975')
  let busy = $state(false)
  let problem = $state('')

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (busy) return
    if (!(metresOf(distance) > 0)) {
      problem = 'Enter the distance as a number.'
      return
    }
    busy = true
    problem = ''
    try {
      const body = { name, date, distance_m: metresOf(distance) }
      await api(`api/people/${personId}/races${start ? `/${start.id}` : ''}`, {
        method: start ? 'PUT' : 'POST',
        body: start ? body : { key, ...body },
      })
      onsaved(`${name.trim()} saved`)
    } catch (err) {
      problem = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={race ? 'Edit race' : 'Add a race'} {onclose}>
  <form onsubmit={save}>
    <label>Name <input bind:value={name} required maxlength="80" autocomplete="off" /></label>
    <label>Date <input type="date" bind:value={date} required /></label>
    <div class="field">
      <label for="{uid}-km">Distance, km</label>
      <div class="presets" role="group" aria-label="Common distances">
        {#each presets as p}
          <button
            type="button"
            class="btn"
            aria-pressed={metresOf(distance) === metresOf(p.km)}
            onclick={() => (distance = p.km)}>{p.name}</button
          >
        {/each}
      </div>
      <input id="{uid}-km" inputmode="decimal" autocomplete="off" bind:value={distance} required />
    </div>
    {#if problem}<p class="error" role="alert">{problem}</p>{/if}
    <button class="btn primary" disabled={busy}>{busy ? 'Saving…' : 'Save race'}</button>
    {#if race}
      <button type="button" class="btn danger" disabled={busy} onclick={() => ondelete(race)}>Delete</button>
    {/if}
  </form>
</Dialog>

<style>
  form,
  .field {
    display: grid;
    gap: 1rem;
  }
  .field {
    gap: 0.5rem;
  }
  label {
    display: grid;
    gap: 0.375rem;
    font-size: 0.9375rem;
    font-weight: 600;
  }
  .presets {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.5rem;
  }
  .presets .btn {
    border: 2px solid transparent;
  }
  .presets .btn[aria-pressed='true'] {
    border-color: var(--run);
  }
  .danger {
    color: var(--danger);
  }
</style>
