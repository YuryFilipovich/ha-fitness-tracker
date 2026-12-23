<script lang="ts">
  import { untrack } from 'svelte'
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import { addDays, formatTotal } from '../exercises/log'
  import Icon from '../Icon.svelte'
  import type { Person } from '../people'
  import { dayName, hours, plural, shortDate, whole } from '../progress'
  import { distance } from '../units.svelte'
  import { headline, isEmpty, type Week, type Weekly } from './weekly'

  let { person, weekly, onseen, onclose }: {
    person: Person
    weekly: Weekly
    /** The newest summary was opened. */
    onseen: () => void
    onclose: () => void
  } = $props()

  let monday = $state(untrack(() => weekly.ready))
  let week = $state.raw<Week | null>(null)
  let error = $state('')

  $effect(() => {
    const wanted = monday
    error = ''
    api<Week>(`api/people/${person.id}/weeks/${wanted}`).then(
      (got) => {
        if (wanted !== monday) return
        week = got
        if (wanted === weekly.ready && !weekly.seen) {
          // Someone else who looks does not take the notice away.
          api(`api/people/${person.id}/weekly/seen`, { method: 'PUT', body: { week: wanted } }).then(onseen, () => {})
        }
      },
      (err) => {
        if (wanted === monday) error = explain(err)
      },
    )
  })

  const highest = $derived(Math.max(1, ...(week?.days.map((d) => d.steps ?? 0) ?? [])))
  const letters = ['M', 'T', 'W', 'T', 'F', 'S', 'S']
  const facts = $derived.by(() => {
    if (!week) return []
    const w = week
    return [
      { name: 'Active days', value: `${w.active_days} of 7`, colour: 'var(--accent)' },
      ...(w.target_days !== null ? [{ name: 'Target reached', value: plural(w.target_days, 'day'), colour: 'var(--steps)' }] : []),
      ...(w.best_day ? [{ name: `Best day, ${dayName(w.best_day.date).split(' ')[0].replace(',', '')}`, value: whole(w.best_day.value), colour: 'var(--steps)' }] : []),
      ...(w.distance_km ? [{ name: 'Distance', value: distance(w.distance_km * 1000), colour: 'var(--steps)' }] : []),
      ...(w.exercise_days ? [{ name: 'Exercise', value: plural(w.exercise_days, 'day'), colour: 'var(--exercise)' }] : []),
      ...(w.runs && person.running ? [{ name: plural(w.runs, 'run'), value: distance(w.run_m), colour: 'var(--run)' }] : []),
      ...(w.sleep_min !== null && person.sleep_sensor ? [{ name: 'Sleep a night', value: hours(w.sleep_min), colour: 'var(--sleep)' }] : []),
      ...(w.streak ? [{ name: 'Active streak', value: plural(w.streak, 'day'), colour: 'var(--accent)' }] : []),
    ]
  })
</script>

