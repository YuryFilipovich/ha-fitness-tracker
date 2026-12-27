<script lang="ts">
  import { longDate } from '../progress'
  import { distance } from '../units.svelte'
  import type { Stamp } from './passport'
  import { paint } from './scenes'

  /** The front of a postcard. It is also what is saved as a picture, so everything is in the SVG. */
  let { stamp: s, route, by }: { stamp: Stamp; route: string; by: 'on foot' | 'by bike' } = $props()
  const id = $props.id()
  const letters = $derived([...s.name].length)
  const size = $derived(Math.min(38, 420 / (letters * 0.62)))
  const greeting = $derived({ start: 'THE JOURNEY BEGINS IN', end: 'ARRIVED IN', stop: 'GREETINGS FROM', halfway: 'GREETINGS FROM' }[s.kind])
  const below = $derived([...route].length > 44 ? [...route].slice(0, 43).join('') + '…' : route)
</script>

<svg viewBox="0 0 640 496" role="img" aria-label="Postcard: {s.name}">
  <rect width="640" height="496" fill="#fbf6e9" />
  <svg x="20" y="20" width="600" height="400" viewBox="0 0 600 400">
    <!-- Only drawings from the app itself, never anything a person wrote. -->
    {@html paint(s.scene, s.name, `${id}-sky`)}
  </svg>
  <g fill="#2a2433">
    <text x="22" y="444" font-size="12" font-weight="600" letter-spacing="2.4" fill="#a8432b">{greeting}</text>
    <text x="21" y={size < 24 ? 470 : 478} font-size={size} font-weight="800" letter-spacing="-.5">{s.name}</text>
    <g text-anchor="end" fill="#665d6b" font-size="13" font-weight="500">
      <text x="618" y="444">{s.date ? longDate(s.date) : ''}</text>
      <text x="618" y="461">{s.at ? `${distance(s.at, 0)} ${by}` : by === 'on foot' ? 'First steps' : 'Setting off'}</text>
      <text x="618" y="478" font-size="11">{letters > 24 ? '' : below}</text>
    </g>
  </g>
</svg>

<style>
  svg {
    display: block;
    width: 100%;
    height: auto;
  }
</style>
