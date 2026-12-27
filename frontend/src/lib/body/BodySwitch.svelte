<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import type { Me, Person } from '../people'
  import { plural } from '../progress'
  import Switch from '../Switch.svelte'
  import type { Body } from './body'
  import BodySensors from './BodySensors.svelte'

  // Mounted afresh for each person.
  let { person, me }: { person: Person; me: Me } = $props()

  const own = $derived(me.user !== null && me.person_id === person.id)
  const path = untrack(() => `api/people/${person.id}/body`)
  let body = $state.raw<Body | null>(null)
  let error = $state('')
  let busy = $state(false)
  let sure = $state(false)

  $effect(() => {
    body = null
    if (own) void ask('GET')
  })

  async function ask(method: string, content?: unknown) {
    busy = true
    error = ''
    try {
      body = await api<Body>(path, { method, body: content })
      sure = false
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }
</script>

<div data-part="body-switch" class="card">
  <Switch
    title="Weight, body fat and waist"
    about={own
      ? 'A trend line in Progress that only your Home Assistant login can see. It is never part of Together, Wrapped or anyone else’s download.'
      : me.user
        ? `Private: only ${person.name} can turn this on, with the Home Assistant login that opens the app as ${person.name}.`
        : 'This needs a Home Assistant login, because measurements are private.'}
    on={body?.on === true}
    disabled={busy || !own || !body}
    onchange={(on) => ask('PUT', { on })}
  />
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if own && body?.on}<BodySensors {path} chosen={body.sensors} onsaved={(next) => (body = next)} />{/if}
  {#if own && body && (body.on || body.saved)}
    <p class="muted small">
      Anyone who uses this same login sees the measurements too, and whoever can open Home Assistant’s backups could read them there.
    </p>
  {/if}
  {#if own && body && !body.on && body.saved}
    {#if sure}
      <p>Delete {plural(body.saved, 'day')} of measurements? This cannot be undone.</p>
      <div class="choice">
        <button type="button" class="btn" disabled={busy} onclick={() => (sure = false)}>Keep them</button>
        <button type="button" class="btn danger" disabled={busy} onclick={() => ask('DELETE')}>Delete for good</button>
      </div>
    {:else}
      <div class="kept">
        <span class="muted">{plural(body.saved, 'day')} kept</span>
        <button type="button" class="btn" onclick={() => (sure = true)}>Delete them</button>
      </div>
    {/if}
  {/if}
</div>

<style>
  .card {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 0.75rem;
  }
  .small {
    font-size: 0.875rem;
  }
  .kept,
  .choice {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
  }
  .choice {
    justify-content: start;
  }
  .danger {
    color: var(--danger);
  }
</style>
