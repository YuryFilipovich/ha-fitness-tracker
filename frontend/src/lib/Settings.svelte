<script module lang="ts">
  const sections = [
    { id: 'features', name: 'Features' },
    { id: 'exercises', name: 'Exercises' },
    { id: 'reminders', name: 'Reminders' },
    { id: 'people', name: 'People' },
    { id: 'app', name: 'App' },
  ] as const
  export type Section = (typeof sections)[number]['id']
</script>

<script lang="ts">
  import { api } from './api'
  import PersonForm from './PersonForm.svelte'
  import BodySwitch from './body/BodySwitch.svelte'
  import ExerciseSettings from './exercises/ExerciseSettings.svelte'
  import GoalSettings from './goals/GoalSettings.svelte'
  import type { Household } from './household/household'
  import HomeSettings from './home/HomeSettings.svelte'
  import OwnCss from './customcss/OwnCss.svelte'
  import type { Journeys } from './journey/journey'
  import JoinSwitch from './household/JoinSwitch.svelte'
  import JourneySwitch from './journey/JourneySwitch.svelte'
  import ImportCard from './importer/ImportCard.svelte'
  import { visible, type Me, type Person } from './people'
  import SettingSwitch from './SettingSwitch.svelte'
  import Tabs from './Tabs.svelte'
  import UnitSettings from './UnitSettings.svelte'
  import type { Weekly } from './weekly/weekly'

  let {
    section = $bindable(),
    people,
    me,
    person,
    household,
    weekly,
    journeys,
    onhousehold,
    onweekly,
    onjourneys,
    onexercises,
    onsaved,
    onlink,
  }: {
    /** The open page. */
    section: Section
    people: Person[]
    me: Me
    /** The person shown in the app. */
    person: Person
    household: Household | null
    weekly: Weekly | null
    journeys: Journeys | null
    onhousehold: (h: Household) => void
    onweekly: (w: Weekly) => void
    onjourneys: (j: Journeys) => void
    /** The person's list of exercises changed. */
    onexercises: () => void
    /** A person is new or was changed. */
    onsaved: (p: Person) => void
    onlink: (id: number) => void
  } = $props()

  /** Goes up when the list of exercises changed, so that the weekly goals follow. */
  let listed = $state(0)
  let editing = $state<number | 'new' | null>(null)
  const mine = $derived(people.find((p) => p.id === me.person_id))

  /** Saves one switch of the person. */
  async function turn(path: string, body: object, change: Partial<Person>) {
    await api(`api/people/${person.id}/${path}`, { method: 'PUT', body })
    onsaved({ ...person, ...change })
  }

  function saved(p: Person) {
    editing = null
    onsaved(p)
  }
</script>

<h1>Settings</h1>
<Tabs label="Pages of Settings" tabs={sections} open={section} needed="app" onopen={(id) => (section = id)} />

