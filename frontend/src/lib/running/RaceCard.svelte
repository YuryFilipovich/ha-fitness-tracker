<script lang="ts">
  import { addDays } from '../exercises/log'
  import { longDate, plural, shortDate } from '../progress'
  import Icon from '../Icon.svelte'
  import { distance, distanceNumber, factorOf, inDistance, units } from '../units.svelte'
  import { clockTime, daysBetween, estimate, longest, paceOf, resultOf, type Race, type Run } from './running'

  let { race, runs, today, onedit }: { race: Race; runs: Run[]; today: string; onedit: () => void } = $props()

  const days = $derived(daysBetween(today, race.date))
  const result = $derived(resultOf(race, runs))
  const best = $derived(longest(runs))
  const share = $derived(best ? Math.min(1, best.distance_m / race.distance_m) : 0)
  const guess = $derived(estimate(runs, race.distance_m, today))

  const weeks = $derived.by(() => {
    if (days < 7) return ''
    const rest = days % 7
    return `${plural(Math.floor(days / 7), 'week')}${rest ? ` and ${plural(rest, 'day')}` : ''}`
  })

  // The road from the start to the finish, with a dot where each run of the last 12 weeks ended.
  const recent = $derived(runs.filter((r) => r.date > addDays(today, -84)))
  let width = $state(0)
  const height = 86
  const left = 10
  const right = 26
  const x = $derived((metres: number) => left + (width - left - right) * Math.min(1, metres / race.distance_m))
  const marks = $derived.by(() => {
    const total = inDistance(race.distance_m)
    const step = total > 30 ? 10 : total > 12 ? 5 : total > 6 ? 2 : 1
    return Array.from({ length: Math.ceil(total / step) }, (_, i) => i * step).filter((n) => total - n > step * 0.45)
  })
</script>

<section data-part="race" class="card" aria-label="Next race">
  <header>
    <div>
      <h2>{race.name}</h2>
      <p class="muted">{longDate(race.date)} · {distance(race.distance_m)}</p>
    </div>
    <button type="button" class="btn" aria-label="Edit {race.name}" onclick={onedit}>Edit</button>
  </header>

  {#if result}
    <div>
      <p class="hero">{clockTime(result.seconds)}</p>
      <p class="muted">Finished, at {clockTime(paceOf(result))} per {units.distance}. Well done!</p>
    </div>
  {:else if days > 0}
    <div>
      <p class="hero">{plural(days, 'day')}</p>
      <p class="muted">{weeks ? `${weeks} to go` : 'to go'}</p>
    </div>
  {:else if days === 0}
    <div>
      <p class="hero">Race day</p>
      <p class="muted">Good luck! Log the run afterwards and your result appears here.</p>
    </div>
  {:else}
    <div>
      <p class="hero">{plural(-days, 'day')} ago</p>
      <p class="muted">Log the run on {shortDate(race.date)} to keep your result here.</p>
    </div>
  {/if}

  <div class="road" bind:clientWidth={width}>
    <svg {width} {height} role="img" aria-label="Longest run {distanceNumber(best?.distance_m ?? 0)} of {distance(race.distance_m)}">
      <line class="lane" x1={left} x2={width - right} y1="44" y2="44" />
      {#if best}<line class="done" x1={left} x2={x(best.distance_m)} y1="44" y2="44" />{/if}
      {#each recent as r (r.id)}
        <circle class="run" cx={x(r.distance_m)} cy="44" r="3" />
      {/each}
      {#each marks as n}
        <text x={x(n * factorOf(units.distance))} y="76" text-anchor="middle">{n}</text>
      {/each}
      <text x={width - right} y="76" text-anchor="middle">{distanceNumber(race.distance_m)}</text>
      <g class="flag" transform="translate({width - right}, 44)">
        <path d="M0 0V-30" /><path class="cloth" d="M0 -30h18l-5 6l5 6h-18z" />
      </g>
      {#if best}
        <circle class="best" cx={x(best.distance_m)} cy="44" r="9" />
        {#if share < 0.98}
          <text
            class="label"
            x={Math.min(Math.max(x(best.distance_m), 42), width - 74)}
            y="20"
            text-anchor="middle">{distance(best.distance_m)}</text
          >
        {/if}
      {/if}
    </svg>
  </div>

  <dl>
    <div>
      <dt>Longest run</dt>
      <dd>{best ? distance(best.distance_m) : 'None yet'}</dd>
      {#if best}<dd class="muted">{Math.round(share * 100)}% of the race, on {shortDate(best.date)}</dd>{/if}
    </div>
    {#if !result && days >= 0}
      <div>
        <dt>Estimated finish</dt>
        <dd>{guess ? clockTime(guess.seconds) : 'Not known yet'}</dd>
        <dd class="muted">
          {guess
            ? `A rough guide from your ${distance(guess.from.distance_m)} on ${shortDate(guess.from.date)}`
            : `Needs a run of ${distance(Math.max(3000, race.distance_m / 4))} or more from the last 90 days`}
        </dd>
      </div>
      {#if guess}
        <div>
          <dt>Pace for that</dt>
          <dd>{clockTime(guess.seconds / inDistance(race.distance_m))}</dd>
          <dd class="muted">per {units.distance}</dd>
        </div>
      {/if}
    {/if}
  </dl>
  {#if best && share >= 1}
    <p class="ready"><Icon name="check" size={20} />You have already run this distance.</p>
  {/if}
</section>

<style>
  section {
    display: grid;
    gap: 1rem;
    align-content: start;
    min-width: 0;
  }
  header {
    display: flex;
    justify-content: space-between;
    align-items: start;
    gap: 0.75rem;
  }
  h2 {
    overflow-wrap: anywhere;
  }
  .hero {
    font-size: 3.25rem;
    font-weight: 700;
    line-height: 1.1;
    letter-spacing: -0.04em;
  }
  .road {
    position: relative;
    height: 86px;
    min-width: 0;
  }
  svg {
    position: absolute;
    display: block;
  }
  .lane {
    stroke: color-mix(in oklab, var(--run) 22%, var(--surface));
    stroke-width: 14;
    stroke-linecap: round;
  }
  .done {
    stroke: var(--run);
    stroke-width: 14;
    stroke-linecap: round;
  }
  .run {
    fill: var(--surface);
    opacity: 0.65;
  }
  .best {
    fill: var(--text);
    stroke: var(--surface);
    stroke-width: 3;
  }
  .flag path {
    fill: none;
    stroke: var(--text);
    stroke-width: 2.5;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .flag .cloth {
    fill: var(--text);
  }
  text {
    fill: var(--muted);
    font-size: 12px;
  }
  .label {
    fill: var(--text);
    font-size: 14px;
    font-weight: 700;
  }
  dl {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
    gap: 0.75rem 1.5rem;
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
  dd.muted {
    font-size: smaller;
    font-weight: 400;
    letter-spacing: 0;
  }
  .ready {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-weight: 600;
  }
  .ready :global(svg) {
    position: static;
    flex: none;
    color: var(--good);
  }
</style>
