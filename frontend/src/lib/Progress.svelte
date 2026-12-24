<script lang="ts">
  import Bars, { type Bar } from './charts/Bars.svelte'
  import Heatmap from './charts/Heatmap.svelte'
  import Pace from './charts/Pace.svelte'
  import Spark from './charts/Spark.svelte'
  import Badges from './Badges.svelte'
  import BodyCard from './body/BodyCard.svelte'
  import Icon from './Icon.svelte'
  import {
    amount,
    buckets,
    compact,
    dateIn,
    hours,
    longDate,
    plural,
    summarise,
    whole,
    type ExerciseHistory,
    type How,
    type Progress,
    type ProgressDay,
    type Range,
  } from './progress'
  import { barUnit, formatAmount, formatTotal } from './exercises/log'
  import { decimals, distance as distanceText, inDistance, units } from './units.svelte'
  import Streaks from './Streaks.svelte'

  let { personId, own, progress, sleep: tracksSleep, onweek, onopen, onoff }: {
    personId: number
    /** The person's own login is looking, so measurements may be shown. */
    own: boolean
    progress: Progress
    /** Without a sleep sensor, sleep is left out. */
    sleep: boolean
    /** Opens the weekly summary, if there is one. */
    onweek?: () => void
    onopen: (date: string) => void
    /** Opens the days off, for someone who uses them. */
    onoff?: () => void
  } = $props()

  const ranges: { id: Range; name: string; long: string }[] = [
    { id: 'days', name: '30 days', long: 'in the last 30 days' },
    { id: 'weeks', name: '12 weeks', long: 'in the last 12 weeks' },
    { id: 'months', name: 'This year', long: 'this year' },
  ]
  let range = $state<Range>('days')
  const span = $derived(ranges.find((r) => r.id === range)!.long)
  const list = $derived(buckets(range, progress.today))
  const goal = $derived(progress.goal)
  const untilStart = $derived(
    goal ? Math.round((Date.parse(`${goal.year}-01-01`) - Date.parse(progress.today)) / 86_400_000) : 0,
  )
  const thisYear = $derived(
    progress.days.filter((d) => d.date.startsWith(progress.today.slice(0, 4))).reduce((a, d) => a + (d.steps ?? 0), 0),
  )

  const whole30 = $derived({ from: list[0].from, to: progress.today, label: '', title: '' })

  /** Only the days that the bars stand for, because every bar looks through all of them. */
  const shownDays = $derived(progress.days.filter((d) => d.date >= list[0].from))

  function bars(value: (d: ProgressDay) => number | null, how: How): Bar[] {
    return list.map((b) => {
      const t = summarise(b, shownDays, value, how, progress.today)
      const note =
        range === 'days' || t.value === null
          ? undefined
          : how === 'average'
            ? `a day, from ${plural(t.count, 'day')}`
            : how === 'nights'
              ? `a night, from ${plural(t.count, 'night')}`
              : `on ${plural(t.count, 'day')}`
      return { label: b.label, title: b.title, value: t.value, note }
    })
  }
  const total = (value: (d: ProgressDay) => number | null, how: How) =>
    summarise(whole30, shownDays, value, how, progress.today).value ?? 0

  const steps = (d: ProgressDay) => d.steps
  const distance = (d: ProgressDay) => (d.distance_km === null ? null : inDistance(d.distance_km * 1000))
  const sleep = (d: ProgressDay) => d.sleep_min
  const shownDistance = (n: number) => `${decimals(n, 1)} ${units.distance}`
  const of = (x: ExerciseHistory) => (d: ProgressDay) => x.days[d.date] ?? null
  /** For the graph, so that its lines are round numbers of what is shown. */
  const ofShown = (x: ExerciseHistory) => (d: ProgressDay) => {
    const n = of(x)(d)
    return n === null ? null : n / barUnit(x.unit)
  }

  // Starts on the exercise logged most often in the shown days.
  let chosen = $state<string | null>(null)
  const exercise = $derived(
    progress.exercises.find((x) => x.slug === chosen) ??
      [...progress.exercises].sort((a, b) => Object.keys(b.days).length - Object.keys(a.days).length)[0],
  )

  const status = $derived.by(() => {
    if (!goal?.started) return null
    const days = Math.abs(goal.days_ahead).toLocaleString('en-GB')
    if (goal.status === 'on_track') return { text: 'On track', icon: 'check' as const, good: true }
    if (goal.status === 'ahead') return { text: `Ahead by ${days} days`, icon: 'up' as const, good: true }
    return { text: `Behind by ${days} days`, icon: 'down' as const, good: false }
  })

  const records = $derived([
    ...(progress.records.steps
      ? [{ name: 'Most steps in a day', value: whole(progress.records.steps.value), date: dateIn(progress.records.steps.date, progress.today), colour: 'var(--steps)' }]
      : []),
    ...(progress.records.distance
      ? [{ name: 'Longest distance in a day', value: distanceText(progress.records.distance.value * 1000), date: dateIn(progress.records.distance.date, progress.today), colour: 'var(--steps)' }]
      : []),
    ...progress.exercises.flatMap((x) => [
      ...(x.best_set
        ? [{ name: `${x.name}, ${x.unit === 'weight' ? 'heaviest' : 'best'} set`, value: amount(x.best_set.value, x), date: dateIn(x.best_set.date, progress.today), colour: 'var(--exercise)' }]
        : []),
      ...(x.best_day
        ? [{ name: `${x.name}, best day`, value: amount(x.best_day.value, x), date: dateIn(x.best_day.date, progress.today), colour: 'var(--exercise)' }]
        : []),
    ]),
  ])
