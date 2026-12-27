<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import { measures, sameStorage, suggestRide, suggestTag, tags, type ListItem, type Tag, type Unit } from './log'

  let { personId, exercise, onsaved, onclose }: {
    personId: number
    /** The exercise to change, or nothing for a new one. */
    exercise?: ListItem
    /** Gets the person's whole list. */
    onsaved: (list: ListItem[]) => void
    onclose: () => void
  } = $props()

  const start = untrack(() => exercise)
  let form = $state({
    name: start?.name ?? '',
    unit: start?.unit ?? 'reps',
    count_name: start?.count_name ?? '',
    hint: start?.hint ?? '',
  })
  /** Follows the name and the measure of a new exercise until someone chooses. */
  let chosen = $state<Tag | undefined>(start?.tag)
  const tag = $derived(chosen ?? suggestTag(form.name, form))
  /** The same for cycling. */
  const isFar = (unit: Unit) => unit === 'kilometres' || unit === 'metres'
  let cycling = $state(start && isFar(start.unit) ? start.ride : undefined)
  const far = $derived(isFar(form.unit))
  const ride = $derived(far && (cycling ?? suggestRide(form.name)))
  let busy = $state(false)
  let problem = $state('')

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (busy) return
    busy = true
    try {
      onsaved(
        await api<ListItem[]>(`api/people/${personId}/exercises${start ? `/${start.id}` : ''}`, {
          method: start ? 'PUT' : 'POST',
          body: { ...form, tag, ride, shown: start?.shown ?? true },
        }),
      )
    } catch (err) {
      problem = explain(err)
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={start ? 'Edit exercise' : 'Your own exercise'} {onclose}>
  <form onsubmit={save}>
    <label>Name <input bind:value={form.name} required maxlength="40" autocomplete="off" /></label>
    <fieldset>
      <legend>Measured by</legend>
      {#each measures() as m (m.unit)}
        <label class="measure">
          <input type="radio" name="unit" value={m.unit} bind:group={form.unit} disabled={start?.used && !sameStorage(start.unit, m.unit)} />
          <span>{m.name}<small class="muted">{m.example}</small></span>
        </label>
      {/each}
      {#if start?.used}<p class="muted small">There are records already, so what they mean cannot change.</p>{/if}
    </fieldset>
    {#if form.unit === 'reps'}
      <label>
        What do you count?
        <input bind:value={form.count_name} maxlength="12" autocomplete="off" placeholder="Repetitions, or a word such as laps" />
      </label>
    {/if}
    <label>
      Type of exercise
      <select bind:value={() => tag, (t) => (chosen = t)}>
        {#each tags as t (t.id)}<option value={t.id}>{t.name}</option>{/each}
      </select>
      <small class="muted">
        {#if start?.used && tag !== start.tag}Treasure hunts go by the new type from next Monday.
        {:else}The treasure hunts of your island can ask for it.{chosen ? '' : ' This is a suggestion, so change it if it does not fit.'}{/if}
      </small>
    </label>
    {#if far}
      <label class="measure">
        <input type="checkbox" bind:checked={() => ride, (on) => (cycling = on)} />
        <span>Counts for journeys by bike<small class="muted">Indoors or outdoors{start?.used ? '. Rides already logged count too' : ''}</small></span>
      </label>
    {/if}
    <label>
      Hint while logging
      <input bind:value={form.hint} maxlength="100" autocomplete="off" placeholder="Optional, such as: count both sides" />
    </label>
    {#if start}<p class="muted small">A change here counts for everyone who uses this exercise.</p>{/if}
    {#if problem}<p class="error" role="alert">{problem}</p>{/if}
    <button class="btn primary" disabled={busy}>Save exercise</button>
  </form>
</Dialog>

<style>
  form {
    display: grid;
    gap: 1rem;
  }
  p {
    margin: 0;
  }
  label {
    display: grid;
    gap: 0.375rem;
    font-weight: 600;
    font-size: 0.9375rem;
  }
  fieldset {
    display: grid;
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend {
    padding: 0;
    font-weight: 600;
    font-size: 0.9375rem;
  }
  .measure {
    grid-template-columns: auto 1fr;
    align-items: center;
    gap: 0.75rem;
    min-height: 52px;
    border-bottom: 1px solid var(--line);
    cursor: pointer;
  }
  .measure input {
    width: 20px;
    min-height: 0;
    height: 20px;
    margin: 0;
    accent-color: var(--accent);
  }
  .measure:has(:disabled) {
    opacity: 0.45;
    cursor: default;
  }
  .measure span {
    display: grid;
  }
  small,
  .small {
    font-size: 0.875rem;
    font-weight: 400;
  }
</style>
