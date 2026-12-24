<script lang="ts">
  import { addDays } from './exercises/log'
  import Icon from './Icon.svelte'
  import { plural, weekday, whole, type Progress } from './progress'

  let { progress, onoff }: {
    progress: Progress
    /** Opens the days off, for someone who uses them. */
    onoff?: () => void
  } = $props()

  const active = $derived(progress.streaks.active)
  const monday = $derived(addDays(progress.today, -weekday(progress.today)))
  const week = $derived(
    ['M', 'T', 'W', 'T', 'F', 'S', 'S'].map((letter, i) => {
      const date = addDays(monday, i)
      const day = progress.days.find((d) => d.date === date)
      const done = !!day && (day.target_met || day.exercised)
      return { letter, date, done, off: !!day?.off && !done }
    }),
  )
  const hint = $derived.by(() => {
    const how = progress.goal ? 'Log an exercise or reach your step target' : 'Log an exercise'
    if (active.today) return active.current >= active.best ? 'This is your longest streak so far.' : 'Today already counts.'
    if (progress.days.at(-1)?.off) return active.current > 0 ? 'Today is a day off. Your streak waits for you.' : 'Today is a day off.'
    return active.current > 0 ? `${how} today to make it ${active.current + 1}.` : `${how} to start a streak.`
  })
  const others = $derived(
    [
      { name: 'Exercise', streak: progress.streaks.exercise, colour: 'var(--exercise)' },
      { name: 'Step target', streak: progress.streaks.steps, colour: 'var(--steps)' },
    ].filter((o) => o.streak !== null),
  )
</script>

<section data-part="streaks" class="card" aria-label="Streaks">
  <div class="lead">
    <span class={["flame", { lit: active.current > 0 }]}><Icon name="flame" size={34} /></span>
    <div>
      <p class="figure">{plural(active.current, 'day')}</p>
      <p class="muted">active streak</p>
    </div>
  </div>
  <p>{hint}</p>
  <ol aria-label="This week">
    {#each week as d}
      <li class={{ done: d.done, now: d.date === progress.today, future: d.date > progress.today }}>
        <span aria-hidden="true">{d.letter}</span>
        <b role="img" aria-label={d.done ? 'active' : d.off ? 'day off' : d.date > progress.today ? 'still to come' : 'not active'}>
          {#if d.done}<Icon name="check" size={18} />{:else if d.off}<Icon name="pause" size={18} />{/if}
        </b>
      </li>
    {/each}
  </ol>
  <dl>
    {#each others as o}
      <div>
        <dt><i style:background={o.colour}></i>{o.name}</dt>
        <dd><strong>{plural(o.streak!.current, 'day')}</strong> <span class="muted">best {whole(o.streak!.best)}</span></dd>
      </div>
    {/each}
    <div>
      <dt>Longest active streak</dt>
      <dd><strong>{plural(active.best, 'day')}</strong></dd>
    </div>
  </dl>
  {#if onoff}<button type="button" class="btn" onclick={onoff}>Rest, sick or holiday?</button>{/if}
</section>

<style>
  section {
    display: grid;
    align-content: start;
    gap: 1rem;
  }
  .lead {
    display: flex;
    align-items: center;
    gap: 0.9rem;
  }
  .flame {
    display: grid;
    place-items: center;
    width: 60px;
    height: 60px;
    border-radius: 18px;
    background: var(--surface-2);
    color: var(--muted);
  }
  .flame.lit {
    background: var(--accent);
    color: var(--on-accent);
  }
  ol {
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    gap: 6px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    justify-items: center;
    gap: 4px;
    color: var(--muted);
    font-size: 0.8125rem;
  }
  li b {
    display: grid;
    place-items: center;
    width: 100%;
    max-width: 38px;
    aspect-ratio: 1;
    border-radius: 12px;
    background: var(--surface-2);
  }
  li.future b {
    background: none;
    box-shadow: inset 0 0 0 1.5px var(--surface-2);
  }
  li.done b {
    background: var(--accent);
    color: var(--on-accent);
  }
  li.now span {
    color: var(--text);
    font-weight: 700;
  }
  li.now:not(.done) b {
    box-shadow: inset 0 0 0 2px var(--accent);
  }
  dl {
    display: grid;
    gap: 0.5rem;
    margin: 0;
    padding-top: 0.9rem;
    border-top: 1px solid var(--line);
  }
  dl div {
    display: flex;
    justify-content: space-between;
    gap: 1rem;
  }
  dt {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  dd {
    margin: 0;
    text-align: right;
  }
  i {
    width: 10px;
    height: 10px;
    border-radius: 3px;
  }
</style>
