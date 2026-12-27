<script lang="ts">
  import { longDate } from '../progress'
  import { distance } from '../units.svelte'
  import { lines, type Stamp } from './passport'
  import { random } from './scenes'

  /** The print of a rubber stamp. Shape, ink and wear follow from the name, so a stamp always looks the same. */
  let { stamp: s, number = 0, by }: { stamp: Stamp; number?: number; by: 'on foot' | 'by bike' } = $props()

  const inks = ['#1f4f91', '#a8272f', '#1c6a4c', '#5c3987', '#95480f', '#25506b']
  const id = $props.id()
  const look = $derived.by(() => {
    const r = random(`${s.name} ${s.kind}`)
    const special = s.kind === 'end' ? 'seal' : null
    const shape = special ?? ['circle', 'box', 'oval', 'hexagon', 'ticket', 'shield'][Math.floor(r() * 6)]
    const ink = s.kind === 'end' ? '#b0452a' : inks[Math.floor(r() * inks.length)]
    // Where the rubber did not touch the paper. What is written stays readable.
    const wear = Array.from({ length: 16 }, (_, i) => ({ x: 14 + r() * 172, y: i % 2 ? 12 + r() * 30 : 162 + r() * 26, r: 0.6 + r() * 1.5 }))
    return { shape, ink, wear, turn: Math.round(r() * 22 - 11) }
  })
  const label = $derived({ start: 'DEPARTURE', end: 'ARRIVAL', halfway: 'ON THE WAY', stop: number ? `STAMP No. ${number}` : 'PASSED' }[s.kind])
  const outline: Record<string, string> = {
    box: 'M12 34H188V166H12z',
    hexagon: 'M54 22H146L192 100L146 178H54L8 100z',
    ticket: 'M10 34H190V82A18 18 0 0 0 190 118V166H10V118A18 18 0 0 0 10 82z',
    shield: 'M24 26Q62 34 100 18Q138 34 176 26V104Q172 160 100 188Q28 160 24 104z',
    seal: Array.from({ length: 24 }, (_, i) => {
      const [a, b] = [(i / 24) * 2 * Math.PI, ((i + 1) / 24) * 2 * Math.PI]
      const at = (t: number, r: number) => `${(100 + r * Math.cos(t)).toFixed(1)} ${(100 + r * Math.sin(t)).toFixed(1)}`
      return `${i ? '' : `M${at(a, 90)}`}Q${at((a + b) / 2, 102)} ${at(b, 90)}`
    }).join('') + 'z',
  }
  const round = $derived(['circle', 'oval', 'seal'].includes(look.shape))
  const inner = $derived(look.shape === 'oval' ? { rx: 60, ry: 60 } : { rx: 62, ry: 62 })
  /** How wide the name can be. */
  const wide = $derived({ box: 156, ticket: 120, hexagon: 146, shield: 132 }[look.shape] ?? 134)
  const name = $derived(lines(s.name.toUpperCase(), 17))
  const size = $derived(Math.min(name.length > 1 ? 20 : 27, wide / (Math.max(4, ...name.map((n) => [...n].length)) * 0.74)))
  const far = $derived(s.kind === 'start' ? by.toUpperCase() : distance(s.at, 0).toUpperCase())
</script>

<svg viewBox="0 0 200 200" aria-hidden="true" style:color={look.ink} style:rotate="{look.turn}deg">
  <g fill="none" stroke="currentColor" stroke-width="4">
    {#if look.shape === 'circle'}
      <circle cx="100" cy="100" r="92" />
      <circle cx="100" cy="100" r="86" stroke-width="1.5" />
      <path d="M31 72H169M31 134H169" stroke-width="2" />
    {:else if look.shape === 'oval'}
      <ellipse cx="100" cy="100" rx="96" ry="84" />
      <ellipse cx="100" cy="100" rx="89" ry="77" stroke-width="1.5" />
      <path d="M23 72H177M23 134H177" stroke-width="2" />
    {:else}
      <path d={outline[look.shape]} stroke-linejoin="round" />
      {#if look.shape === 'seal'}
        <circle cx="100" cy="100" r="84" stroke-width="1.5" />
        <path d="M33 72H167M33 134H167" stroke-width="2" />
      {:else}
        <path d={outline[look.shape]} stroke-width="1.5" stroke-linejoin="round" transform="matrix(.92 0 0 .92 8 8)" />
      {/if}
    {/if}
  </g>
  <g fill="currentColor" text-anchor="middle" font-weight="700">
    {#if round}
      <path id="{id}-top" d="M{100 - inner.rx} 100a{inner.rx} {inner.ry} 0 0 1 {inner.rx * 2} 0" fill="none" />
      <path id="{id}-low" d="M{100 - inner.rx - 11} 100a{inner.rx + 11} {inner.ry + 11} 0 0 0 {(inner.rx + 11) * 2} 0" fill="none" />
      <text font-size="13" letter-spacing="1.6"><textPath href="#{id}-top" startOffset="50%">{label}</textPath></text>
      <text font-size="13" letter-spacing="1.6"><textPath href="#{id}-low" startOffset="50%">★ {far} ★</textPath></text>
    {:else}
      {const [top, low] = $derived({ box: [59, 153], ticket: [59, 153], hexagon: [53, 157], shield: [57, 156] }[look.shape]!)}
      <text x="100" y={top} font-size="12" letter-spacing="1.8">{label}</text>
      <text x="100" y={low} font-size="13" letter-spacing="1.4">{far}</text>
    {/if}
    {#each name as text, i (i)}
      <text x="100" y={(name.length > 1 ? 87 : 101) + i * size * 0.98} font-size={size} font-weight="800" letter-spacing=".5">{text}</text>
    {/each}
    <text x="100" y={round ? 127 : 130} font-size="14" letter-spacing="1.5">{s.date ? longDate(s.date).toUpperCase() : ''}</text>
  </g>
  <g fill="var(--paper, #f6efdc)">
    {#each look.wear as w, i (i)}<circle cx={w.x} cy={w.y} r={w.r} />{/each}
  </g>
</svg>

<style>
  svg {
    display: block;
    width: 100%;
    height: auto;
    opacity: 0.9;
  }
</style>
