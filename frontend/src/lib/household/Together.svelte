<script lang="ts">
  import { api, explain } from '../api'
  import Icon from '../Icon.svelte'
  import { visible, type Person } from '../people'
  import { shortDate } from '../progress'
  import ChallengeCard from './ChallengeCard.svelte'
  import ChallengeForm from './ChallengeForm.svelte'
  import JoinSwitch from './JoinSwitch.svelte'
  import { formatScore, measures, type Challenge, type Household, type Measure, type Period } from './household'

  let { person, household, onchange }: { person: Person; household: Household; onchange: (h: Household) => void } =
    $props()

  let chosen = $state<Period['id']>('week')
  let creating = $state(false)
  let busy = $state(false)
  let error = $state('')

  const periodNames = { week: 'This week', last_week: 'Last week', month: 'This month' }
  const period = $derived(household.periods.find((p) => p.id === chosen))
  const me = $derived(household.members.find((m) => m.id === person.id))
  const alone = $derived(household.members.length < 2)
  const open = $derived(
    household.challenges
      .filter((c) => c.state !== 'finished')
      .sort((a, b) => Number(invited(b)) - Number(invited(a)) || a.from.localeCompare(b.from)),
  )
  const finished = $derived(household.challenges.filter((c) => c.state === 'finished' && !invited(c)))
  // Running is left out while nobody runs, and for someone who does not want to see it.
  const shown = $derived(
    (Object.keys(measures) as Measure[]).filter(
      (m) => m !== 'run_km' || (person.running && household.periods.some((p) => p.rows.some((r) => r.run_km))),
    ),
  )

  function invited(c: Challenge) {
    return c.people.find((p) => p.person_id === person.id)?.status === 'invited'
  }

  async function change(c: Challenge, method: 'PUT' | 'DELETE', accept?: boolean) {
    busy = true
    error = ''
    try {
      onchange(
        await api<Household>(`api/people/${person.id}/challenges/${c.id}`, {
          method,
          body: accept === undefined ? undefined : { accept },
        }),
      )
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }

  function empty(m: Measure): string {
    if (m === 'run_km') return 'Running is turned off'
    if (m === 'usual') return chosen === 'last_week' ? 'Too few earlier days' : 'Not enough days yet'
    return 'No steps saved'
  }
</script>

<header class="page">
  <h1>Together</h1>
  {#if household.joined && !alone && household.may_change}
    <button type="button" class="btn primary" onclick={() => (creating = true)}>New challenge</button>
  {/if}
</header>
{#if error}<p class="error" role="alert">{error}</p>{/if}

{#if !household.joined}
  <div class="narrow"><JoinSwitch {person} {household} {onchange} /></div>
{:else}
  {#if alone}
    <section class="card alone">
      <h2>Nobody else takes part yet</h2>
      <p class="muted">
        Others turn on “Compare with the household” in Settings, each for themselves. Then you see each other here and
        can start challenges.
      </p>
    </section>
  {/if}

  {#if open.length}
    <h2 class="title">Challenges</h2>
    <div class="cards">
      {#each open as c (c.id)}
        <ChallengeCard
          challenge={c}
          members={household.members}
          today={household.today}
          me={person.id}
          mayChange={household.may_change}
          {busy}
          onanswer={(accept) => change(c, 'PUT', accept)}
          ondelete={() => change(c, 'DELETE')}
        />
      {/each}
    </div>
  {/if}

  {#if !alone && period}
    <div class="title compare">
      <div>
        <h2>Side by side</h2>
        <p class="muted small">{period.from === period.to ? shortDate(period.from) : `${shortDate(period.from)} – ${shortDate(period.to)}`}</p>
      </div>
      <div class="range" role="group" aria-label="Period">
        {#each household.periods as p (p.id)}
          <button type="button" aria-pressed={p.id === chosen} onclick={() => (chosen = p.id)}>{periodNames[p.id]}</button>
        {/each}
      </div>
    </div>
    <div class="measures">
      {#each shown as m (m)}
        {const top = $derived(Math.max(...period.rows.map((r) => r[m] ?? 0), m === 'usual' ? 100 : 0))}
        <section data-part="comparison" class="card" aria-label={measures[m].name}>
          <header>
            <Icon name={measures[m].icon} />
            <h3>{measures[m].name}</h3>
          </header>
          <ul>
            {#each period.rows as r (r.person_id)}
              {const member = $derived(household.members.find((x) => x.id === r.person_id)!)}
              {const value = $derived(r[m])}
              <li>
                <span class="who">{member.name}</span>
                {#if value === null}
                  <span class="muted small">{empty(m)}</span>
                {:else}
                  <strong>{formatScore(value, m)}</strong>
                {/if}
                <span class="bar">
                  {#if value}<span style:width="{(value / top) * 100}%" style:background={visible(member.colour)}></span>{/if}
                  {#if m === 'usual'}<i style:left="{(100 / top) * 100}%"></i>{/if}
                </span>
              </li>
            {/each}
          </ul>
          <small class="muted">
            {measures[m].about}
            {#if m === 'usual'}The line marks 100%. Today counts once it is over.{/if}
          </small>
        </section>
      {/each}
    </div>
  {/if}

  {#if finished.length}
    <h2 class="title">Finished challenges</h2>
    <div class="cards">
      {#each finished as c (c.id)}
        <ChallengeCard
          challenge={c}
          members={household.members}
          today={household.today}
          me={person.id}
          mayChange={household.may_change}
          {busy}
          onanswer={(accept) => change(c, 'PUT', accept)}
          ondelete={() => change(c, 'DELETE')}
        />
      {/each}
    </div>
  {/if}
{/if}

{#if creating && me}
  <ChallengeForm
    {me}
    running={person.running}
    {household}
    onsaved={(h) => {
      creating = false
      onchange(h)
    }}
    onclose={() => (creating = false)}
  />
{/if}

<style>
  .page,
  .compare {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem 1rem;
  }
  .title {
    margin-top: 0.5rem;
  }
  .narrow {
    max-width: 640px;
  }
  .small {
    font-size: 0.875rem;
  }
  .alone {
    display: grid;
    gap: 0.5rem;
    max-width: 640px;
  }
  .cards,
  .measures {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 380px), 1fr));
    gap: 1rem;
    align-items: start;
  }
  .measures {
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 320px), 1fr));
    align-items: stretch;
  }
  .measures section {
    display: grid;
    grid-template-rows: auto 1fr auto;
    gap: 1rem;
    min-width: 0;
  }
  .measures header {
    display: flex;
    align-items: center;
    gap: 0.6rem;
  }
  .measures header :global(svg) {
    flex: none;
    color: var(--accent);
  }
  h3 {
    font-size: 1rem;
  }
  ul {
    display: grid;
    align-content: start;
    gap: 0.75rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    grid-template-columns: 1fr auto;
    align-items: baseline;
    gap: 0.25rem 0.75rem;
  }
  .who {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  li strong {
    font-size: 1.25rem;
    letter-spacing: -0.02em;
  }
  .bar {
    position: relative;
    grid-column: 1 / -1;
    height: 12px;
    border-radius: 6px;
    background: var(--surface-2);
  }
  .bar span {
    display: block;
    height: 100%;
    border-radius: 6px 4px 4px 6px;
    transition: width 0.3s ease-out;
  }
  .bar i {
    position: absolute;
    top: -3px;
    bottom: -3px;
    width: 2px;
    margin-left: -2px;
    background: var(--text);
  }
  .range {
    display: flex;
    gap: 4px;
    padding: 4px;
    border-radius: 16px;
    background: var(--surface);
  }
  .range button {
    min-height: 44px;
    padding: 0 0.9rem;
    border: 0;
    border-radius: 12px;
    background: none;
    color: var(--muted);
  }
  .range button[aria-pressed='true'] {
    background: var(--surface-2);
    color: var(--text);
    font-weight: 600;
  }
</style>
