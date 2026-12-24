<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import Icon from '../Icon.svelte'
  import type { Person } from '../people'
  import ExerciseDialog from './ExerciseDialog.svelte'
  import { measures, tagName, type ListItem } from './log'

  // Mounted afresh for each person.
  let { person, onchange }: { person: Person; onchange: () => void } = $props()

  const path = untrack(() => `api/people/${person.id}/exercises`)
  let list = $state.raw<ListItem[]>([])
  let error = $state('')
  let busy = $state(false)
  let open = $state<ListItem | 'new' | null>(null)

  api<ListItem[]>(path).then(
    (got) => (list = got),
    (err) => (error = explain(err)),
  )

  async function put(path: string, body: unknown) {
    busy = true
    error = ''
    try {
      list = await api<ListItem[]>(path, { method: 'PUT', body })
      onchange()
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }

  const toggle = (x: ListItem) => put(`${path}/${x.id}/shown`, { shown: !x.shown })

  function move(i: number, by: number) {
    const ids = list.map((x) => x.id)
    ;[ids[i], ids[i + by]] = [ids[i + by], ids[i]]
    return put(path, { ids })
  }

  const measure = (x: ListItem) => (x.unit === 'reps' ? x.count_name || 'repetitions' : measures().find((m) => m.unit === x.unit)!.name.toLowerCase())
</script>

<div data-part="exercise-list" class="card">
  <p class="muted small">What {person.name} sees on Today, in this order. Hiding an exercise keeps its records.</p>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <ul aria-label="Exercise list">
    {#each list as x, i (x.id)}
      <li class={{ off: !x.shown }}>
        <span class="name">
          {x.name}
          <small class="muted">{measure(x)} · {tagName(x.tag)}{x.shown ? '' : ' · hidden'}</small>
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
        <button type="button" class="text" disabled={busy} aria-label="{x.shown ? 'Hide' : 'Show'} {x.name}" onclick={() => toggle(x)}>
          {x.shown ? 'Hide' : 'Show'}
        </button>
        <button type="button" class="text" aria-label="Edit {x.name}" onclick={() => (open = x)}>Edit</button>
      </li>
    {/each}
  </ul>
  <button type="button" class="btn" onclick={() => (open = 'new')}>Add an exercise</button>
</div>

{#if open}
  <ExerciseDialog
    personId={person.id}
    exercise={open === 'new' ? undefined : open}
    onsaved={(next) => {
      list = next
      open = null
      onchange()
    }}
    onclose={() => (open = null)}
  />
{/if}

<style>
  .small {
    font-size: 0.875rem;
  }
  .card {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 0.75rem;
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
    overflow-wrap: anywhere;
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
  /* Room for the longest word of a name on the smallest phones. */
  @media (max-width: 359px) {
    li .icon {
      min-width: 30px;
      padding: 0;
    }
  }
  @media (hover: hover) {
    li button:not(:disabled):hover {
      background: var(--surface-2);
    }
  }
</style>
