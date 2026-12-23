<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import { newKey, typedNumber } from '../key'
  import { toField, toSaved, units } from '../units.svelte'
  import type { Race } from './running'

  let { personId, race, onsaved, ondelete, onclose }: {
    personId: number
    race?: Race
    onsaved: (text: string) => void
    ondelete: (race: Race) => void
    onclose: () => void
  } = $props()

  const presets = [
    { name: '5 km', metres: 5000 },
    { name: '10 km', metres: 10_000 },
    { name: 'Half marathon', metres: 21_098 },
    { name: 'Marathon', metres: 42_195 },
  ]

  const start = untrack(() => race)
  const key = newKey()
  const uid = $props.id()
  let name = $state(start?.name ?? '')
  let date = $state(start?.date ?? '')
  /** What the field was last filled with. Untouched, it stands for exactly these metres. */
  let filled = $state(untrack(() => fill(start?.distance_m ?? 21_098)))
  let distance = $state(untrack(() => filled.text))
  const metres = $derived(distance === filled.text ? filled.metres : toSaved(typedNumber(distance) ?? 0, units.distance))

  function fill(metres: number) {
    return { text: toField(metres, units.distance), metres }
  }
  let busy = $state(false)
  let problem = $state('')

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (busy) return
    if (!(metres > 0)) {
      problem = 'Enter the distance as a number.'
      return
    }
    busy = true
    problem = ''
    try {
      const body = { name, date, distance_m: metres }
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
      <label for="{uid}-km">Distance, {units.distance}</label>
      <div class="presets" role="group" aria-label="Common distances">
        {#each presets as p}
          <button
            type="button"
            class="btn"
            aria-pressed={metres === p.metres}
            onclick={() => {
              filled = fill(p.metres)
              distance = filled.text
            }}>{p.name}</button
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
