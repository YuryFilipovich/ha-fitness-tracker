<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from './api'
  import DaySwitch from './exercises/DaySwitch.svelte'
  import ExerciseLog from './exercises/ExerciseLog.svelte'
  import { addDays } from './exercises/log'
  import Icon from './Icon.svelte'
  import type { Island } from './island/island'
  import { need, parts } from './parts.svelte'
  import ReadyCard from './ReadyCard.svelte'
  import type { Journeys } from './journey/journey'
  import JourneyCard from './journey/JourneyCard.svelte'
  import WeekGoals from './goals/WeekGoals.svelte'
  import type { Person } from './people'
  import DayRuns from './running/DayRuns.svelte'
  import { dayName, plural, shortDate, whole, type Progress, type ProgressDay, type SensorStatus } from './progress'
  import SleepCard from './SleepCard.svelte'
  import StepsToday from './StepsToday.svelte'
  import Streaks from './Streaks.svelte'
  import type { Weekly } from './weekly/weekly'

  let { person, progress, refreshes, weekly, journeys, island, onjourney, onisland, onweek, onwrapped, onsaved, onopen, onoff }: {
    person: Person
    progress: Progress | null
    /** Goes up with every refresh, also when `progress` stayed the same. */
    refreshes: number
    weekly: Weekly | null
    journeys: Journeys | null
    /** Null for someone who does not want one. */
    island: Island | null
    onjourney: () => void
    onisland: () => void
    onweek: () => void
    /** Opens Wrapped, once there is one. */
    onwrapped?: () => void
    onsaved: () => void
    /** Opens a past day for correction. */
    onopen: (date: string) => void
    /** Opens the days off, starting with a date. */
    onoff: (date: string) => void
  } = $props()

  let log = $state<ExerciseLog>()
  $effect(() => {
    if (island) void need('islandCard')
  })
  // Everything on this screen follows one day. The exercise list decides when it changes.
  let shown = $state<{ date: string; today: string; busy: boolean } | null>(null)

  // The graphs reach back to January. An older day is read by itself.
  let older = $state<ProgressDay | null>(null)
  let olderError = $state('')
  $effect(() => {
    const date = shown?.date
    if (untrack(() => older?.date) !== date) older = null // else it stays until the new answer is there
    olderError = ''
    if (!date || !progress || date >= progress.days[0].date) return
    let stale = false
    api<ProgressDay>(`api/people/${person.id}/progress/${date}`).then(
      (got) => {
        if (!stale) older = got
      },
      (err) => {
        if (!stale) olderError = explain(err)
      },
    )
    return () => (stale = true)
  })
  /** The year of a fresh Wrapped, from 15 December until the end of January. Later it waits under Progress. */
  const wrappedNews = $derived.by(() => {
    const [year, month] = (progress?.today ?? '').split('-').map(Number)
    return month === 12 && progress!.today.slice(8) >= '15' ? year : month === 1 ? year - 1 : 0
  })
  const day = $derived(progress?.days.find((d) => d.date === shown?.date) ?? older)

  // Read again with every refresh of the graphs, so a waiting value clears by itself.
  let sensors = $state<Partial<Record<'steps' | 'sleep', SensorStatus>>>({})
  $effect(() => {
    if (!refreshes || !progress) return
    let stale = false
    api<typeof sensors>(`api/people/${person.id}/sensor-status`).then(
      (got) => {
        if (!stale) sensors = got
      },
      () => {
        if (!stale) sensors = {} // the hints are extra, the values themselves are shown anyway
      },
    )
    return () => (stale = true)
  })
</script>

{#snippet runs(date: string, today: string)}
  <DayRuns personId={person.id} {date} {today} {onsaved} />
{/snippet}

<header>
  <h1>{shown ? dayName(shown.date) : 'Today'}</h1>
  {#if progress?.streaks.active.current}
    <span class="streak" aria-label="Active streak: {plural(progress.streaks.active.current, 'day')}">
      <Icon name="flame" size={20} />{whole(progress.streaks.active.current)}
    </span>
  {/if}
</header>
{#if shown}
  <div class="switch">
    <DaySwitch date={shown.date} today={shown.today} disabled={shown.busy} onchange={(date) => log?.show(date)} />
  </div>
{/if}
{#if day?.off}
  <p class="off"><Icon name="pause" size={20} />
    {day.target_met || day.exercised ? 'Marked as a day off. You were active, so it still counts.' : 'Marked as a day off, so your streaks are paused.'}
  </p>
{/if}
{#if onwrapped && wrappedNews}
  <ReadyCard part="wrapped-ready" title="Your {wrappedNews} Wrapped is ready" about="The year in cards, to keep or share" onopen={onwrapped} />
{/if}
{#if weekly?.ready && !weekly.seen}
  <ReadyCard part="week-ready" title="Your week is ready" about="{shortDate(weekly.ready)} – {shortDate(addDays(weekly.ready, 6))}" onopen={onweek} />
{/if}
{#if olderError}<p class="error" role="alert">{olderError}</p>{/if}
<div class={['columns', { sleeps: person.sleep_sensor }]}>
  {#if progress && day && shown}
    <div class="steps"><StepsToday {person} {progress} {day} today={shown.today} status={sensors.steps} {onopen} /></div>
    {#if person.sleep_sensor}
      <div class="sleep">
        <SleepCard {person} {progress} {day} today={shown.today} status={sensors.sleep} {onsaved} {onopen} />
      </div>
    {/if}
  {/if}
  {#if progress}
    <div class="streaks">
      {#if island && parts.islandCard}<parts.islandCard {person} {island} onopen={onisland} />{/if}
      {#if journeys?.on}<JourneyCard person={person.id} data={journeys} onopen={onjourney} />{/if}
      <Streaks {progress} onoff={person.days_off ? () => onoff(shown?.date ?? progress!.today) : undefined} />
    </div>
  {/if}
  <div class="log">
    {#if shown}
      <WeekGoals personId={person.id} date={shown.date} today={shown.today} {refreshes} onopen={(slug) => log?.edit(slug)} />
    {/if}
    <ExerciseLog
      bind:this={log}
      personId={person.id}
      history={progress?.exercises}
      today={progress?.today}
      {onsaved}
      onday={(d) => (shown = d)}
      more={person.running ? runs : undefined}
    />
  </div>
</div>

<style>
  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
  }
  .streak {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.35rem 0.8rem 0.35rem 0.6rem;
    border-radius: 99px;
    background: var(--accent);
    color: var(--on-accent);
    font-weight: 700;
  }
  .off {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    color: var(--muted);
  }
  .off > :global(svg) {
    flex: none;
  }
  .columns {
    display: grid;
    gap: 1rem;
  }
  .columns > div {
    display: grid;
    min-width: 0;
  }
  .log,
  .streaks {
    align-content: start;
    gap: 1rem;
  }
  @media (max-width: 639px) {
    h1 {
      font-size: 1.375rem;
    }
    .sleep,
    .streaks {
      order: 1;
    }
  }
  @media (min-width: 720px) {
    .switch {
      max-width: 420px;
    }
  }
  /* A form that replaces the list gets the whole screen. */
  @media (max-width: 899px) {
    .columns:has(:global(.back)) > :not(.log),
    .columns:has(:global(.back)) :global([data-part='weekly-goals']) {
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
    .sleeps .steps {
      grid-row: span 2;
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
      grid-row: 1 / 4;
    }
    .sleeps .steps {
      grid-row: auto;
    }
    .sleeps {
      grid-template-rows: auto auto 1fr;
    }
    .steps,
    .sleep,
    .streaks {
      grid-column: 1;
    }
  }
</style>
