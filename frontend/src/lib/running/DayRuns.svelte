<script lang="ts">
  import { flushSync } from 'svelte'
  import { apiIfChanged, explain } from '../api'
  import Toast, { type Message } from '../Toast.svelte'
  import { deleteRun } from './actions'
  import RunForm from './RunForm.svelte'
  import { distance, units } from '../units.svelte'
  import { clockTime, paceOf, type Run, type RunningData } from './running'

  /** The runs of one day, and a way to add one, as items of the list of exercises. */
  let { personId, date, today, onsaved }: { personId: number; date: string; today: string; onsaved: () => void } =
    $props()

  let runs = $state.raw<Run[] | null>(null)
  let error = $state('')
  let editing = $state.raw<{ run?: Run } | null>(null)
  let toast = $state.raw<Message | null>(null)
  const ofDay = $derived(runs?.filter((r) => r.date === date) ?? [])

  let latest = 0
  let tag = ''
  async function load() {
    const request = ++latest
    try {
      const got = await apiIfChanged<RunningData>(`api/people/${personId}/running`, tag)
      if (request !== latest) return
      if (got) {
        runs = got.data.runs
        tag = got.tag
      }
      error = ''
    } catch (err) {
      if (request === latest) error = explain(err)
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
  <li class="error" role="alert">
    {error}
    <span><button type="button" class="btn" onclick={load}>Try again</button></span>
  </li>
{/if}
{#if runs}
  {#each ofDay as r (r.id)}
    <li>
      <button type="button" class="card" onclick={() => edit({ run: r })}>
        <span><strong>Run</strong><small class="muted">{clockTime(r.seconds)} · {clockTime(paceOf(r))} /{units.distance}</small></span>
        <b>{distance(r.distance_m, 2)}</b>
      </button>
    </li>
  {/each}
  <li>
    <button type="button" class="card" onclick={() => edit({})}>
      <strong>{ofDay.length ? 'Another run' : 'Run'}</strong><span class="add">+ Add</span>
    </button>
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
  </li>
{/if}

<style>
  li {
    display: grid;
  }
  button.card {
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
    color: var(--accent-text);
    font-weight: 600;
  }
</style>