<Dialog title="Your week" {onclose}>
  <div class="week" data-part="week">
    <div class="pick">
      <button type="button" class="btn" aria-label="Earlier week" disabled={monday <= weekly.first} onclick={() => (monday = addDays(monday, -7))}>
        <Icon name="left" />
      </button>
      <strong aria-live="polite">{shortDate(monday)} – {shortDate(addDays(monday, 6))}</strong>
      <button type="button" class="btn" aria-label="Later week" disabled={monday >= weekly.ready} onclick={() => (monday = addDays(monday, 7))}>
        <Icon name="right" />
      </button>
    </div>

    {#if error}
      <p class="error" role="alert">{error}</p>
    {:else if !week}
      <p class="muted">Loading…</p>
    {:else}
      <section class="hero" aria-label="Steps">
        {#if week.steps !== null}
          <p class="big">{whole(week.steps)}</p>
          <p class="under">
            steps
            {#if week.steps_change !== null}
              <span class="change">
                {#if week.steps_change}<Icon name={week.steps_change > 0 ? 'up' : 'down'} size={16} />{/if}
                {week.steps_change ? `${Math.abs(week.steps_change)}% ${week.steps_change > 0 ? 'more' : 'fewer'} than the week before` : 'as many as the week before'}
              </span>
            {/if}
          </p>
        {/if}
        <p class="headline">{headline(week)}</p>
        {#if !isEmpty(week)}
          <ol aria-label="The seven days">
            {#each letters as letter, i}
              {const d = $derived(week.days[i])}
              <li>
                <span class="bar"><i class={{ met: d?.target_met }} style:height="{d?.steps ? Math.max(6, (d.steps / highest) * 100) : 3}%"></i></span>
                <span class={['dot', { active: d?.active }]}>{#if d?.active}<Icon name="check" size={14} />{:else if d?.off}<Icon name="pause" size={14} />{/if}</span>
                <span aria-hidden="true">{letter}</span>
                <span class="read">
                  {dayName(addDays(week.from, i))}: {d?.steps ? plural(d.steps, 'step') : 'no steps'}{d?.active ? ', active' : ''}{d?.off ? ', day off' : ''}
                </span>
              </li>
            {/each}
          </ol>
        {/if}
      </section>

      {#if !isEmpty(week)}
        <dl>
          {#each facts as f (f.name)}
            <div><dt><i style:background={f.colour}></i>{f.name}</dt><dd>{f.value}</dd></div>
          {/each}
        </dl>
      {/if}

      {#if week.goals.length}
        <section aria-label="Weekly goals">
          <h3>Weekly goals</h3>
          <ul>
            {#each week.goals as g (g.slug)}
              <li>
                <span class="name">{g.name}{#if g.done >= g.target}<span class="reached"><Icon name="check" size={16} /></span>{/if}</span>
                <span class="muted">{formatTotal(g.done, g)} of {formatTotal(g.target, g)}</span>
                <span class="track"><i style:width="{Math.min(100, (g.done / g.target) * 100)}%"></i></span>
              </li>
            {/each}
          </ul>
        </section>
      {/if}

      {#if week.exercises.length}
        <section aria-label="Exercises">
          <h3>What you trained</h3>
          <ul>
            {#each week.exercises as x (x.name)}
              <li>
                <span class="name">{x.name}</span>
                <span><strong>{formatTotal(x.total, x)}</strong> <span class="muted">on {plural(x.days, 'day')}</span></span>
              </li>
            {/each}
          </ul>
        </section>
      {/if}
    {/if}
  </div>
</Dialog>

<style>
  .week,
  section {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 1.25rem;
  }
  section {
    gap: 0.5rem;
  }
  .pick {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
  }
  .pick .btn {
    width: 48px;
    padding: 0;
  }
  .hero {
    padding: 1.25rem;
    border-radius: var(--radius);
    background: var(--accent);
    color: var(--on-accent);
  }
  .big {
    font-size: clamp(2.75rem, 14vw, 4rem);
    font-weight: 800;
    line-height: 1;
    letter-spacing: -0.04em;
  }
  .under {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.35rem 0.75rem;
    font-weight: 600;
  }
  .change {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
  }
  .headline {
    font-size: 1.125rem;
    font-weight: 600;
  }
  ol {
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    gap: 6px;
    margin: 0.75rem 0 0;
    padding: 0;
    list-style: none;
  }
  ol li {
    position: relative;
    display: grid;
    justify-items: center;
    gap: 6px;
    font-size: 0.875rem;
    font-weight: 700;
  }
  .bar {
    display: flex;
    align-items: end;
    width: 100%;
    height: 96px;
  }
  .bar i {
    width: 100%;
    border-radius: 8px;
    background: color-mix(in srgb, var(--on-accent) 35%, transparent);
  }
  .bar i.met {
    background: var(--on-accent);
  }
  .dot {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border: 2px solid var(--on-accent);
    border-radius: 50%;
  }
  .dot.active {
    background: var(--on-accent);
    color: var(--accent);
  }
  .read {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
  dl {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
    margin: 0;
  }
  dl div {
    min-width: 0;
    padding: 0.85rem 1rem;
    border-radius: 16px;
    background: var(--surface-2);
  }
  dt {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.875rem;
  }
  dt i {
    flex: none;
    width: 10px;
    height: 10px;
    border-radius: 3px;
  }
  dd {
    margin: 0;
    font-size: 1.375rem;
    font-weight: 700;
    letter-spacing: -0.02em;
  }
  h3 {
    font-size: 1rem;
  }
  ul {
    display: grid;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  ul li {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.35rem 1rem;
    padding: 0.6rem 0;
    border-top: 1px solid var(--line);
  }
  .name {
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .reached {
    margin-left: 0.4rem;
    color: var(--good);
    vertical-align: -2px;
  }
  .track {
    width: 100%;
    height: 8px;
    border-radius: 4px;
    background: var(--surface-2);
    overflow: hidden;
  }
  .track i {
    display: block;
    height: 100%;
    border-radius: 4px;
    background: var(--exercise);
  }
</style>
