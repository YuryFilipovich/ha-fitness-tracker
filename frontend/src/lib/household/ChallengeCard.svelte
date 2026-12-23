<script lang="ts">
  import { percent, plural, shortDate } from '../progress'
  import { daysBetween } from '../running/running'
  import CourseChart from './CourseChart.svelte'
  import { formatScore, measures, soFar, standings, together, verdict, type Challenge, type Member } from './household'
  import { visible } from '../people'

  let { challenge, members, today, me, mayChange, busy, onanswer, ondelete }: {
    challenge: Challenge
    members: Member[]
    today: string
    me: number
    mayChange: boolean
    busy: boolean
    onanswer: (accept: boolean) => void
    ondelete: () => void
  } = $props()

  const list = $derived(standings(challenge, members))
  const total = $derived(together(list, challenge.measure))
  const highest = $derived(Math.max(...list.map((s) => s.score), 1))
  const mine = $derived(challenge.people.find((p) => p.person_id === me)?.status)
  const nameOf = (id: number | null) => members.find((m) => m.id === id)?.name
  const names = (status: 'invited' | 'accepted') =>
    challenge.people.filter((p) => p.status === status).map((p) => nameOf(p.person_id))
  const without = $derived(
    challenge.people
      .filter((p) => p.status === 'accepted' && p.course === null)
      .map((p) => nameOf(p.person_id)),
  )
  const time = $derived.by(() => {
    const span = challenge.from === challenge.to ? shortDate(challenge.from) : `${shortDate(challenge.from)} – ${shortDate(challenge.to)}`
    if (challenge.state === 'finished') return span
    if (challenge.state === 'upcoming') return `${span} · starts in ${plural(daysBetween(today, challenge.from), 'day')}`
    const left = daysBetween(today, challenge.to)
    return `${span} · ${left ? `${plural(left, 'day')} left` : 'last day'}`
  })
  let sure = $state(false)
</script>

<section data-part="challenge" class="card" aria-label={challenge.name}>
  <header>
    <h3>{challenge.name}</h3>
    <p class="muted">{time}</p>
  </header>

  {#if mine === 'invited' && challenge.state !== 'finished'}
    <p>
      {nameOf(challenge.created_by) ?? 'Someone'} invites you.
      {measures[challenge.measure].about}
      {#if challenge.target}Target together: {formatScore(challenge.target, challenge.measure)}.{/if}
    </p>
    {#if mayChange}
      <div class="buttons">
        <button type="button" class="btn primary" disabled={busy} onclick={() => onanswer(true)}>Take part</button>
        <button type="button" class="btn" disabled={busy} onclick={() => onanswer(false)}>Decline</button>
      </div>
    {:else}
      <p class="muted">This can only be answered from {nameOf(me)}’s own login.</p>
    {/if}
  {:else}
    {#if challenge.state !== 'upcoming'}
      <p class="verdict">{verdict(challenge, members)}</p>
    {/if}
    {#if challenge.mode === 'together'}
      {const goal = $derived(challenge.target!)}
      <div
        class="shared"
        role="img"
        aria-label="{soFar(total, goal, challenge.measure)} of {formatScore(goal, challenge.measure)}"
      >
        {#each list as s (s.member.id)}
          {#if s.score > 0}
            <span style:width="{(s.score / Math.max(goal, total)) * 100}%" style:background={visible(s.member.colour)}></span>
          {/if}
        {/each}
      </div>
      <p class="muted">
        {soFar(total, goal, challenge.measure)} of {formatScore(goal, challenge.measure)} · {percent(total, goal)}%
      </p>
    {/if}
    {#if challenge.state !== 'upcoming' && list.length}
      <ol>
        {#each list as s (s.member.id)}
          <li>
            <span class="who"><i style:background={visible(s.member.colour)}></i>{s.member.name}</span>
            <strong>{formatScore(s.score, challenge.measure)}</strong>
            {#if challenge.mode === 'versus'}
              <span class="bar"><span style:width="{(s.score / highest) * 100}%" style:background={visible(s.member.colour)}></span></span>
            {/if}
          </li>
        {/each}
      </ol>
      {#if challenge.mode === 'versus' && list.length > 1}<CourseChart {challenge} {members} />{/if}
    {/if}
    {#if without.length && challenge.state !== 'upcoming'}
      <p class="muted small">
        {without.join(' and ')}: no score, because fewer than 7 days of steps were saved in the 4 weeks before the start.
      </p>
    {/if}
    {#if names('invited').length && challenge.state !== 'finished'}
      <p class="muted small">Waiting for an answer from {names('invited').join(' and ')}.</p>
    {/if}
    {#if challenge.state === 'upcoming'}<p>Taking part: {names('accepted').join(', ')}.</p>{/if}
    <footer>
      <small class="muted">{measures[challenge.measure].about}</small>
      {#if mayChange}
        {#if sure}
          <button type="button" class="btn danger" disabled={busy} onclick={ondelete}>Delete for everyone</button>
          <button type="button" class="btn" onclick={() => (sure = false)}>Keep</button>
        {:else if challenge.created_by === me}
          <button type="button" class="btn quiet" onclick={() => (sure = true)}>Delete</button>
        {:else}
          <button type="button" class="btn quiet" disabled={busy} onclick={() => onanswer(false)}>
            {challenge.state === 'finished' ? 'Remove from my list' : 'Leave'}
          </button>
        {/if}
      {/if}
    </footer>
  {/if}
</section>

<style>
  section {
    display: grid;
    gap: 0.9rem;
    align-content: start;
    min-width: 0;
  }
  h3 {
    font-size: 1.125rem;
    overflow-wrap: anywhere;
  }
  .verdict {
    font-size: 1.375rem;
    font-weight: 700;
    line-height: 1.2;
    letter-spacing: -0.02em;
  }
  .small {
    font-size: 0.875rem;
  }
  .buttons {
    display: flex;
    gap: 0.5rem;
  }
  .buttons .btn {
    flex: 1;
  }
  .shared {
    display: flex;
    gap: 2px;
    height: 20px;
    overflow: hidden;
    border-radius: 10px;
    background: var(--surface-2);
  }
  ol {
    display: grid;
    gap: 0.6rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 0.25rem 0.75rem;
    align-items: center;
  }
  .who {
    overflow-wrap: anywhere;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    min-width: 0;
  }
  i {
    flex: none;
    width: 12px;
    height: 12px;
    border-radius: 50%;
  }
  .bar {
    grid-column: 1 / -1;
    height: 10px;
    border-radius: 5px;
    background: var(--surface-2);
    overflow: hidden;
  }
  .bar span {
    display: block;
    height: 100%;
    border-radius: 0 4px 4px 0;
  }
  footer {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.25rem 0.75rem;
  }
  footer small {
    flex: 1 1 200px;
  }
  .quiet {
    margin-right: -0.75rem;
    background: none;
    color: var(--muted);
    font-weight: 400;
  }
  .danger {
    color: var(--danger);
  }
</style>
