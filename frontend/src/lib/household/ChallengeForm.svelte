<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import { addDays } from '../exercises/log'
  import { newKey, typedWhole } from '../key'
  import { shortDate } from '../progress'
  import { distanceWord, toSaved, units } from '../units.svelte'
  import { measures, type Household, type Measure, type Member } from './household'
  import { visible } from '../people'

  let { me, running, household, onsaved, onclose }: {
    me: Member
    /** Whether this person wants to see running. */
    running: boolean
    household: Household
    onsaved: (h: Household) => void
    onclose: () => void
  } = $props()

  const key = newKey()
  const today = untrack(() => household.today)
  const others = untrack(() => household.members.filter((m) => m.id !== me.id))
  const lengths = [
    { name: '1 week', days: 7 },
    { name: '2 weeks', days: 14 },
    { name: '30 days', days: 30 },
  ]
  let mode = $state<'versus' | 'together'>('versus')
  // The fair measure needs earlier days. Until there are enough, plain steps are suggested.
  const known = untrack(() =>
    household.periods.some((p) => p.rows.some((r) => r.person_id === me.id && r.usual !== null)),
  )
  let measure = $state<Measure>(known ? 'usual' : 'steps')
  let target = $state('')
  let from = $state(today)
  let to = $state(addDays(today, 6))
  let invited = $state(others.map((m) => m.id))
  let typedName = $state('')
  let busy = $state(false)
  let problem = $state('')

  const choices = $derived(
    (['usual', 'steps', 'exercise_days', 'active_days', 'run_km'] as const).filter(
      (m) => (mode === 'versus' || m !== 'usual') && (running || m !== 'run_km'),
    ),
  )
  const suggested = $derived.by(() => {
    if (mode === 'together') {
      const what = { steps: 'steps', run_km: `${units.distance} of running`, exercise_days: 'exercise days', active_days: 'active days', usual: '' }[measure]
      return target ? `${target} ${what} together` : 'Together'
    }
    return {
      usual: 'Who beats their usual steps?',
      steps: 'Most steps',
      run_km: `Most ${distanceWord()} run`,
      exercise_days: 'Most exercise days',
      active_days: 'Most active days',
    }[measure]
  })

  function choose(next: typeof mode) {
    mode = next
    if (next === 'together' && measure === 'usual') measure = 'steps'
  }

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (busy) return
    const goal = typedWhole(target)
    problem =
      mode === 'together' && !goal
        ? 'Enter the target as a whole number.'
        : invited.length === 0
          ? 'Choose at least one other person.'
          : ''
    if (problem) return
    busy = true
    try {
      onsaved(
        await api<Household>(`api/people/${me.id}/challenges`, {
          method: 'POST',
          body: {
            key,
            name: typedName.trim() || suggested,
            mode,
            measure,
            // Running is sent in km.
            target: mode !== 'together' || !goal ? null : measure === 'run_km' ? toSaved(goal, units.distance, 'target') / 1000 : goal,
            from,
            to,
            people: $state.snapshot(invited),
          },
        }),
      )
    } catch (err) {
      problem = `Not saved. ${explain(err)}`
    } finally {
      busy = false
    }
  }
</script>

<Dialog title="New challenge" {onclose}>
  <form onsubmit={save}>
    <div class="two" role="group" aria-label="Kind of challenge">
      <button type="button" class="btn choice" aria-pressed={mode === 'versus'} onclick={() => choose('versus')}>
        <strong>Against each other</strong><small class="muted">The best score wins</small>
      </button>
      <button type="button" class="btn choice" aria-pressed={mode === 'together'} onclick={() => choose('together')}>
        <strong>Together</strong><small class="muted">Reach one target</small>
      </button>
    </div>

    <label>
      What counts
      <select bind:value={measure}>
        {#each choices as m}<option value={m}>{measures[m].name}{m === 'usual' ? ' (fair)' : ''}</option>{/each}
      </select>
      <small class="muted">{measures[measure].about}</small>
    </label>

    {#if mode === 'together'}
      <label>
        Target together{measure === 'run_km' ? `, ${units.distance}` : measure === 'steps' ? ', steps' : ', days'}
        <input inputmode="numeric" autocomplete="off" bind:value={target} required />
      </label>
    {/if}

    <div class="field">
      <div class="three" role="group" aria-label="Length">
        {#each lengths as l}
          <button
            type="button"
            class="btn choice"
            aria-pressed={to === addDays(from, l.days - 1)}
            onclick={() => (to = addDays(from, l.days - 1))}>{l.name}</button
          >
        {/each}
      </div>
      <div class="two">
        <label>
          First day
          <input
            type="date"
            min={today}
            required
            value={from}
            onchange={(e) => {
              // The length stays the same.
              const days = Math.round((Date.parse(to) - Date.parse(from)) / 86_400_000)
              if (!e.currentTarget.value) return
              from = e.currentTarget.value
              to = addDays(from, days)
            }}
          />
        </label>
        <label>Last day <input type="date" min={from} required bind:value={to} /></label>
      </div>
    </div>

    <fieldset>
      <legend>Invite</legend>
      {#each others as m (m.id)}
        <label class="person">
          <input type="checkbox" value={m.id} bind:group={invited} />
          <i style:background={visible(m.colour)}></i>{m.name}
        </label>
      {/each}
      <small class="muted">They take part once they accept.</small>
    </fieldset>

    <label>Name <input bind:value={typedName} maxlength="60" autocomplete="off" placeholder={suggested} /></label>

    {#if problem}<p class="error" role="alert">{problem}</p>{/if}
    <button class="btn primary" disabled={busy}>
      {busy ? 'Saving…' : from === today ? 'Start challenge' : `Start on ${from ? shortDate(from) : ''}`}
    </button>
  </form>
</Dialog>

<style>
  form,
  .field {
    display: grid;
    gap: 1rem;
  }
  .field {
    gap: 0.75rem;
  }
  label {
    display: grid;
    gap: 0.375rem;
    min-width: 0;
    font-size: 0.9375rem;
    font-weight: 600;
  }
  label small {
    font-weight: 400;
  }
  .two,
  .three {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.5rem;
  }
  .three {
    grid-template-columns: repeat(3, 1fr);
  }
  .choice {
    display: grid;
    align-content: center;
    border: 2px solid transparent;
  }
  .choice small {
    font-weight: 400;
  }
  .choice[aria-pressed='true'] {
    border-color: var(--accent);
  }
  fieldset {
    display: grid;
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend {
    padding: 0;
    font-size: 0.9375rem;
    font-weight: 600;
  }
  .person {
    display: flex;
    align-items: center;
    gap: 0.6rem;
    min-height: 44px;
    font-weight: 400;
    font-size: 1rem;
  }
  .person input {
    width: 22px;
    height: 22px;
    margin: 0;
    accent-color: var(--accent);
  }
  i {
    width: 12px;
    height: 12px;
    border-radius: 50%;
  }
</style>
