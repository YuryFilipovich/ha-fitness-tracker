<script module lang="ts">
  const paths = {
    today: 'M12 3a9 9 0 1 0 9 9M12 8v4l3 2',
    progress: 'M5 20v-6M12 20V5M19 20v-9',
    wrapped: 'M8 4h11v13M5 8h10v12H5z',
    days: 'M4 7a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v11a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2zM4 10h16M8 3v4M16 3v4',
    settings: 'M4 7h9M17 7h3M4 17h3M11 17h9M13 7a2 2 0 1 0 4 0a2 2 0 1 0-4 0M7 17a2 2 0 1 0 4 0a2 2 0 1 0-4 0',
    flame: 'M12 3c1 4 6 6 6 11a6 6 0 0 1-12 0c0-2 1-3.500 2-4.500c.3 1.500 1 2.500 2 3c0-3.500 0-6.500 2-9.500z',
    check: 'M5 12.500l4.500 4.500L19 7.500',
    up: 'M12 19V5M6 11l6-6l6 6',
    down: 'M12 5v14M6 13l6 6l6-6',
  }
  export type IconName = keyof typeof paths
</script>

<script lang="ts">
  let { name, size = 22 }: { name: IconName; size?: number } = $props()
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="2"
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"><path d={paths[name]} /></svg
>
