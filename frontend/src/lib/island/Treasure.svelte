<script lang="ts">
  import { api, explain } from '../api'
  import Dialog from '../Dialog.svelte'
  import { dayName, plural, shortDate } from '../progress'
  import Drawing from './Drawing.svelte'
  import HuntMap from './HuntMap.svelte'
  import { finds, rarityOf, type FindId, type Hunt, type Island, type Plan } from './island'
  import Rarity from './Rarity.svelte'
  import { countsText, huntsNow, huntText, runs, starsText } from './words'

  /** The treasure hunt of the week, and the treasures that wait to be opened. */
  let { person, plan, colour, onchange, onshow }: {
    person: number
    plan: Plan
    colour: string
    onchange: (i: Island) => void
    /** Shows a find on the island. */
    onshow: (id: FindId) => void
  } = $props()

  const island = $derived(plan.island)
  const hunts = $derived(huntsNow(island))
  const text = $derived(hunts.now && huntText(hunts.now, runs(island)))
  const found = $derived(island.hunts.filter((h) => h.done).length)

  /** The treasure on the screen. Once it is open, `got` is what was in it. */
  let chosen = $state.raw<Hunt | null>(null)
  let got = $state.raw<{ find: FindId | ''; stars: number } | null>(null)
  let busy = $state(false)
  let error = $state('')
  const risen = $derived(got !== null && rarityOf(got.stars) > rarityOf(got.stars - 1))

  function look(h: Hunt) {
    chosen = h
    got = null
    error = ''
  }
  async function open(h: Hunt) {
    busy = true
    error = ''
    try {
      const next = await api<Island>(`api/people/${person}/island/treasures/${h.week}`, { method: 'POST' })
      const find = next.hunts.find((x) => x.week === h.week)?.find ?? ''
      got = { find: find in finds ? find : '', stars: next.finds.find((f) => f.id === find)?.dates.length ?? 0 }
      onchange(next)
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }
</script>

<section class="card" data-part="island-hunt">
  <h2>Treasure hunt</h2>
  {#if hunts.now && text}
    {const now = $derived(hunts.now)}
    <HuntMap {plan} day={island.days.length - 1} hunt={now} {colour} />
    {#if !now.done}
      <p><strong>{text.task}</strong></p>
      <p class="muted">{text.so}. {countsText(island.counts)} The hunt ends on Sunday.</p>
      <div class="bar" role="progressbar" aria-label="Treasure hunt" aria-valuemin="0" aria-valuemax={now.target} aria-valuenow={Math.min(now.amount, now.target)}><i style:width="{Math.min(100, (now.amount / now.target) * 100)}%"></i></div>
    {:else if now.opened}
      <p><strong>You found this week’s treasure</strong></p>
      <p class="muted">{now.find ? `A star for: ${finds[now.find].name}. ` : ''}{hunts.next ? `The next hunt begins on ${dayName(hunts.next)}.` : 'It was the last one of the year.'}</p>
    {:else}
      <p><strong>{text.task}: done!</strong></p>
    {/if}
  {:else if hunts.next && island.state !== 'finished'}
    <p class="muted">The first hunt begins on {dayName(hunts.next)}. Each week asks for something else that fits your usual week, and its treasure holds a star for one of your rare finds.</p>
  {:else}
    <p class="muted">The hunts of {island.year} are over.</p>
  {/if}
  {#if island.may_change}
    {#if hunts.ready.length}
      <button type="button" class="btn primary" onclick={() => look(hunts.ready[0])}>{hunts.ready.length > 1 ? `Open a treasure (${hunts.ready.length} waiting)` : hunts.ready[0] === hunts.now ? 'Open the treasure' : `Open the treasure of ${shortDate(hunts.ready[0].week)}`}</button>
    {/if}
  {:else if hunts.ready.length}
    <p class="muted">{plural(hunts.ready.length, 'treasure')} waiting to be opened.</p>
  {/if}
  {#if island.hunts.length > 1}<p class="muted">{plural(found, 'treasure')} found in {plural(island.hunts.length, 'week')}. A week without one costs nothing.</p>{/if}
</section>

{#snippet next()}
  {#if hunts.ready.length}<button type="button" class="btn" onclick={() => look(hunts.ready[0])}>Open the next treasure ({hunts.ready.length} waiting)</button>{/if}
{/snippet}

{#if chosen}
  {const h = $derived(chosen)}
  <Dialog title="Your treasure" onclose={() => (chosen = null)}>
    <div class="reveal" aria-live="polite">
      {#if !got}
        <button type="button" class={['chest', { busy }]} disabled={busy} onclick={() => open(h)} aria-label="Open the chest"><Drawing of="chest" {colour} size={190} /></button>
        <p class="muted">{huntText(h, runs(island)).task}: done on {shortDate(h.done)}.</p>
        <button type="button" class="btn primary" disabled={busy} onclick={() => open(h)}>Open it</button>
      {:else if got.find}
        {const find = $derived(got.find)}
        <div class="found"><Drawing of={find} level={rarityOf(got.stars)} {colour} size={200} fill /></div>
        <h3>{got.stars === 1 ? `New on your island: ${finds[find].name}` : risen ? `${finds[find].name}: now it is bigger!` : `A star for: ${finds[find].name}`}</h3>
        <Rarity stars={got.stars} />
        <p class="muted">Now with {starsText(got.stars)}.</p>
        <button type="button" class="btn primary" onclick={() => { chosen = null; onshow(find) }}>Show it on the island</button>
        {@render next()}
      {:else}
        <div class="found"><Drawing of="open chest" {colour} size={190} /></div>
        <h3>Gold, and nothing but gold</h3>
        <p class="muted">All your finds are legendary already.</p>
        {@render next()}
      {/if}
      {#if error}<p class="error" role="alert">{error}</p>{/if}
    </div>
  </Dialog>
{/if}

<style>
  section {
    display: grid;
    gap: 0.5rem;
  }
  p {
    margin: 0;
  }
  .btn {
    width: 100%;
  }
  .bar {
    height: 8px;
    border-radius: 4px;
    background: var(--line);
    overflow: hidden;
  }
  .bar i {
    display: block;
    height: 100%;
    border-radius: 4px;
    background: var(--accent);
  }
  .reveal {
    display: grid;
    justify-items: center;
    gap: 0.75rem;
    text-align: center;
  }
  h3 {
    margin: 0;
    font-size: 1.25rem;
  }
  .chest {
    padding: 0;
    border: 0;
    background: none;
    animation: wait 2.4s ease-in-out infinite;
  }
  .chest.busy {
    animation: shake 0.25s linear infinite;
  }
  .found {
    animation: rise 0.7s cubic-bezier(0.2, 1.5, 0.4, 1);
  }
  @keyframes wait {
    0%, 70%, 100% { rotate: 0deg; }
    76%, 88% { rotate: -4deg; }
    82%, 94% { rotate: 4deg; }
  }
  @keyframes shake {
    25% { rotate: -5deg; }
    75% { rotate: 5deg; }
  }
  @keyframes rise {
    from { scale: 0.2; translate: 0 60px; opacity: 0; }
  }
  @media (prefers-reduced-motion: reduce) {
    .chest, .chest.busy, .found { animation: none; }
  }
</style>
