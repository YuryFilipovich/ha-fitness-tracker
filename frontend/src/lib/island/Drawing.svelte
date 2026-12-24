<script lang="ts">
  import { building } from './buildings'
  import type { FindId, Look } from './island'
  import { Pen } from './pen'
  import { chest, rainbow, ship, wonder } from './wonders'

  /** One building or find by itself. */
  let { of, level = 3, colour, size = 64, hidden = false, fill = false }: {
    of: Look | FindId | 'ship' | 'chest' | 'open chest'
    /** From 1 to 5 for a building, and to 4 for a find. */
    level?: number
    colour: string
    size?: number
    /** Only its shape, for what is still to be found. */
    hidden?: boolean
    /** As big as it fits, also what is small while common. */
    fill?: boolean
  } = $props()

  const own: Record<string, Extent[]> = {
    rainbow: [[42, 42, 47, 2]],
    balloon: [[22, 22, 68, 2], [28, 28, 90, 2], [46, 48, 90, 2], [46, 48, 106, 2]],
    ship: [[30, 30, 48, 10]],
    chest: [[20, 24, 44, 5]],
    'open chest': [[28, 28, 60, 5]],
  }
  const middle = (e: Extent) => ({ wide: Math.max(e[0] + e[1], e[2] + e[3]) + 6, x: (e[1] - e[0]) / 2, y: (e[3] - e[2]) / 2 })

  let canvas: HTMLCanvasElement
  $effect(() => {
    const g = canvas.getContext('2d')
    if (!g) return
    const ratio = Math.min(2, window.devicePixelRatio || 1) * 1.5
    canvas.width = canvas.height = size * ratio
    const pen = new Pen(g, 1, 0, 2)
    const all = own[of] ?? extents[of as keyof typeof extents]
    const [at, most] = [middle(all[Math.min(level, all.length) - 1]), middle(all[all.length - 1])]
    // What is small when common looks smaller, but not tiny.
    const scale = (size * ratio) / Math.max(at.wide, most.wide * (fill ? 0.4 : 0.7))
    g.setTransform(scale, 0, 0, scale, canvas.width / 2 - at.x * scale, canvas.height / 2 - at.y * scale)
    if (of === 'rainbow') rainbow(pen, 40, level)
    else if (of === 'ship') ship(pen, 0)
    else if (of === 'chest' || of === 'open chest') chest(pen, of !== 'chest')
    else if (of in finds) wonder(pen, of as Exclude<FindId, 'rainbow'>, level, colour)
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
  import { extents, type Extent } from './extents'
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