</script>

<div class="top">
  <h1>Progress</h1>
  {#if onweek}<button type="button" class="btn" onclick={onweek}>Weekly summary</button>{/if}
</div>

<div class="grid">
  <section data-part="goal" class="card goal" aria-label="Step goal">
    {#if goal}
      <header>
        <div>
          <h2>{whole(goal.target)} steps in {goal.year}</h2>
          <p class="hero">
            {goal.started ? `${(Math.floor((goal.done * 1000) / goal.target) / 10).toFixed(1)}%` : `Starts in ${plural(untilStart, 'day')}`}
          </p>
        </div>
        {#if status}
          <span class={['pill', { good: status.good }]}><Icon name={status.icon} size={18} />{status.text}</span>
        {/if}
      </header>
      {#if goal.started}
        <Pace {goal} days={progress.days} today={progress.today} />
      {:else}
        <p class="wait muted">
          An even pace is {whole(goal.daily_target)} steps a day. Until then, this target already counts for your streaks,
          but your steps do not count towards the goal.
        </p>
      {/if}
      {#if goal.started}<dl>
        <div><dt>Done up to yesterday</dt><dd>{whole(goal.done)}</dd></div>
        <div><dt>Needed per day</dt><dd>{whole(goal.needed_per_day)}</dd></div>
        {#if goal.reached}
          <div><dt>Goal reached on</dt><dd>{longDate(goal.reached)}</dd></div>
        {:else}
          <div><dt>Finish at this pace</dt><dd>{goal.finish ? longDate(goal.finish) : 'Not known yet'}</dd></div>
        {/if}
      </dl>{/if}
    {:else}
      {#if thisYear}
        <h2>Steps in {progress.today.slice(0, 4)}</h2>
        <p class="hero">{whole(thisYear)}</p>
      {:else}
        <h2>Step goal</h2>
      {/if}
      <p class="wait muted">No step goal for this year. You can set one in Settings, under Edit.</p>
    {/if}
  </section>

  <div class="streaks"><Streaks {progress} {onoff} /></div>

  <section data-part="active-days" class="card wide" aria-label="Active days">
    <h2>Active days in {progress.today.slice(0, 4)}</h2>
    <Heatmap days={progress.days} today={progress.today} hasGoal={goal !== null} {onopen} />
  </section>

  <div class="range wide" role="group" aria-label="Period">
    {#each ranges as r}
      <button type="button" aria-pressed={range === r.id} onclick={() => (range = r.id)}>{r.name}</button>
    {/each}
  </div>

  <div class="half">
    <Bars
      title="Steps"
      figure={whole(total(steps, 'average'))}
      caption="a day on average {span}"
      bars={bars(steps, 'average')}
      colour="var(--steps)"
      format={whole}
      axis={compact}
      target={goal ? { value: goal.daily_target, name: `Target ${whole(goal.daily_target)}` } : undefined}
      empty="Your steps appear here after the first sync from your phone."
    />
  </div>
  <div class={tracksSleep ? 'quarter' : 'half'}>
    <Bars
      title="Distance"
      figure={shownDistance(total(distance, 'sum'))}
      caption={span}
      bars={bars(distance, 'sum')}
      colour="var(--steps)"
      format={shownDistance}
      axis={(n) => compact(n)}
      empty="Distance appears here once its sensor is chosen in Settings."
    />
  </div>
  {#if tracksSleep}
    <div class="quarter">
      <Bars
        title="Sleep"
        figure={hours(total(sleep, 'nights'))}
        caption="a night on average {span}"
        bars={bars(sleep, 'nights')}
        colour="var(--sleep)"
        format={hours}
        axis={(n) => `${+(n / 60).toFixed(1)} h`}
        kind="minutes"
        empty="Your sleep appears here after the first night."
      />
    </div>
  {/if}

  <div class={["exercises wide", { long: progress.exercises.length > 15 }]}>
    <div class={["tiles", { few: progress.exercises.length < 4, many: progress.exercises.length > 8 }]} role="group" aria-label="Exercise">
      {#each progress.exercises as x (x.slug)}
        {const sum = $derived(total(of(x), 'sum'))}
        {const values = $derived(bars(of(x), 'sum').map((b) => b.value ?? 0))}
        <button type="button" aria-pressed={x === exercise} onclick={() => (chosen = x.slug)}>
          <span>{x.name}</span>
          <strong class={{ none: !sum }}>{sum ? amount(sum, x) : '–'}</strong>
          <span class="mini" aria-hidden="true"><Spark {values} colour="var(--exercise)" label="" /></span>
        </button>
      {/each}
    </div>
    {#if exercise}
      <Bars
        title={exercise.name}
        figure={amount(total(of(exercise), 'sum'), exercise) + (exercise.unit === 'reps' && !exercise.count_name ? ' reps' : '')}
        caption={`${exercise.unit === 'seconds' && total(of(exercise), 'sum') < 3600 ? 'minutes ' : exercise.unit === 'weight' ? 'lifted ' : ''}${span}`}
        bars={bars(ofShown(exercise), 'sum')}
        colour="var(--exercise)"
        format={(n) => amount(n * barUnit(exercise.unit), exercise)}
        axis={(n) => (exercise.unit === 'seconds' ? formatTotal(n, exercise) : formatAmount(n * barUnit(exercise.unit), exercise.unit))}
        kind={exercise.unit === 'seconds' ? 'seconds' : exercise.unit === 'reps' || exercise.unit === 'metres' ? 'whole' : 'number'}
        empty="Nothing logged {span}. Log it on Today and it appears here."
        height={220}
        fill
      />
    {/if}
  </div>

  {#if own}<div class="wide body"><BodyCard {personId} today={progress.today} /></div>{/if}

  <section data-part="records" class="card wide" aria-label="Records">
    <h2>Records</h2>
    {#if records.length}
      <ul>
        {#each records as r}
          <li>
            <i style:background={r.colour}></i>
            <span>{r.name}</span>
            <strong>{r.value}</strong>
            <small class="muted">{r.date}</small>
          </li>
        {/each}
      </ul>
    {:else}
      <p class="muted">Your best days and sets are collected here from the first entry.</p>
    {/if}
  </section>

  <div class="wide"><Badges {personId} {progress} /></div>
</div>

<style>
  .top {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem 1rem;
  }
  .grid {
    display: grid;
    gap: 1rem;
  }
  .grid > * {
    display: grid;
    min-width: 0;
  }
  /* Without measurements the card is empty and must not leave a gap. */
  .body:empty,
  .body:not(:has(*)) {
    display: none;
  }
  section.card {
    gap: 1rem;
    align-content: start;
  }
  header {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: start;
    gap: 0.75rem;
  }
  .hero {
    font-size: 3.25rem;
    font-weight: 700;
    line-height: 1.1;
    letter-spacing: -0.04em;
  }
  .pill {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.4rem 0.9rem 0.4rem 0.65rem;
    border-radius: 99px;
    background: var(--surface-2);
    font-weight: 600;
  }
  .pill.good :global(svg) {
    color: var(--good);
  }
  .pill:not(.good) :global(svg) {
    color: var(--accent);
  }
  .wait {
    max-width: 46ch;
  }
  dl {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
    gap: 0.75rem;
    margin: 0;
  }
  dt {
    color: var(--muted);
    font-size: 0.875rem;
  }
  dd {
    margin: 0;
    font-size: 1.25rem;
    font-weight: 700;
    letter-spacing: -0.02em;
  }
  .range {
    grid-auto-flow: column;
    justify-self: start;
    gap: 4px;
    margin-top: 0.5rem;
    padding: 4px;
    border-radius: 16px;
    background: var(--surface);
  }
  .range button {
    min-height: 44px;
    padding: 0 1.1rem;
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
  .exercises {
    gap: 1rem;
  }
  .tiles {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem;
    min-width: 0;
  }
  .tiles button {
    overflow-wrap: anywhere;
    display: grid;
    align-content: space-between;
    gap: 0.25rem;
    min-width: 0;
    padding: 0.9rem 1rem;
    border: 2px solid transparent;
    border-radius: 16px;
    background: var(--surface);
    text-align: left;
  }
  .tiles button[aria-pressed='true'] {
    border-color: var(--exercise);
  }
  .tiles strong {
    font-size: 1.375rem;
    letter-spacing: -0.02em;
  }
  .tiles strong.none {
    color: var(--muted);
  }
  .mini {
    height: 28px;
  }
  ul {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 340px), 1fr));
    column-gap: 2.5rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    overflow-wrap: anywhere;
    display: grid;
    grid-template-columns: auto 1fr auto 3.5rem;
    align-items: center;
    gap: 0.75rem;
    min-height: 44px;
    border-bottom: 1px solid var(--line);
  }
  li small {
    text-align: right;
  }
  i {
    width: 10px;
    height: 10px;
    border-radius: 3px;
  }
  @media (min-width: 720px) {
    .grid {
      grid-template-columns: repeat(4, minmax(0, 1fr));
    }
    .wide,
    .goal,
    .streaks,
    .half {
      grid-column: 1 / -1;
    }
    .quarter {
      grid-column: span 2;
    }
    .tiles {
      grid-template-columns: repeat(4, minmax(0, 1fr));
    }
  }
  @media (min-width: 1000px) {
    .goal {
      grid-column: 1 / 4;
    }
    .streaks {
      grid-column: 4;
    }
    .half {
      grid-column: span 2;
    }
    .quarter {
      grid-column: span 1;
    }
    .exercises {
      grid-template-columns: 1fr 1fr;
    }
    /* The graph is as tall as the list beside it, so both scroll as one. Only
       beside more than five rows does it stop growing and stay in view instead. */
    .long > :global(:last-child) {
      position: sticky;
      top: 5rem;
      max-height: clamp(24rem, calc(100vh - 6rem), 42rem);
    }
    .tiles {
      grid-template-columns: 1fr 1fr;
    }
    .tiles.few {
      grid-template-columns: 1fr;
    }
    .tiles.many {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }
    .tiles button {
      max-height: 12rem;
    }
  }
  @media (min-width: 1000px) and (max-width: 1240px) {
    .goal {
      grid-column: 1 / 4;
    }
    .grid {
      grid-template-columns: repeat(3, minmax(0, 1fr)) 320px;
    }
    .half {
      grid-column: 1 / -1;
    }
    .quarter {
      grid-column: span 2;
    }
  }
</style>
