<script lang="ts">
  import { api, explain } from './api'
  import { looks, standing, type Badge } from './badges'
  import Dialog from './Dialog.svelte'
  import { addDays } from './exercises/log'
  import Icon from './Icon.svelte'
  import { units } from './units.svelte'
  import { longDate, type Progress } from './progress'

  /** `progress` is only watched: new records may bring new badges. */
  let { personId, progress }: { personId: number; progress: Progress } = $props()

  let list = $state.raw<Badge[]>([])
  let error = $state('')
  let open = $state<string | null>(null)
  const shown = $derived(list.find((b) => b.id === open))
  const count = $derived(list.reduce((a, b) => a + standing(b).reached, 0))
  const all = $derived(list.reduce((a, b) => a + b.steps.length, 0))
  const isNew = $derived((date: string | null | undefined) => !!date && date > addDays(progress.today, -7))

  $effect(() => {
    void progress
    let stale = false
    api<Badge[]>(`api/people/${personId}/badges?distance=${units.distance}`).then(
      (got) => {
        if (stale) return
        list = got
        error = ''
      },
      (err) => {
        if (!stale) error = explain(err)
      },
    )
    return () => (stale = true)
  })
</script>

{#snippet medal(b: Badge, size: number, at: number | null, earned: boolean)}
  <span class={['medal', { earned }]} style:--colour={looks[b.id].colour} style:--size="{size}px">
    <svg viewBox="0 0 64 64" aria-hidden="true">
      <path d="M32 4L56 18V46L32 60L8 46V18Z" stroke-linejoin="round" />
    </svg>
    <span class="inside">
      <Icon name={looks[b.id].icon} size={size * 0.3} />
      {#if at !== null}<b>{looks[b.id].short(at)}</b>{/if}
    </span>
  </span>
{/snippet}

<section data-part="badges" class="card" aria-label="Badges">
  <header>
    <h2>Badges</h2>
    {#if list.length}<p class="muted">{count} of {all}</p>{/if}
  </header>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <ul>
    {#each list as b (b.id)}
      {const s = $derived(standing(b))}
      <li>
        <button type="button" onclick={() => (open = b.id)}>
          {@render medal(b, 76, (s.last ?? s.next)!.at, s.last !== null)}
          <span class="text">
            <span class="name">{looks[b.id].name}{#if isNew(s.last?.date)}<em>New</em>{/if}</span>
            <strong>{s.last ? looks[b.id].long(s.last.at) : 'Not yet'}</strong>
            <span class="bar"><span style:width="{s.share * 100}%" style:background={looks[b.id].colour}></span></span>
            <small class="muted">
              {s.next ? `${looks[b.id].long(b.value)} of ${looks[b.id].long(s.next.at)}` : 'All badges earned'}
            </small>
          </span>
        </button>
      </li>
    {/each}
  </ul>
</section>

{#if shown}
  <Dialog title={looks[shown.id].name} onclose={() => (open = null)}>
    <ol>
      {#each shown.steps as s}
        <li>
          {@render medal(shown, 56, null, s.date !== null)}
          <strong>{looks[shown.id].long(s.at)}</strong>
          <span class="muted">{s.date ? longDate(s.date) : 'Still to come'}</span>
        </li>
      {/each}
    </ol>
  </Dialog>
{/if}

<style>
  section {
    display: grid;
    gap: 0.75rem;
  }
  header {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
  }
  ul,
  ol {
    display: grid;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  ul {
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 270px), 1fr));
    gap: 0.25rem 1rem;
    margin: 0 -0.5rem;
  }
  button {
    display: flex;
    align-items: center;
    gap: 0.9rem;
    width: 100%;
    min-width: 0;
    padding: 0.5rem;
    border: 0;
    border-radius: 16px;
    background: none;
    text-align: left;
  }
  @media (hover: hover) {
    button:hover {
      background: var(--surface-2);
    }
  }
  .medal {
    position: relative;
    display: grid;
    flex: none;
    place-items: center;
    width: var(--size);
    height: var(--size);
    color: var(--muted);
  }
  .medal > svg {
    position: absolute;
    inset: 0;
  }
  .medal path {
    fill: none;
    stroke: var(--line);
    stroke-width: 3;
  }
  .medal.earned path {
    fill: color-mix(in oklab, var(--colour) 26%, var(--surface));
    stroke: var(--colour);
    stroke-width: 4;
  }
  .medal.earned {
    color: var(--text);
  }
  .inside {
    position: relative;
    display: grid;
    justify-items: center;
    line-height: 1.1;
  }
  .inside b {
    font-size: 0.8125rem;
  }
  .text {
    display: grid;
    flex: 1;
    gap: 0.15rem;
    min-width: 0;
  }
  .name {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.875rem;
    color: var(--muted);
  }
  em {
    padding: 0 0.45rem;
    border-radius: 99px;
    background: var(--accent);
    color: var(--on-accent);
    font-size: 0.75rem;
    font-style: normal;
    font-weight: 700;
  }
  .bar {
    height: 6px;
    margin: 0.2rem 0;
    border-radius: 3px;
    background: var(--surface-2);
    overflow: hidden;
  }
  button:hover .bar {
    background: var(--line);
  }
  .bar span {
    display: block;
    height: 100%;
    border-radius: 3px;
  }
  ol li {
    display: grid;
    grid-template-columns: auto 1fr auto;
    align-items: center;
    gap: 0.9rem;
    padding: 0.4rem 0;
    border-top: 1px solid var(--line);
  }
</style>
