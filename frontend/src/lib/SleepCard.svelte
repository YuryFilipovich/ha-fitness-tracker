<script lang="ts">
  import { api, explain } from './api'
  import Spark from './charts/Spark.svelte'
  import type { Person } from './people'
  import { hours, shortDate, type Progress, type ProgressDay, type SensorStatus } from './progress'

  let { person, progress, day, today, status, onsaved, onopen }: {
    person: Person
    progress: Progress
    day: ProgressDay
    today: string
    status?: SensorStatus
    onsaved: () => void
    onopen: (date: string) => void
  } = $props()

  const isToday = $derived(day.date === today)
  const nights = $derived(progress.days.filter((d) => d.date <= day.date).slice(-7))
  const others = $derived(
    progress.days.filter((d) => d.date < day.date && d.sleep_min !== null).slice(-30).map((d) => d.sleep_min!),
  )
  const compared = $derived.by(() => {
    if (day.sleep_min === null || others.length < 3) return ''
    const difference = Math.round(day.sleep_min - others.reduce((a, n) => a + n, 0) / others.length)
    if (Math.abs(difference) < 5) return 'About your usual night'
    const size = Math.abs(difference) < 60 ? `${Math.abs(difference)} min` : hours(Math.abs(difference))
    return `${size} ${difference > 0 ? 'more' : 'less'} than your usual night`
  })

  const waiting = $derived(isToday && status?.condition === 'waiting_restart' && status.value ? status.value : null)
  const missing = $derived.by(() => {
    if (!isToday) return 'No sleep saved for this night.'
    switch (status?.condition) {
      case 'waiting_night':
        return `Your phone reports ${hours(status.value ?? 0)} so far. It is saved once the night is over.`
      case 'no_value':
        return 'The sleep sensor has no value right now. Your phone may have no sleep recorded lately.'
      case 'too_high':
        return 'The sleep sensor shows more than 24 hours, so it is not saved. Choose another one in Settings.'
      case 'unreachable':
        return 'Home Assistant does not answer right now.'
      case 'unread':
        return 'The first reading can take a minute.'
      case 'saved':
        return status.day && status.day !== day.date
          ? `Nothing new since the night to ${shortDate(status.day)}.`
          : 'No sleep recorded for last night.'
    }
    return 'No sleep received for last night yet.'
  })

  let busy = $state(false)
  let error = $state('')

  /** Only the person can say which night a value from before a restart belongs to. */
  async function keep(minutes: number) {
    busy = true
    error = ''
    try {
      await api(`api/people/${person.id}/days/${day.date}`, { method: 'PUT', body: { sleep_min: minutes } })
      onsaved()
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }
</script>

<section data-part="sleep" class="card" aria-label="Sleep">
  <div>
    <h2>Sleep</h2>
    <p class="muted small">{isToday ? 'Last night' : `The night to ${shortDate(day.date)}`}</p>
  </div>
  {#if day.sleep_min !== null}
    <div>
      <p class="figure">{hours(day.sleep_min)}</p>
      {#if compared}<p class="muted small">{compared}</p>{/if}
    </div>
  {:else if waiting}
    <p>
      The sensor shows <strong>{hours(waiting)}</strong>, but Home Assistant has restarted since, so it is not certain which
      night this was. It is saved by itself after the next sync.
    </p>
    <button type="button" class="btn" disabled={busy} onclick={() => keep(waiting)}>It was last night, save it</button>
  {:else}
    <p class="muted">{missing}</p>
    {#if !isToday}
      <button type="button" class="btn" onclick={() => onopen(day.date)}>Add sleep</button>
    {/if}
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if nights.filter((d) => d.sleep_min !== null).length > 1}
    <div class="week">
      <Spark
        values={nights.map((d) => d.sleep_min ?? 0)}
        colour="var(--sleep)"
        label="Sleep in the last {nights.length} nights: {nights.map((d) => (d.sleep_min === null ? 'no data' : hours(d.sleep_min))).join(', ')}"
      />
      <small class="muted">{isToday ? 'Last 7 nights' : 'The 7 nights up to then'}</small>
    </div>
  {/if}
</section>

<style>
  section {
    display: grid;
    align-content: start;
    gap: 0.75rem;
  }
  .small {
    font-size: 0.875rem;
  }
  .week {
    display: grid;
    grid-template-rows: 44px auto;
    gap: 4px;
    max-width: 180px;
  }
</style>
