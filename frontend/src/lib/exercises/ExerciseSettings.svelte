<script lang="ts">
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import Icon from '../Icon.svelte'
  import type { Unit } from './log'

  type Item = { id: number; name: string; unit: Unit; hint: string; hidden: boolean; used: boolean }

  let list = $state.raw<Item[]>([])
  let error = $state('')
  let busy = $state(false)
  let open = $state<Item | 'new' | null>(null)
  let form = $state({ name: '', unit: 'reps' as Unit, hint: '' })
  let problem = $state('')

  api<Item[]>('api/exercises').then(
    (got) => (list = got),
    (err) => (error = explain(err)),
  )

  async function send(path: string, method: string, body: unknown): Promise<string> {
    busy = true
    try {
      list = await api<Item[]>(path, { method, body })
      return ''
    } catch (err) {
      return explain(err)
    } finally {
      busy = false
    }
  }

  function edit(what: Item | 'new') {
    problem = ''
    form = what === 'new' ? { name: '', unit: 'reps', hint: '' } : { name: what.name, unit: what.unit, hint: what.hint }
    open = what
  }

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (busy || !open) return
    problem = await send(open === 'new' ? 'api/exercises' : `api/exercises/${open.id}`, open === 'new' ? 'POST' : 'PUT', {
      ...form,
      hidden: open === 'new' ? false : open.hidden,
    })
    if (!problem) open = null
  }

  async function hide(x: Item) {
    const { name, unit, hint } = x
    error = await send(`api/exercises/${x.id}`, 'PUT', { name, unit, hint, hidden: !x.hidden })
  }

  async function move(i: number, by: number) {
    const ids = list.map((x) => x.id)
    ;[ids[i], ids[i + by]] = [ids[i + by], ids[i]]
    error = await send('api/exercises', 'PUT', { ids })
  }
</script>

<div data-part="exercise-list" class="card">
  <p class="muted">Everyone in the household uses this list. Hidden exercises keep their records.</p>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <ul aria-label="Exercise list">
    {#each list as x, i (x.id)}
      <li class={{ off: x.hidden }}>
        <span class="name">
          {x.name}
          <small class="muted">{x.unit === 'reps' ? 'repetitions' : 'time'}{x.hidden ? ' · hidden' : ''}</small>
        </span>
        <button type="button" class="icon" disabled={busy || i === 0} aria-label="Move {x.name} up" onclick={() => move(i, -1)}>
          <Icon name="up" size={18} />
        </button>
        <button
          type="button"
          class="icon"
          disabled={busy || i === list.length - 1}
          aria-label="Move {x.name} down"
          onclick={() => move(i, 1)}><Icon name="down" size={18} /></button
        >
        <button type="button" class="text" disabled={busy} aria-label="{x.hidden ? 'Show' : 'Hide'} {x.name}" onclick={() => hide(x)}>
          {x.hidden ? 'Show' : 'Hide'}
        </button>
        <button type="button" class="text" aria-label="Edit {x.name}" onclick={() => edit(x)}>Edit</button>
      </li>
    {/each}
  </ul>
  <button type="button" class="btn" onclick={() => edit('new')}>Add an exercise</button>
</div>

{#if open}
  <Dialog title={open === 'new' ? 'Add an exercise' : 'Edit exercise'} onclose={() => (open = null)}>
    <form onsubmit={save}>
      <label>Name <input bind:value={form.name} required maxlength="40" autocomplete="off" /></label>
      <label>
        Counted in
        <select bind:value={form.unit} disabled={open !== 'new' && open.used}>
          <option value="reps">Repetitions</option>
          <option value="seconds">Time, with a timer</option>
        </select>
        {#if open !== 'new' && open.used}<small class="muted">This stays, because there are records already.</small>{/if}
      </label>
      <label>
        Hint while logging
        <input bind:value={form.hint} maxlength="100" autocomplete="off" placeholder="Optional, such as: count both sides" />
      </label>
      {#if problem}<p class="error" role="alert">{problem}</p>{/if}
      <button class="btn primary" disabled={busy}>Save exercise</button>
    </form>
  </Dialog>
{/if}

<style>
  .card,
  form {
    display: grid;
    gap: 0.75rem;
  }
  form {
    gap: 1rem;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    min-height: 56px;
    border-top: 1px solid var(--line);
  }
  .name {
    display: grid;
    flex: 1;
    min-width: 0;
    font-weight: 600;
    line-height: 1.25;
  }
  .name small {
    font-weight: 400;
  }
  .off .name {
    color: var(--muted);
  }
  li button {
    display: grid;
    place-items: center;
    min-width: 40px;
    min-height: 44px;
    padding: 0 0.4rem;
    border: 0;
    border-radius: 10px;
    background: none;
    color: var(--muted);
  }
  li .text {
    min-width: 48px;
    color: var(--text);
  }
  li button:disabled {
    opacity: 0.3;
    cursor: default;
  }
  @media (hover: hover) {
    li button:not(:disabled):hover {
      background: var(--surface-2);
    }
  }
  label {
    display: grid;
    gap: 0.375rem;
    font-weight: 600;
    font-size: 0.9375rem;
  }
  label small {
    font-weight: 400;
  }
</style>
