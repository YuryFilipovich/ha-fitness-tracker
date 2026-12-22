<script lang="ts">
  import { onDestroy, untrack } from 'svelte'
  import { api, explain } from '../api'
  import type { Person } from '../people'
  import Switch from '../Switch.svelte'
  import type { Weekly } from './weekly'

  let { person, weekly, mayChange, onchange }: {
    person: Person
    weekly: Weekly
    mayChange: boolean
    onchange: (w: Weekly) => void
  } = $props()

  let busy = $state(false)
  let error = $state('')
  let at = $state(untrack(() => weekly.ready_at))
  let timer: ReturnType<typeof setTimeout> | undefined

  async function save(on: boolean) {
    clearTimeout(timer)
    timer = undefined
    busy = true
    error = ''
    try {
      onchange(await api<Weekly>(`api/people/${person.id}/weekly`, { method: 'PUT', body: { on, ready_at: at } }))
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }
  onDestroy(() => {
    if (timer) save(weekly.on)
  })
</script>

<div data-part="weekly-switch" class="card">
  <Switch
    title="Weekly summary"
    about={mayChange
      ? 'Your week at a glance, every Sunday evening. It waits on Today and stays under Progress.'
      : `This profile belongs to another login, so only ${person.name} can change this.`}
    on={weekly.on}
    disabled={busy || !mayChange}
    onchange={save}
  />
  {#if weekly.on && mayChange}
    <label>
      Ready on Sunday at
      <input
        type="time"
        value={at}
        oninput={(e) => {
          if (!e.currentTarget.value) return
          at = e.currentTarget.value
          clearTimeout(timer)
          timer = setTimeout(() => save(true), 800)
        }}
      />
    </label>
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</div>

<style>
  .card {
    display: grid;
    gap: 1rem;
  }
  label {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.75rem;
  }
  .card input {
    appearance: none;
    width: 8.5rem;
  }
</style>
