<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import { clock } from '../clock.svelte'
  import type { Me, Person } from '../people'
  import { longDate, plural } from '../progress'
  import ImportDialog, { type Import } from './ImportDialog.svelte'

  // Mounted afresh for each person.
  let { person, me, onchange }: { person: Person; me: Me; onchange: () => void } = $props()

  const path = untrack(() => `api/people/${person.id}/imports`)
  let list = $state.raw<Import[]>([])
  let error = $state('')
  let open = $state(false)
  let sure = $state<number | null>(null)
  let busy = $state(false)
  let done = $state('')

  api<Import[]>(path).then(
    (got) => (list = got),
    (err) => (error = explain(err)),
  )

  async function undo(i: Import) {
    busy = true
    error = ''
    try {
      list = await api<Import[]>(`${path}/${i.id}`, { method: 'DELETE' })
      sure = null
      done = `The import from ${i.source} is undone.`
      onchange()
    } catch (err) {
      error = `Not undone. ${explain(err)}`
    } finally {
      busy = false
    }
  }

  const when = (iso: string) =>
    new Date(iso).toLocaleDateString('en-GB', { timeZone: clock.timeZone || undefined, day: 'numeric', month: 'short', year: 'numeric' })
</script>

<div data-part="import" class="card">
  <p>
    Bring in steps, distance and sleep from before you had this app: from Apple Health, Samsung Health, Garmin, Fitbit,
    Google Fit or a CSV file. You see what would change before anything is saved.
  </p>
  <button type="button" class="btn" onclick={() => { done = ''; open = true }}>Import past days for {person.name}</button>
  {#if done}<p role="status">{done}</p>{/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if list.length}
    <ul aria-label="Imports">
      {#each list as i (i.id)}
        <li>
          <span>
            <strong>{i.source}</strong>
            <small class="muted">{plural(i.days, 'day')}, {longDate(i.from)} to {longDate(i.to)} · imported on {when(i.created_at)}</small>
          </span>
          {#if sure !== i.id}
            <button type="button" class="btn" disabled={busy} aria-label="Undo the import from {i.source}" onclick={() => (sure = i.id)}>Undo</button>
          {:else}
            <div class="sure">
              <p>Put back what was there before? Later corrections and newer sensor values stay.</p>
              <button type="button" class="btn" disabled={busy} onclick={() => (sure = null)}>Keep</button>
              <button type="button" class="btn danger" disabled={busy} onclick={() => undo(i)}>{busy ? 'Undoing…' : 'Undo import'}</button>
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>

{#if open}
  <ImportDialog
    {person}
    timeZone={me.time_zone}
    onsaved={(next, text) => {
      list = next
      done = text
      open = false
      onchange()
    }}
    onclose={() => (open = false)}
  />
{/if}

<style>
  .card {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 0.75rem;
  }
  /* It holds a name, which can be long and without spaces. */
  .btn {
    min-width: 0;
    overflow-wrap: anywhere;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem 1rem;
    padding: 0.6rem 0;
    border-top: 1px solid var(--line);
  }
  li > span {
    flex: 1 1 200px;
    display: grid;
    min-width: 0;
  }
  .sure {
    flex: 1 1 100%;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem;
  }
  .sure p {
    flex: 1 1 100%;
  }
  .danger {
    color: var(--danger);
  }
</style>
