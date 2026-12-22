<script lang="ts">
  import { flushSync } from 'svelte'
  import { api, explain } from '../api'
  import Toast, { type Message } from '../Toast.svelte'
  import { deleteRun } from './actions'
  import RunForm from './RunForm.svelte'
  import { clockTime, kilometres, paceOf, type Run, type RunningData } from './running'

  /** The runs of one day, and a way to add one. */
  let { personId, date, today, onsaved }: { personId: number; date: string; today: string; onsaved: () => void } =
    $props()

  let runs = $state.raw<Run[] | null>(null)
  let error = $state('')
  let editing = $state.raw<{ run?: Run } | null>(null)
  let toast = $state.raw<Message | null>(null)
  const ofDay = $derived(runs?.filter((r) => r.date === date) ?? [])

  async function load() {
    try {
      runs = (await api<RunningData>(`api/people/${personId}/running`)).runs
      error = ''
    } catch (err) {
      error = explain(err)
    }
  }
  $effect(() => {
    void date
    void load()
  })

  const edit = (what: { run?: Run }) => {
    toast = null
    flushSync(() => (editing = what))
  }

  async function changed() {
    await load()
    onsaved()
  }

  async function remove(run: Run) {
    editing = null
    try {
      const back = await deleteRun(personId, run)
      toast = {
        text: 'Run deleted',
        undo: async () => {
          await back()
          await changed()
        },
      }
      await changed()
    } catch (err) {
      toast = { text: `Not deleted. ${explain(err)}` }
    }
  }
</script>

{#if error}
  <p class="error" role="alert">
    {error} <button type="button" class="btn" onclick={load}>Try again</button>
  </p>
{/if}
{#if runs}
  <ul aria-label="Runs">
    {#each ofDay as r (r.id)}
      <li>
        <button type="button" class="card" onclick={() => edit({ run: r })}>
          <span><strong>Run</strong><small class="muted">{clockTime(r.seconds)} · {clockTime(paceOf(r))} /km</small></span>
          <b>{kilometres(r.distance_m, 2)} km</b>
        </button>
      </li>
    {/each}
    <li>
      <button type="button" class="card" onclick={() => edit({})}>
        <strong>{ofDay.length ? 'Another run' : 'Run'}</strong><span class="add">+ Add</span>
      </button>
    </li>
  </ul>
{/if}

{#if editing}
  <RunForm
    {personId}
    {today}
    {date}
    run={editing.run}
    onsaved={(text) => {
      editing = null
      toast = { text }
      void changed()
    }}
    ondelete={remove}
    onclose={() => (editing = null)}
  />
{/if}
<Toast bind:message={toast} />

<style>
  ul {
    display: grid;
    gap: 10px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  @media (min-width: 560px) {
    ul {
      grid-template-columns: 1fr 1fr;
    }
  }
  button {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    width: 100%;
    min-height: 60px;
    border: 0;
    text-align: left;
  }
  button > span:first-child {
    display: grid;
  }
  b {
    font-size: 1.6rem;
  }
  strong {
    font-weight: 600;
  }
  .add {
    color: var(--accent);
    font-weight: 600;
  }
</style>
