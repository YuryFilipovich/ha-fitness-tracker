<script lang="ts">
  import { api, explain } from '../api'
  import type { Person } from '../people'
  import CardView from './Card.svelte'
  import { toPng } from './image'
  import { day, plural, story, type Summary } from './story'

  let { person }: { person: Person } = $props()

  type Answer = { years: number[]; summary: Summary | null }

  let years = $state<number[]>([])
  let summary = $state.raw<Summary | null>(null)
  let loaded = $state(false)
  let error = $state('')
  let active = $state(0)
  let track = $state<HTMLElement>()
  let saving = $state(false)
  let saveError = $state('')
  /** The picture to hold down, where the browser can neither share nor download. */
  let picture = $state('')

  const cards = $derived(summary ? story(summary, person.name) : [])

  let wanted: number | undefined

  async function load(year?: number) {
    wanted = year
    error = ''
    try {
      const got = await api<Answer>(`api/people/${person.id}/wrapped${year ? `?year=${year}` : ''}`)
      if (wanted !== year) return // another year was chosen meanwhile
      years = got.years
      // Without a sleep sensor, sleep is left out everywhere.
      summary = person.sleep_sensor || !got.summary ? got.summary : { ...got.summary, sleep: null }
      loaded = true
      active = 0
      track?.scrollTo({ left: 0, behavior: 'instant' })
    } catch (err) {
      if (wanted === year) error = explain(err)
    }
  }
  $effect(() => {
    load()
  })

  const slides = () => [...(track?.children ?? [])] as HTMLElement[]

  function go(index: number) {
    const slide = slides()[index]
    if (!slide || !track) return
    const calm = matchMedia('(prefers-reduced-motion: reduce)').matches
    track.scrollTo({
      left: slide.offsetLeft - (track.clientWidth - slide.offsetWidth) / 2,
      behavior: calm ? 'instant' : 'smooth',
    })
  }

  function scrolled() {
    if (!track) return
    const middle = track.scrollLeft + track.clientWidth / 2
    const distance = (s: HTMLElement) => Math.abs(s.offsetLeft + s.offsetWidth / 2 - middle)
    const all = slides()
    const nearest = all.reduce((best, s, i) => (distance(s) < distance(all[best]) ? i : best), 0)
    if (nearest !== active) {
      active = nearest
      saveError = ''
    }
  }

  function keydown(e: KeyboardEvent) {
    if (picture || (e.target as HTMLElement).closest('select, input')) return
    if (e.key === 'ArrowRight') go(active + 1)
    else if (e.key === 'ArrowLeft') go(active - 1)
    else return
    e.preventDefault()
  }

  // iPhones only open the share sheet straight after a tap, so the picture of the
  // card in view is drawn beforehand.
  const touch = matchMedia('(pointer: coarse)').matches
  let ready: { id: string; summary: Summary; png: Promise<Blob> } | undefined
  function png(index: number): Promise<Blob> {
    const id = cards[index].id
    if (ready?.id !== id || ready.summary !== summary) {
      const made = { id, summary: summary!, png: toPng(slides()[index].querySelector('svg')!) }
      made.png.catch(() => ready === made && (ready = undefined))
      ready = made
    }
    return ready.png
  }
  $effect(() => {
    if (!touch || !cards.length || !track) return
    const index = active
    const timer = setTimeout(() => png(index).catch(() => {}), 500)
    return () => clearTimeout(timer)
  })

  async function save() {
    if (!summary) return
    saving = true
    saveError = ''
    try {
      const name = `${person.name} ${summary.year} ${String(active + 1).padStart(2, '0')} ${cards[active].id}.png`
      const file = new File([await png(active)], name, { type: 'image/png' })
      if (touch) {
        if (navigator.canShare?.({ files: [file] })) {
          try {
            await navigator.share({ files: [file] })
            return
          } catch (err) {
            if ((err as Error).name === 'AbortError') return // closed by the person
          }
        }
        picture = URL.createObjectURL(file)
        return
      }
      const url = URL.createObjectURL(file)
      const link = document.createElement('a')
      link.href = url
      link.download = name
      link.click()
      setTimeout(() => URL.revokeObjectURL(url), 10_000)
    } catch {
      saveError = 'The image could not be made. Try again.'
    } finally {
      saving = false
    }
  }

  function closePicture() {
    URL.revokeObjectURL(picture)
    picture = ''
  }

  function dates(all: string[]): string {
    const shown = all.slice(0, 4).map((d) => day(d, { day: 'numeric', month: 'short' }))
    const rest = all.length - shown.length
    return shown.join(', ') + (rest > 0 ? ` and ${rest} more` : '')
  }
</script>

