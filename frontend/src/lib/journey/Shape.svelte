<script lang="ts">
  /** A small drawing of a route. */
  let { shape, share = 0 }: { shape: [number, number][]; share?: number } = $props()
  const path = $derived('M' + shape.map(([x, y]) => `${+(x * 56 + 4).toFixed(1)} ${+(y * 56 + 4).toFixed(1)}`).join('L'))
</script>

<svg viewBox="0 0 64 64" aria-hidden="true">
  <path d={path} class="way" />
  {#if share > 0}<path d={path} class="done" pathLength="1" stroke-dasharray="{share} 2" />{/if}
  <circle cx={shape[0][0] * 56 + 4} cy={shape[0][1] * 56 + 4} r="3" />
  <circle cx={shape.at(-1)![0] * 56 + 4} cy={shape.at(-1)![1] * 56 + 4} r="3" />
</svg>

<style>
  svg {
    flex: none;
    width: 64px;
    height: 64px;
  }
  path {
    fill: none;
    stroke-width: 3;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .way {
    stroke: var(--muted);
  }
  .done {
    stroke: var(--steps);
    stroke-width: 4;
  }
  circle {
    fill: var(--text);
  }
</style>
