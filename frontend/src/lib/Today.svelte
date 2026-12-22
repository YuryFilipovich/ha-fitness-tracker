<script lang="ts">
  import ExerciseLog from './exercises/ExerciseLog.svelte'
  import type { Person } from './people'
  import type { Progress } from './progress'
  import StepsToday from './StepsToday.svelte'
  import Streaks from './Streaks.svelte'

  let { person, progress, onsaved }: { person: Person; progress: Progress | null; onsaved: () => void } = $props()

  const date = () =>
    new Date().toLocaleDateString('en-GB', {
      timeZone: 'Europe/Warsaw',
      weekday: 'long',
      day: 'numeric',
      month: 'long',
    })
  let today = $state(date())
</script>

<svelte:document onvisibilitychange={() => (today = date())} />

<h1>{today}</h1>
<div class="columns">
  {#if progress}
    <div class="steps"><StepsToday {person} {progress} /></div>
    <div class="streaks"><Streaks {progress} /></div>
  {/if}
  <div class="log"><ExerciseLog personId={person.id} history={progress?.exercises} {onsaved} /></div>
</div>

<style>
  .columns {
    display: grid;
    gap: 1rem;
  }
  .columns > div {
    display: grid;
    min-width: 0;
  }
  @media (min-width: 640px) {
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
