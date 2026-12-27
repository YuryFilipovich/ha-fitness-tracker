<script lang="ts">
  import Dialog from '../Dialog.svelte'
  import Icon from '../Icon.svelte'
  import type { Journey, Route } from '../journey/journey'
  import { givePicture } from '../picture'
  import { daysBetween } from '../running/running'
  import { distance } from '../units.svelte'
  import { toPng } from '../wrapped/image'
  import { listed, type Stamp } from './passport'
  import PostcardArt from './PostcardArt.svelte'
  import { paint } from './scenes'
  import StampArt from './StampArt.svelte'

  /** One postcard, to turn over, to leaf on from, and to save as a picture. */
  let { stamp: s, journey: j, route, number, names, onprevious, onnext }: {
    stamp: Stamp
    journey: Journey
    route: Route
    number: number
    /** Who walks: one name, or everyone on a journey together. */
    names: string[]
    onprevious?: () => void
    onnext?: () => void
  } = $props()

  const id = $props.id()
  let turned = $state(false)
  let front = $state<HTMLElement>()
  /** New steps bring a new object for the same postcard. Only another postcard starts with its front. */
  const card = $derived(`${j.id} ${s.id}`)
  $effect(() => {
    void card
    turned = false
    problem = ''
  })

  const day = $derived(daysBetween(j.from, s.date!) + 1)
  const we = $derived(names.length > 1)
  const by = $derived(j.ride ? 'by bike' : 'on foot')
  const start = $derived(route.stops[0].name)
  const end = $derived(route.stops.at(-1)!.name)
  const text = $derived(
    {
      start: `Day 1. ${we ? 'We are' : 'I am'} setting off for ${end}, ${distance(route.length, 0)} ${by}.`,
      stop: `Day ${day}, and ${distance(s.at, 0)} ${by} since ${start}. ${distance(route.length - s.at, 0)} to go until ${end}.`,
      halfway: `Day ${day}, and half of the way from ${start} to ${end} is done: ${distance(s.at, 0)} ${by}.`,
      end: `Day ${day}. ${we ? 'We' : 'I'} ${j.ride ? 'cycled' : 'walked'} all the way from ${start} to ${end}: ${distance(route.length, 0)} ${by}.`,
    }[s.kind],
  )

  // iPhones only open the share sheet straight after a tap, so the picture is drawn beforehand.
  const touch = matchMedia('(pointer: coarse)').matches
  let ready: { of: string; png: Promise<Blob> } | undefined
  function png(): Promise<Blob> {
    const of = `${card} ${route.name} ${s.name} ${s.scene} ${s.date} ${distance(s.at, 0)}`
    if (ready?.of !== of) {
      const made = { of, png: toPng(front!.querySelector('svg')!, 2) }
      made.png.catch(() => ready === made && (ready = undefined))
      ready = made
    }
    return ready.png
  }
  $effect(() => {
    void [s, j.id]
    if (!touch) return
    const timer = setTimeout(() => png().catch(() => {}), 500)
    return () => clearTimeout(timer)
  })
  let saving = $state(false)
  let problem = $state('')
  /** The picture to hold down, where the browser can neither share nor download. */
  let picture = $state('')
  async function save() {
    saving = true
    problem = ''
    try {
      picture = await givePicture(new File([await png()], `Postcard ${s.name.replace(/[\\/:*?"<>|]/g, ' ')}.png`, { type: 'image/png' }))
    } catch {
      problem = 'The picture could not be made. Try again.'
    } finally {
      saving = false
    }
  }
  $effect(() => {
    const url = picture
    return () => URL.revokeObjectURL(url)
  })
</script>

