<script lang="ts">
  import { building } from './buildings'
  import type { FindId, Look } from './island'
  import { Pen } from './pen'
  import { rainbow, ship, wonder } from './wonders'

  /** One building or find by itself. */
  let { of, level = 3, colour, size = 64, hidden = false }: {
    of: Look | FindId | 'ship'
    level?: number
    colour: string
    size?: number
    /** Only its shape, for what is still to be found. */
    hidden?: boolean
  } = $props()

  const wide: Partial<Record<Look | FindId | 'ship', number>> = { volcano: 112, serpent: 104, whale: 90, balloon: 108, train: 130, rainbow: 96, roses: 92, bridge: 96, fortress: 104 }

  let canvas: HTMLCanvasElement
  $effect(() => {
    const g = canvas.getContext('2d')
    if (!g) return
    const ratio = Math.min(2, window.devicePixelRatio || 1) * 1.5
    canvas.width = canvas.height = size * ratio
    const pen = new Pen(g, 1, 0, 2)
    const scale = (size * ratio) / (wide[of] ?? 84)
    g.setTransform(scale, 0, 0, scale, canvas.width / 2, canvas.height * (of === 'turtle' || of === 'chest' || of === 'whale' || of === 'dolphins' ? 0.7 : 0.88))
    if (of === 'rainbow') rainbow(pen, 40)
    else if (of === 'ship') ship(pen, 0)
    else if (of in finds) wonder(pen, of as Exclude<FindId, 'rainbow'>, colour)
    else building(pen, of as Look, level, colour)
    if (hidden) {
      g.setTransform(1, 0, 0, 1, 0, 0)
      g.globalCompositeOperation = 'source-in'
      g.fillStyle = getComputedStyle(canvas).color
      g.fillRect(0, 0, canvas.width, canvas.height)
    }
  })
</script>

<script module lang="ts">
  import { finds } from './island'
</script>

<canvas bind:this={canvas} style:width="{size}px" style:height="{size}px" aria-hidden="true"></canvas>

<style>
  canvas {
    display: block;
    flex: none;
    color: color-mix(in srgb, var(--muted) 45%, var(--surface));
  }
</style>
