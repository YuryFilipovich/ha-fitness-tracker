<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import DaySwitch from '../exercises/DaySwitch.svelte'
  import { toField } from '../units.svelte'
  import { fromField, kinds as measured, type Body, type Entry, type Measure } from './body'

  let { path, body, date, offered = {}, onsaved, onclose }: {
    path: string
    body: Body
    /** The day it opens on. */
    date: string
    /** Sensor readings without a date, filled in where the day has no value yet. */
    offered?: Partial<Record<Measure, number>>
    /** Gets the new state, and the entry as it was, for undoing. */
    onsaved: (next: Body, before: Entry, deleted: boolean) => void
    onclose: () => void
  } = $props()

  const kinds = $derived(measured())
  let day = $state(untrack(() => date))
  let fields = $state<string[]>([])
  let busy = $state(false)
  let problem = $state('')
  const uid = $props.id()

  const entry = $derived(body.entries.find((e) => e.date === day) ?? { date: day, weight_g: null, fat_permille: null, waist_mm: null, weight_auto: false, fat_auto: false })
  const exists = $derived(kinds.some((k) => entry[k.id] !== null))
  const read = $derived([...(entry.weight_auto ? ['Weight'] : []), ...(entry.fat_auto ? ['body fat'] : [])])
  // The last values help to spot a slip of the finger.
  const last = $derived(kinds.map((k) => body.entries.findLast((e) => e.date < day && e[k.id] !== null)?.[k.id]))

  const fill = () => kinds.map((k) => (entry[k.id] === null ? '' : toField(entry[k.id]!, k.unit, 'single')))
  const offer = () => fill().map((text, i) => text || (offered[kinds[i].id] ? toField(offered[kinds[i].id]!, kinds[i].unit, 'single') : ''))
  fields = untrack(offer)
  /** As filled in. What nobody changed is kept as saved, also if it was typed in another unit. */
  let filled = untrack(fill)

  function move(to: string) {
    day = to
    fields = offer()
    filled = fill()
    problem = ''
  }

  /** Sends only what changed, so that it never undoes what a sensor gave in the meantime. */
  async function put(values: Partial<Record<Measure, number | null>>, deleted: boolean) {
    busy = true
    problem = ''
    const before = { ...entry }
    try {
      const next = await api<Body>(`${path}/${day}`, { method: 'PUT', body: values })
      onsaved(next, before, deleted)
    } catch (err) {
      problem = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }

  function save(e: SubmitEvent) {
    e.preventDefault()
    if (busy) return
    const values = kinds.map((k, i) => (fields[i] === filled[i] ? entry[k.id] : fromField(fields[i], k)))
    const wrong = values.find((v) => typeof v === 'string')
    if (wrong) problem = String(wrong)
    else if (values.every((v) => v === null)) problem = 'Enter at least one of the three.'
    else void put(Object.fromEntries(kinds.flatMap((k, i) => (values[i] === entry[k.id] ? [] : [[k.id, values[i]]]))), false)
  }
</script>

<Dialog title={exists ? 'Edit measurements' : 'Add measurements'} {onclose}>
  <form onsubmit={save}>
    <div class="days"><DaySwitch date={day} today={body.today} disabled={busy} onchange={move} /></div>
    <div class="fields">
      {#each kinds as k, i (k.id)}
        <div>
          <label for="{uid}-{k.id}">{k.name}, {k.unit}</label>
          <!-- svelte-ignore a11y_autofocus -->
          <input
            id="{uid}-{k.id}"
            inputmode="decimal"
            autocomplete="off"
            autofocus={i === 0}
            placeholder={last[i] ? toField(last[i], k.unit, 'single') : ''}
            bind:value={fields[i]}
            onfocus={(e) => e.currentTarget.select()}
          />
        </div>
      {/each}
    </div>
    <p class="muted small">One of the three is enough. For a steady trend, measure at the same time of day.</p>
    {#if Object.keys(offered).length}<p class="muted small">Filled in from your sensors, which do not say when you measured. Choose the day above.</p>{/if}
    {#if read.length}<p class="muted small">{read.join(' and ').replace(/^b/, 'B')} came from {read.length > 1 ? 'sensors' : 'a sensor'}. What you type here replaces it.</p>{/if}
    {#if problem}<p class="error" role="alert">{problem}</p>{/if}
    <button class="btn primary" disabled={busy}>{busy ? 'Saving…' : 'Save'}</button>
    {#if exists}<button type="button" class="btn danger" disabled={busy} onclick={() => put({ weight_g: null, fat_permille: null, waist_mm: null }, true)}>Delete this day</button>{/if}
  </form>
</Dialog>

<style>
  form {
    display: grid;
    gap: 1rem;
  }
  .days {
    border-radius: 14px;
    box-shadow: inset 0 0 0 1px var(--line);
  }
  .fields {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem;
  }
  label {
    display: block;
    margin-bottom: 0.375rem;
    font-size: 0.9375rem;
    font-weight: 600;
  }
  input {
    height: 68px;
    padding: 0;
    border-radius: 14px;
    font-size: 2.25rem;
    font-weight: 700;
    letter-spacing: -0.02em;
    text-align: center;
  }
  input::placeholder {
    color: var(--muted);
    opacity: 0.45;
  }
  .small {
    font-size: 0.875rem;
  }
  .danger {
    color: var(--danger);
  }
</style>