<div data-part="postcard" class="postcard">
  <!-- The button below does the same for the keyboard and for screen readers. -->
  <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
  <div class={['card3d', { turned }]} onclick={() => (turned = !turned)}>
    <div class="face front" bind:this={front} inert={turned}><PostcardArt stamp={s} {by} route={route.name} /></div>
    <div class="face back" inert={!turned}>
      <div class="text">
        <div class="mark">
          <svg viewBox="0 0 90 70" aria-hidden="true">
            <rect x="3" y="3" width="84" height="64" fill="#fff" stroke="#e9dfc6" stroke-width="5" stroke-dasharray="0 7" stroke-linecap="round" />
            <svg x="8" y="8" width="74" height="54" viewBox="60 0 480 350">{@html paint(s.scene, s.name, `${id}-post`)}</svg>
          </svg>
          <div><StampArt stamp={s} {by} {number} /></div>
        </div>
        <p class="hand">{text}</p>
        {#if s.about}<p>{s.about}</p>{/if}
      </div>
      <p class="names">{listed(names)}<small>{route.name}</small></p>
    </div>
  </div>
  <div class="tools">
    <button type="button" class="btn" aria-label="Previous postcard" title="Previous postcard" disabled={!onprevious} onclick={onprevious}><Icon name="left" /></button>
    <button type="button" class="btn wide" aria-pressed={turned} onclick={() => (turned = !turned)}>Turn over</button>
    <button type="button" class="btn wide" title="Save as a picture" disabled={saving} onclick={save}>{saving ? 'Saving…' : 'Save'}</button>
    <button type="button" class="btn" aria-label="Next postcard" title="Next postcard" disabled={!onnext} onclick={onnext}><Icon name="right" /></button>
  </div>
  {#if problem}<p class="error" role="alert">{problem}</p>{/if}
</div>

{#if picture}
  <Dialog title="Save picture" onclose={() => (picture = '')}>
    <p>Touch and hold the picture to save it.</p>
    <img src={picture} alt="Postcard: {s.name}" />
  </Dialog>
{/if}

<style>
  .postcard {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    align-content: start;
    gap: 1rem;
    perspective: 1600px;
    container-type: inline-size;
  }
  .card3d {
    display: grid;
    cursor: pointer;
    transform-style: preserve-3d;
    transition: transform 0.7s cubic-bezier(0.3, 0.7, 0.3, 1);
  }
  .turned {
    transform: rotateY(180deg);
  }
  .face {
    grid-area: 1 / 1;
    min-width: 0;
    border-radius: 4px;
    background: #fbf6e9;
    box-shadow: 0 1px 2px rgb(60 40 20 / 0.25), 0 10px 26px rgb(60 40 20 / 0.22);
    backface-visibility: hidden;
    -webkit-backface-visibility: hidden;
    overflow: hidden;
  }
  .front {
    align-self: start;
  }
  .back {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: 1fr auto;
    gap: 0.75rem;
    padding: clamp(0.9rem, 5cqi, 2rem);
    transform: rotateY(180deg);
    color: #2a2433;
    font-size: clamp(0.9375rem, 3.1cqi, 1.125rem);
  }
  /* Only a card that is turned over grows with a long text. */
  .card3d:not(.turned) .back {
    position: absolute;
    inset: 0;
  }
  .text p + p {
    margin-top: 0.6rem;
  }
  .mark {
    position: relative;
    float: right;
    width: 40%;
    margin: 0 0 0.75rem 1rem;
    padding-bottom: 12%;
  }
  .mark > svg {
    display: block;
    width: 100%;
  }
  .mark div {
    position: absolute;
    right: 34%;
    bottom: 0;
    width: 66%;
    --paper: transparent;
    mix-blend-mode: multiply;
  }
  .hand {
    font-size: 1.15em;
    font-style: italic;
    font-weight: 500;
  }
  .names {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: 0 1rem;
    padding-top: 0.6rem;
    border-top: 1px solid #dccfae;
    font-weight: 700;
    color: #a8432b;
  }
  .names small {
    font-size: 0.875rem;
    font-weight: 500;
    color: #665d6b;
  }
  .tools {
    display: flex;
    gap: 0.5rem;
  }
  .tools .btn {
    padding: 0.5rem 0.6rem;
  }
  .tools .wide {
    flex: 1;
  }
  img {
    width: 100%;
    margin-top: 1rem;
  }
</style>
