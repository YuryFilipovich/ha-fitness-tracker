<script lang="ts">
  import Spark from './charts/Spark.svelte'
  import { clock } from './clock.svelte'
  import type { Person } from './people'
  import { distance } from './units.svelte'
  import { when, whole, type Progress, type ProgressDay, type SensorStatus } from './progress'

  let { person, progress, day, today, status, onopen }: {
    person: Person
    progress: Progress
    day: ProgressDay
    today: string
    status?: SensorStatus
    onopen: (date: string) => void
  } = $props()

  const isToday = $derived(day.date === today)
  const steps = $derived(day.steps)
  const target = $derived(day.step_target)
  const share = $derived(target ? Math.min(1, (steps ?? 0) / target) : 0)
  const week = $derived(progress.days
      .filter((d) => d.date <= day.date)
      .slice(-7)
      .map((d) => d.steps ?? 0))
  const lastSync = $derived(progress.last_sync)
  const missing = $derived.by(() => {
    if (!isToday) return 'No steps saved for this day.'
    if (status?.condition === 'no_value') return 'The steps sensor has no value right now.'
    if (status?.condition === 'too_high') return 'The steps sensor shows more than fits in one day, so it is not saved. Choose another one in Settings.'
    if (status?.condition === 'unreachable') return 'Home Assistant does not answer right now.'
    if (status?.condition === 'waiting_restart') return 'Waiting for your phone to sync since Home Assistant restarted.'
    return 'No steps received today yet.'
  })

  /** What arrives soon after a restart is not saved, because it may be from another day. */
  const note = $derived.by(() => {
    if (steps === null && status?.condition === 'waiting_restart')
      return 'From 10 minutes after the restart, open the Home Assistant app on your phone to send your steps.'
    if (lastSync) return `Last sync ${syncTime(lastSync)}`
    return person.step_sensor ? 'The first reading can take a minute.' : 'Typed by hand'
  })

  const R = 88
  const round = 2 * Math.PI * R

  function syncTime(iso: string): string {
    const at = new Date(iso)
    const format = (o: Intl.DateTimeFormatOptions) => at.toLocaleString('en-GB', { timeZone: clock.timeZone, ...o })
    const sameDay =
      format({ dateStyle: 'short' }) ===
      new Date().toLocaleString('en-GB', { timeZone: clock.timeZone, dateStyle: 'short' })
    const time = format({ hour: '2-digit', minute: '2-digit' })
    return sameDay ? time : `${format({ day: 'numeric', month: 'short' })}, ${time}`
  }
</script>

<section data-part="steps" class="card" aria-label="Steps">
  {#if isToday && !person.step_sensor && steps === null}
    <h2>Steps</h2>
    <p class="muted">Steps are not automatic yet. Choose the steps sensor in Settings.</p>
  {:else}
    <div class={['dial', { plain: !target }]}>
      {#if target}
        <svg viewBox="0 0 200 200" aria-hidden="true">
          <circle cx="100" cy="100" r={R} class="track" />
          {#if share > 0}
            <circle cx="100" cy="100" r={R} class="fill" stroke-dasharray="{round * share} {round}" />
          {/if}
        </svg>
      {/if}
      <div class="inside">
        <strong class={{ long: (steps ?? 0) >= 100_000 }}>{steps === null ? (isToday ? '0' : '–') : whole(steps)}</strong>
        <span class="muted">steps {when(day.date, today)}</span>
      </div>
    </div>
    <p class="status">
      {#if steps === null}
        {missing}
      {:else if target && steps >= target}
        Daily target of {whole(target)} reached
      {:else if target}
        {whole(target - steps)} {isToday ? 'to go to' : 'short of'} {whole(target)}
      {/if}
      {#if day.distance_km !== null}<span class="muted">{distance(day.distance_km * 1000)} walked{person.running ? ' and run' : ''}</span>{/if}
    </p>
    {#if week.filter(Boolean).length > 1}
      <div class="week">
        <Spark values={week} colour="var(--steps)" label="Steps in the last 7 days: {week.map(whole).join(', ')}" />
        <small class="muted">{isToday ? 'Last 7 days' : 'The 7 days up to then'}</small>
      </div>
    {/if}
    {#if isToday}<small class="muted">{note}</small>{:else}
      <button type="button" class="btn" onclick={() => onopen(day.date)}>
        {steps === null ? 'Add steps' : 'Correct this day'}
      </button>
    {/if}
  {/if}
</section>

<style>
  section {
    display: grid;
    gap: 0.9rem;
    align-content: start;
  }
  .dial {
    position: relative;
    display: grid;
    place-items: center;
    width: min(100%, 230px);
    aspect-ratio: 1;
    container-type: inline-size;
    margin: 0 auto;
  }
  .dial.plain {
    width: 100%;
    aspect-ratio: auto;
    container-type: normal;
    padding: 1rem 0;
  }
  svg {
    position: absolute;
    inset: 0;
    transform: rotate(-90deg);
  }
  circle {
    fill: none;
    stroke-width: 18;
  }
  .track {
    stroke: color-mix(in oklab, var(--steps) 20%, var(--surface));
  }
  .fill {
    stroke: var(--steps);
    stroke-linecap: round;
    transition: stroke-dasharray 0.6s ease-out;
  }
  .inside {
    display: grid;
    justify-items: center;
  }
  .inside strong {
    font-size: 2.75rem;
    line-height: 1.1;
    letter-spacing: -0.04em;
  }
  /* Text inside the ring grows with the ring and not with the text size, so it always
     fits. Longer words go on a second line. */
  .dial:not(.plain) strong {
    font-size: 19cqw;
  }
  .dial:not(.plain) strong.long {
    font-size: 16cqw;
  }
  .dial:not(.plain) .inside span {
    max-width: 62cqw;
    font-size: 7cqw;
    line-height: 1.3;
    text-align: center;
  }
  .status {
    display: grid;
    font-weight: 600;
    text-align: center;
  }
  .status span {
    font-weight: 400;
    font-size: 0.9375rem;
  }
  .week {
    display: grid;
    grid-template-rows: 44px auto;
    gap: 4px;
    width: 100%;
    max-width: 180px;
    margin: 0 auto;
  }
  small {
    text-align: center;
  }

  /* On a phone the exercises matter most, so this card stays low. */
  @media (max-width: 639px) {
    section:has(.dial:not(.plain)) {
      grid-template-columns: min(8rem, 42%) minmax(0, 1fr);
      align-items: center;
      column-gap: 1.25rem;
      row-gap: 0.25rem;
    }
    .dial:not(.plain) {
      grid-row: 1 / 3;
      width: 100%;
    }
    .dial:not(.plain) .inside span {
      font-size: 10cqw;
    }
    .dial:not(.plain) ~ * {
      text-align: left;
    }
    .dial:not(.plain) ~ .week {
      display: none;
    }
  }
</style>