{#key person.id}
  {#if section === 'features'}
    <h2>What {person.name} uses</h2>
    <div class="group">
      <SettingSwitch
        part="running-switch"
        title="Running"
        about="Runs, races and pace, under Progress and on Today. Saved runs are kept when it is off."
        on={person.running}
        save={(running) => turn('running', { running }, { running })}
      />
      {#if journeys}<JourneySwitch {person} data={journeys} onchange={onjourneys} />{/if}
      {const may = $derived(household?.may_change ?? true)}
      <SettingSwitch
        part="island-switch"
        title="Island of the year"
        about={may ? 'An island that grows from 1 January with what you do. Switching it off loses nothing.' : `This profile belongs to another login, so only ${person.name} can change this.`}
        on={person.island}
        disabled={!may}
        save={(on) => turn('island', { on }, { island: on })}
      />
      {#if household}<JoinSwitch {person} {household} onchange={onhousehold} />{/if}
      <SettingSwitch
        part="days-off-switch"
        title="Rest, sick and holiday days"
        about="A button under your streak marks days that pause it. Marked days still count as such when it is off."
        on={person.days_off}
        save={(days_off) => turn('days-off-shown', { days_off }, { days_off })}
      />
      <BodySwitch {person} {me} />
    </div>
  {:else if section === 'exercises'}
    <h2>Exercises of {person.name}</h2>
    <ExerciseSettings {person} onchange={() => { listed++; onexercises() }} />
    <GoalSettings {person} exercises={listed} onchange={onexercises} />
  {:else if section === 'reminders'}
    <h2>Reminders for {person.name}</h2>
    {#if weekly}<HomeSettings {person} {weekly} {onweekly} />{/if}
  {:else if section === 'people'}
    <h2>People</h2>
    {#each people as p (p.id)}
      {#if editing === p.id}
        <PersonForm person={p} onsaved={saved} oncancel={() => (editing = null)} />
      {:else}
        <div data-part="person" class="card person">
          <span class="dot" style:background={visible(p.colour)}></span>
          <div class="about">
            <strong>{p.name}</strong>
            <small class="muted">
              {p.step_goal ? `${p.step_goal.toLocaleString('en-GB')} steps in ${p.goal_year}` : 'No step goal'}
              · {p.step_sensor ? 'steps are automatic' : 'no steps sensor yet'}
            </small>
          </div>
          <button class="btn" onclick={() => (editing = p.id)} aria-label="Edit {p.name}">Edit</button>
        </div>
      {/if}
    {/each}
    {#if editing === 'new'}
      <PersonForm onsaved={saved} oncancel={() => (editing = null)} />
    {:else}
      <button class="btn" onclick={() => (editing = 'new')}>Add a person</button>
    {/if}

    <h2 class="next">This login</h2>
    <div data-part="login" class="card login">
      {#if me.user}
        <p>
          Home Assistant says you are <strong>{me.user.name || 'a user without a name'}</strong>.
          {mine ? `The app opens on ${mine.name}.` : 'This login is not linked to a person yet.'}
        </p>
      {:else}
        <p>Home Assistant did not say who is logged in, so this device remembers the person you choose.</p>
      {/if}
      <label for="link">Open the app as</label>
      <select id="link" value={me.person_id ?? ''} onchange={(e) => onlink(Number(e.currentTarget.value))}>
        {#if !mine}<option value="" disabled>Choose a person</option>{/if}
        {#each people as p (p.id)}<option value={p.id}>{p.name}</option>{/each}
      </select>
    </div>
  {:else}
    <h2>Units</h2>
    {#if mine}<UnitSettings owner={mine} onchange={onsaved} />{/if}

    <h2 class="next">Records of {person.name}</h2>
    <div data-part="export" class="card login">
      <p>
        Everything saved for {person.name}, as CSV files in one zip. In Excel, open them with <strong>Data &gt; From Text/CSV</strong>.
      </p>
      <a class="btn" href="api/people/{person.id}/export" download>Download {person.name}’s records</a>
    </div>
    <ImportCard {person} {me} onchange={onexercises} />

    <h2 class="next">Look</h2>
    <OwnCss owner={mine?.name ?? ''} />
  {/if}
{/key}

<style>
  /* Switches that belong together share one card. */
  .group {
    display: grid;
    padding: 0 1.25rem;
    border-radius: var(--radius);
    background: var(--surface);
  }
  .group > :global(.card) {
    padding: 1rem 0;
    border-radius: 0;
    background: none;
  }
  .group > :global(.card + .card) {
    border-top: 1px solid var(--line);
  }
  .person {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }
  .dot {
    flex: none;
    width: 14px;
    height: 14px;
    border-radius: 50%;
  }
  .about {
    overflow-wrap: anywhere;
    flex: 1;
    min-width: 0;
    display: grid;
  }
  .next {
    margin-top: 1rem;
  }
  .login {
    display: grid;
    gap: 0.75rem;
  }
  a.btn {
    overflow-wrap: anywhere;
    color: inherit;
    text-decoration: none;
  }
  label {
    font-weight: 600;
  }
</style>
