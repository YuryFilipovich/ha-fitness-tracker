<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import DaySwitch from '../exercises/DaySwitch.svelte'
  import { newKey, typedNumber } from '../key'
  import { distance as distanceText, toField, toSaved, units } from '../units.svelte'
  import { clockTime, paceOf, type Run } from './running'

  let { personId, today, date, run, onsaved, ondelete, onclose }: {
    personId: number
    today: string
    /** The day a new run starts on. */
    date?: string
    /** The run to change, or nothing for a new one. */
    run?: Run
    onsaved: (text: string) => void
    ondelete?: (run: Run) => void
    onclose: () => void
  } = $props()

  const start = untrack(() => run)
  const key = newKey()
  const uid = $props.id()
  const two = (n: number) => String(n).padStart(2, '0')
  let day = $state(untrack(() => run?.date ?? date ?? today))
  const filled = start ? toField(start.distance_m, units.distance) : ''
  let distance = $state(filled)
  let h = $state(start && start.seconds >= 3600 ? String(Math.floor(start.seconds / 3600)) : '')
  let m = $state(start ? String(Math.floor((start.seconds % 3600) / 60)) : '')
  let s = $state(start ? two(start.seconds % 60) : '')
  let pulse = $state(start?.pulse ? String(start.pulse) : '')
  let note = $state(start?.note ?? '')
  let busy = $state(false)
  let problem = $state('')

  // An untouched field keeps its metres, also if they were typed in the other unit.
  const metres = $derived(start && distance === filled ? start.distance_m : toSaved(typedNumber(distance) ?? 0, units.distance))
  const seconds = $derived((typedNumber(h) ?? 0) * 3600 + (typedNumber(m) ?? 0) * 60 + (typedNumber(s) ?? 0))
  const valid = $derived(metres > 0 && seconds > 0 && Number.isInteger(seconds))
  const pace = $derived(valid ? paceOf({ distance_m: metres, seconds }) : 0)

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (busy) return
    const beats = typedNumber(pulse)
    problem = !valid
      ? 'Enter the distance and the time as numbers.'
      : Number.isNaN(beats) || !Number.isInteger(beats ?? 0)
        ? 'Enter the pulse as a whole number, or leave it empty.'
        : ''
    if (problem) return
    busy = true
    try {
      const body = { date: day, distance_m: metres, seconds, pulse: beats, note }
      await api(`api/people/${personId}/runs${start ? `/${start.id}` : ''}`, {
        method: start ? 'PUT' : 'POST',
        body: start ? body : { key, ...body },
      })
      onsaved(`${distanceText(metres, 3)} saved`)
    } catch (err) {
      problem = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={run ? 'Edit run' : 'Log a run'} {onclose}>
  <form onsubmit={save}>
    <div class="days"><DaySwitch date={day} {today} disabled={busy} onchange={(d) => (day = d)} /></div>

    <div class="field">
      <label for="{uid}-km">Distance, {units.distance}</label>
      <!-- svelte-ignore a11y_autofocus -->
      <input
        id="{uid}-km"
        class="big"
        inputmode="decimal"
        autocomplete="off"
        placeholder="0.0"
        autofocus
        bind:value={distance}
        onfocus={(e) => e.currentTarget.select()}
      />
    </div>

    <fieldset>
      <legend>Time</legend>
      <div class="time">
        {#each [['Hours', 'h'], ['Minutes', 'min'], ['Seconds', 's']] as [name, unit], i}
          <label>
            <input
              class="big"
              inputmode="numeric"
              autocomplete="off"
              aria-label={name}
              placeholder={i ? '00' : '0'}
              maxlength="3"
              bind:value={() => [h, m, s][i], (v) => (i === 0 ? (h = v) : i === 1 ? (m = v) : (s = v))}
              onfocus={(e) => e.currentTarget.select()}
            />
            <span class="muted" aria-hidden="true">{unit}</span>
          </label>
        {/each}
      </div>
    </fieldset>

    <output class={['pace', { muted: !valid }]}>
      {valid ? `${clockTime(pace)} per ${units.distance} · ${(3600 / pace).toFixed(1)} ${units.distance === 'mi' ? 'mph' : 'km/h'}` : 'The pace appears here.'}
    </output>

    <div class="extra">
      <div class="field">
        <label for="{uid}-pulse">Average pulse</label>
        <input id="{uid}-pulse" inputmode="numeric" autocomplete="off" placeholder="Optional" bind:value={pulse} />
      </div>
      <div class="field">
        <label for="{uid}-note">Note</label>
        <input id="{uid}-note" maxlength="500" autocomplete="off" placeholder="Optional" bind:value={note} />
      </div>
    </div>

    {#if problem}<p class="error" role="alert">{problem}</p>{/if}
    <button class="btn primary" disabled={busy || !valid}>{busy ? 'Saving…' : 'Save run'}</button>
    {#if run && ondelete}
      <button type="button" class="btn danger" disabled={busy} onclick={() => ondelete(run)}>Delete</button>
    {/if}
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
  .field {
    display: grid;
    gap: 0.375rem;
    min-width: 0;
  }
  .field > label,
  legend {
    padding: 0;
    font-size: 0.9375rem;
    font-weight: 600;
  }
  fieldset {
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  input.big {
    height: 68px;
    padding: 0;
    border-radius: 14px;
    font-size: 2.25rem;
    font-weight: 700;
    letter-spacing: -0.02em;
    text-align: center;
  }
  .time {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 0.5rem;
    margin-top: 0.375rem;
  }
  .time label {
    display: grid;
    justify-items: center;
    gap: 0.25rem;
    font-size: 0.875rem;
  }
  .pace {
    font-weight: 600;
    text-align: center;
  }
  .pace.muted {
    font-weight: 400;
  }
  .extra {
    display: grid;
    grid-template-columns: 1fr 1.6fr;
    gap: 0.75rem;
  }
  .danger {
    color: var(--danger);
  }
</style>
