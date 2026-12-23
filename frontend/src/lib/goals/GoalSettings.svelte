<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import type { ListItem } from '../exercises/log'
  import type { Person } from '../people'
  import Switch from '../Switch.svelte'
  import { units } from '../units.svelte'
  import { fromField, toField, unitName, type WeeklyGoals } from './goals'

  // Mounted afresh for each person.
  let { person, onchange, exercises = 0 }: {
    person: Person
    onchange: () => void
    /** Goes up when the list of exercises changed. */
    exercises?: number
  } = $props()

  const path = untrack(() => `api/people/${person.id}`)
  let on = $state<boolean | null>(null)
  let list = $state.raw<ListItem[]>([])
  /** What is typed, and what is saved, by exercise id. */
  let fields = $state<Record<number, string>>({})
  let saved = $state.raw<Record<number, string>>({})
  let problems = $state<Record<number, string>>({})
  let error = $state('')
  let busy = $state(false)

  function show(week: WeeklyGoals) {
    on = week.on
    if (!week.on) return
    const next = Object.fromEntries(week.goals.map((g) => [g.exercise_id, toField(g.target, g)]))
    // Leaves alone what is being typed in another field.
    for (const id of new Set([...Object.keys(next), ...Object.keys(saved)].map(Number))) {
      if ((fields[id] ?? '') === (saved[id] ?? '')) fields[id] = next[id] ?? ''
    }
    saved = next
  }

  $effect(() => {
    void exercises
    void [units.distance, units.weight] // the fields are filled again in the new unit
    let stale = false
    Promise.all([api<WeeklyGoals>(`${path}/weekly-goals`), api<ListItem[]>(`${path}/exercises`)]).then(
      ([week, items]) => {
        if (stale) return
        error = ''
        list = items.filter((x) => x.shown)
        show(week)
      },
      (err) => {
        if (!stale) error = explain(err)
      },
    )
    return () => (stale = true)
  })

  async function turn(wanted: boolean) {
    busy = true
    error = ''
    try {
      show(await api<WeeklyGoals>(`${path}/weekly-goals`, { method: 'PUT', body: { on: wanted } }))
      onchange()
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }

  async function save(x: ListItem) {
    const text = fields[x.id] ?? ''
    if (text === (saved[x.id] ?? '')) return void delete problems[x.id]
    const target = fromField(text, x)
    if (Number.isNaN(target)) {
      problems[x.id] = x.unit === 'kilometres' || x.unit === 'seconds' ? 'Enter a number above 0.' : 'Enter a whole number above 0.'
      return
    }
    delete problems[x.id]
    try {
      const week = await api<WeeklyGoals>(`${path}/weekly-goals/${x.id}`, { method: 'PUT', body: { target } })
      if (fields[x.id] === text) {
        saved = { ...saved, [x.id]: text }
        show(week)
      }
      onchange()
    } catch (err) {
      problems[x.id] = `Not saved. ${explain(err)}`
    }
  }
</script>

<div data-part="goal-settings" class="card">
  <Switch
    title="Weekly goals"
    about="A ring on Today for each exercise you set a goal for. Weeks run from Monday to Sunday."
    on={on === true}
    disabled={busy || on === null}
    onchange={turn}
  />
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if on}
    <ul aria-label="Weekly goals">
      {#each list as x (x.id)}
        <li>
          <label for="goal-{x.id}">{x.name}</label>
          <input
            id="goal-{x.id}"
            inputmode={x.unit === 'kilometres' || x.unit === 'seconds' ? 'decimal' : 'numeric'}
            autocomplete="off"
            placeholder="No goal"
            aria-describedby="unit-{x.id}"
            aria-invalid={problems[x.id] ? 'true' : undefined}
            bind:value={() => fields[x.id] ?? '', (v) => (fields[x.id] = v)}
            onchange={() => save(x)}
            onkeydown={(e) => e.key === 'Enter' && e.currentTarget.blur()}
          />
          <span id="unit-{x.id}" class="muted">{unitName(x)} a week</span>
          {#if problems[x.id]}<p class="error" role="alert">{problems[x.id]}</p>{/if}
        </li>
      {/each}
    </ul>
    <p class="muted small">Saved as soon as you leave a field. Empty a field to remove its goal.</p>
  {/if}
</div>

<style>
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
    display: grid;
    grid-template-columns: minmax(0, 1fr) 6.5rem 8.5rem;
    align-items: center;
    gap: 0.25rem 0.75rem;
    padding: 0.4rem 0;
    border-top: 1px solid var(--line);
  }
  label {
    overflow-wrap: anywhere;
    font-weight: 600;
    line-height: 1.25;
  }
  input {
    text-align: end;
  }
  li span {
    overflow-wrap: anywhere;
    font-size: 0.9375rem;
  }
  li p {
    grid-column: 1 / -1;
    text-align: end;
  }
  .small {
    font-size: 0.875rem;
  }
  @media (max-width: 479px) {
    li {
      grid-template-columns: minmax(0, 1fr) 6.5rem;
    }
    li span {
      grid-column: 2;
      grid-row: 2;
      font-size: 0.8125rem;
      text-align: end;
    }
    label {
      grid-row: span 2;
    }
  }
</style>
