<script lang="ts">
  import { onDestroy, untrack } from 'svelte'
  import { api, explain } from '../api'
  import type { Person } from '../people'
  import Switch from '../Switch.svelte'
  import type { Phone, Reminders } from './home'

  let { person, saved, phones, phonesError, weekly }: {
    person: Person
    saved: Reminders
    phones: Phone[]
    phonesError: string
    /** The weekly summary is switched on. */
    weekly: boolean
  } = $props()

  const uid = $props.id()
  let now = $state(untrack(() => ({ ...saved })))
  let error = $state('')
  let tested = $state('')
  let testing = $state(false)

  const listed = $derived(phones.some((p) => p.id === now.phone))
  const steps = $derived(!!person.step_goal && !!person.step_sensor)

  // Changes are kept at once. A time is typed in parts, so that waits a moment. One
  // request at a time, so that an older choice cannot arrive last.
  let timer: ReturnType<typeof setTimeout> | undefined
  let queue: Promise<unknown> = Promise.resolve()
  let good = untrack(() => ({ ...saved }))

  function change(part: Partial<Reminders>, wait = 0) {
    Object.assign(now, part)
    tested = ''
    clearTimeout(timer)
    if (wait) timer = setTimeout(save, wait)
    else save()
  }

  function save() {
    timer = undefined
    const body = { ...now }
    return (queue = queue.then(async () => {
      try {
        await api(`api/people/${person.id}/home/reminders`, { method: 'PUT', body })
        good = body
        error = ''
      } catch (err) {
        error = explain(err)
        now = { ...good }
      }
    }))
  }
  onDestroy(() => {
    if (!timer) return
    clearTimeout(timer)
    save()
  })

  async function test() {
    testing = true
    tested = ''
    error = ''
    try {
      if (timer) {
        clearTimeout(timer)
        save()
      }
      await queue
      if (error) return
      await api(`api/people/${person.id}/home/test`, { method: 'POST' })
      tested = 'Sent. If it does not arrive, check that the Home Assistant app on the phone may show notifications.'
    } catch (err) {
      error = explain(err)
    } finally {
      testing = false
    }
  }
</script>

{#snippet time(label: string, value: string, set: (v: string) => void)}
  <input class="time" type="time" aria-label={label} {value} oninput={(e) => e.currentTarget.value && set(e.currentTarget.value)} />
{/snippet}

<div data-part="reminders" class="card">
  <div class="phone">
    <label for="{uid}-phone">
      Reminders on your phone
      <small class="muted">Sent through the Home Assistant app, and only when there is something left to do.</small>
    </label>
    {#if phones.length || now.phone}
      <select id="{uid}-phone" value={now.phone} onchange={(e) => change({ phone: e.currentTarget.value })}>
        <option value="">No reminders</option>
        {#if now.phone && !listed}<option value={now.phone}>{now.phone.replace('mobile_app_', '').replaceAll('_', ' ')}</option>{/if}
        {#each phones as p (p.id)}<option value={p.id}>{p.name}</option>{/each}
      </select>
    {:else if !phonesError}
      <p class="muted">No phone found. Sign in to the Home Assistant app on your phone, allow notifications, and open this page again.</p>
    {/if}
    {#if phonesError}
      <p class="muted">{phonesError}</p>
    {:else if now.phone && !listed}
      <p class="error">Home Assistant no longer knows this phone. Choose another one.</p>
    {/if}
  </div>

  {#if now.phone}
    <div class="row">
      <Switch
        title="Steps left"
        about={steps ? 'Such as “2,300 steps left today”. Not sent once you reach the target, or on a day off.' : 'Needs a step goal and a steps sensor, under People.'}
        on={now.steps && steps}
        disabled={!steps}
        onchange={(steps) => change({ steps })}
      />
      {#if now.steps && steps}{@render time('Time for steps left', now.steps_at, (steps_at) => change({ steps_at }, 800))}{/if}
    </div>
    <div class="row">
      <Switch
        title="Streak at risk"
        about="When a streak of two days or more would end today. Not sent once the day counts, or on a day off."
        on={now.streak}
        disabled={false}
        onchange={(streak) => change({ streak })}
      />
      {#if now.streak}{@render time('Time for the streak', now.streak_at, (streak_at) => change({ streak_at }, 800))}{/if}
    </div>
    <div class="row">
      <Switch
        title="Weekly summary"
        about={weekly ? 'When your week is ready on Sunday.' : 'Turn on the weekly summary above first.'}
        on={now.summary && weekly}
        disabled={!weekly}
        onchange={(summary) => change({ summary })}
      />
    </div>
    <button type="button" class="btn" disabled={testing} onclick={test}>{testing ? 'Sending…' : 'Send a test'}</button>
  {/if}
  {#if tested}<p role="status">{tested}</p>{/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</div>

<style>
  .card,
  .phone,
  .row {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 1rem;
  }
  .phone,
  .row {
    gap: 0.6rem;
  }
  .row {
    padding-top: 1rem;
    border-top: 1px solid var(--line);
  }
  label {
    display: grid;
    gap: 0.25rem;
    font-weight: 700;
  }
  label small {
    font-weight: 400;
  }
  .card .time {
    appearance: none;
    width: 8.5rem;
  }
</style>