<svelte:window onkeydown={keydown} />

<section data-part="wrapped" aria-label="Wrapped">
  <header>
    <div>
      <h1>{summary ? `${summary.year} Wrapped` : 'Wrapped'}</h1>
      {#if summary && !summary.complete && cards.length}
        <p class="muted">Your year up to {day(summary.to)}. The final cards are ready on 1 January {summary.year + 1}.</p>
      {/if}
    </div>
    {#if years.length > 1}
      <select aria-label="Year" value={summary?.year} onchange={(e) => load(Number(e.currentTarget.value))}>
        {#each years as y (y)}<option value={y}>{y}</option>{/each}
      </select>
    {/if}
  </header>

  {#if error}
    <div class="empty" role="alert">
      <p class="error">{error}</p>
      <button class="btn" onclick={() => load(wanted)}>Try again</button>
    </div>
  {:else if !loaded}
    <p class="muted">Loading…</p>
  {:else if !summary}
    <p class="empty">The first Wrapped opens on 15 December 2027.</p>
  {:else if !cards.length}
    <p class="empty">Nothing recorded in {summary.year} yet. The first steps or exercise will start the story.</p>
  {:else}
    <div class="track" bind:this={track} onscroll={scrolled}>
      {#each cards as card, i (card.id)}
        <div class={{ slide: true, active: i === active }} inert={i !== active}>
          <CardView {card} {summary} name={person.name} live={i === active} />
        </div>
      {/each}
    </div>

    <div class="controls">
      <div class="segments">
        {#each cards as card, i (card.id)}
          <button aria-label="Card {i + 1} of {cards.length}" aria-current={i === active} onclick={() => go(i)}></button>
        {/each}
      </div>
      <div class="buttons">
        <button class="btn" onclick={() => go(active - 1)} disabled={active === 0}>Back</button>
        <button class="btn primary" onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Save image'}</button>
        <button class="btn" onclick={() => go(active + 1)} disabled={active === cards.length - 1}>Next</button>
      </div>
      {#if saveError}<p class="error" role="alert">{saveError}</p>{/if}
    </div>

    {#if summary.missing.length}
      <p class="muted missing">
        {plural(summary.missing.length, 'day has', 'days have')} no step count: {dates(summary.missing)}. You can copy
        the numbers from your phone's health app under Days.
      </p>
    {/if}
  {/if}
</section>

{#if picture}
  <div class="picture" role="dialog" aria-modal="true" aria-label="Save image">
    <p>Touch and hold the picture to save it.</p>
    <img src={picture} alt={cards[active].title} />
    <button class="btn primary" onclick={closePicture}>Done</button>
  </div>
{/if}

<style>
  section {
    display: grid;
    gap: 1rem;
    min-width: 0;
  }
  header {
    display: flex;
    align-items: start;
    justify-content: space-between;
    gap: 1rem;
  }
  header select {
    width: auto;
  }
  .track {
    /* As wide as the screen allows, as tall as the window leaves room for. */
    --card: min(100%, max(260px, (100dvh - 25.5rem) * 0.8), 600px);
    display: flex;
    gap: 1.25rem;
    padding-inline: calc((100% - var(--card)) / 2);
    overflow-x: auto;
    scroll-snap-type: x mandatory;
    scrollbar-width: none;
    position: relative;
  }
  .slide {
    flex: 0 0 100%;
    scroll-snap-align: center;
    border-radius: 20px;
    overflow: hidden;
    opacity: 0.35;
    transform: scale(0.94);
    transition:
      opacity 0.3s,
      transform 0.3s;
  }
  .slide.active {
    opacity: 1;
    transform: none;
  }
  .controls {
    display: grid;
    gap: 0.75rem;
    justify-items: center;
  }
  .segments {
    display: flex;
    width: min(100%, 420px);
  }
  .segments button {
    flex: 1;
    height: 28px;
    padding: 12px 2px;
    border: 0;
    background: var(--line);
    background-clip: content-box;
    cursor: pointer;
  }
  .segments button[aria-current='true'] {
    background-color: var(--text);
  }
  .buttons {
    display: flex;
    gap: 0.75rem;
  }
  .missing,
  .empty {
    max-width: 60ch;
  }
  .missing {
    margin-inline: auto;
    text-align: center;
  }
  .empty {
    display: grid;
    gap: 0.75rem;
    justify-items: start;
  }
  .picture {
    position: fixed;
    inset: 0;
    z-index: 10;
    display: grid;
    align-content: center;
    justify-items: center;
    gap: 1rem;
    padding: 1rem;
    background: var(--bg);
  }
  .picture img {
    max-width: 100%;
    max-height: 70dvh;
    border-radius: 20px;
  }
</style>
