<script lang="ts">
  import { clock } from './clock.svelte'
  import ExerciseLog from './exercises/ExerciseLog.svelte'
  import Icon from './Icon.svelte'
  import type { Person } from './people'
  import { plural, type Progress } from './progress'
  import StepsToday from './StepsToday.svelte'
  import Streaks from './Streaks.svelte'

  let { person, progress, onsaved }: { person: Person; progress: Progress | null; onsaved: () => void } = $props()

  const date = () =>
    new Date().toLocaleDateString('en-GB', {
      timeZone: clock.timeZone,
      weekday: 'long',
      day: 'numeric',
      month: 'long',
    })
  let today = $state(date())
</script>

<svelte:document onvisibilitychange={() => (today = date())} />

<header>
  <h1>{today}</h1>
  {#if progress?.streaks.active.current}
    <span class="streak" aria-label="Active streak: {plural(progress.streaks.active.current, 'day')}">
      <Icon name="flame" size={20} />{progress.streaks.active.current}
    </span>
  {/if}
</header>
<div class="columns">
  {#if progress}
    <div class="steps"><StepsToday {person} {progress} /></div>
    <div class="streaks"><Streaks {progress} /></div>
  {/if}
  <div class="log"><ExerciseLog personId={person.id} history={progress?.exercises} {onsaved} /></div>
</div>

<style>
  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
  }
  .streak {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.35rem 0.8rem 0.35rem 0.6rem;
    border-radius: 99px;
    background: var(--accent);
    color: var(--on-accent);
    font-weight: 700;
  }
  .columns {
    display: grid;
    gap: 1rem;
  }
  .columns > div {
    display: grid;
    min-width: 0;
  }
  @media (max-width: 639px) {
    h1 {
      font-size: 1.375rem;
    }
    .streaks {
      order: 1;
    }
  }
  /* A form that replaces the list gets the whole screen. */
  @media (max-width: 899px) {
    .columns:has(:global(.back)) > :not(.log) {
      display: none;
    }
  }
  @media (min-width: 640px) {
    .streak {
      display: none;
    }
    .columns {
      grid-template-columns: 1fr 1fr;
    }
    .log {
      grid-column: 1 / -1;
    }
  }
  @media (min-width: 1000px) {
    .columns {
      grid-template-columns: 340px minmax(0, 1fr);
      grid-template-rows: auto 1fr;
      align-items: start;
    }
    .log {
      grid-column: 2;
      grid-row: 1 / 3;
    }
    .steps,
    .streaks {
      grid-column: 1;
    }
  }
</style>
