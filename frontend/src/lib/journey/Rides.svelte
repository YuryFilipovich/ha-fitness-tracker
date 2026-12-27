<script lang="ts">
  import { api, explain } from '../api'
  import type { ListItem } from '../exercises/log'
  import type { Person } from '../people'

  /** Which exercises move a journey by bike, and a button for each that is not on Today yet. */
  let { person, brief = false }: {
    person: Person
    /** Offers more exercises only as long as there is none. */
    brief?: boolean
  } = $props()

  let list = $state.raw<ListItem[] | null>(null)
  let busy = $state(false)
  let problem = $state('')
  const path = $derived(`api/people/${person.id}/exercises`)

  async function load() {
    problem = ''
    try {
      list = await api<ListItem[]>(path)
    } catch (err) {
      problem = explain(err)
    }
  }
  void load()

  const rides = $derived(list?.filter((x) => x.ride && (x.unit === 'kilometres' || x.unit === 'metres')) ?? [])
  const shown = $derived(rides.filter((x) => x.shown))
  const missing = $derived([
    ...rides.filter((x) => !x.shown).map((x) => ({ id: x.id, name: x.name })),
    ...(['Indoor cycling', 'Outdoor cycling'] as const)
      .filter((name) => !rides.some((x) => x.name.toLowerCase().includes(name.split(' ')[0].toLowerCase())))
      .map((name) => ({ id: 0, name })),
  ])

  async function add(x: { id: number; name: string }) {
    if (busy) return
    busy = true
    problem = ''
    try {
      // An exercise that is measured by time may have the name already, and it keeps its measure.
      const taken = list!.some((y) => y.name.toLowerCase() === x.name.toLowerCase())
      list = x.id
        ? await api<ListItem[]>(`${path}/${x.id}/shown`, { method: 'PUT', body: { shown: true } })
        : await api<ListItem[]>(path, {
            method: 'POST',
            body: { name: taken ? `${x.name}, distance` : x.name, unit: 'kilometres', count_name: '', hint: '', tag: 'cardio', ride: true, shown: true },
          })
    } catch (err) {
      problem = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }
</script>

{#if list || problem}
  <div data-part="journey-rides">
    {#if list}
      <p role="status">
        {#if shown.length}
          Log your rides on Today, by distance. What counts: <strong>{new Intl.ListFormat('en-GB').format(shown.map((x) => x.name))}</strong>.
        {:else}
          Your rides count once you log them on Today, by distance. Add what you ride:
        {/if}
      </p>
      {#if missing.length && !(brief && shown.length)}
        <div class="buttons">
          {#each missing as x (x.name)}
            <button type="button" class="btn" disabled={busy} onclick={() => add(x)}>Add {x.name}</button>
          {/each}
        </div>
      {/if}
    {/if}
    {#if problem}
      <p class="error" role="alert">{problem} {#if !list}<button type="button" class="btn" onclick={load}>Try again</button>{/if}</p>
    {/if}
  </div>
{/if}

<style>
  div {
    display: grid;
    gap: 0.5rem;
    font-size: 0.875rem;
  }
  .buttons {
    display: flex;
    flex-wrap: wrap;
  }
</style>
