<script module lang="ts">
  const paths = {
    today: 'M12 3a9 9 0 1 0 9 9M12 8v4l3 2',
    progress: 'M5 20v-6M12 20V5M19 20v-9',
    wrapped: 'M8 4h11v13M5 8h10v12H5z',
    days: 'M4 7a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v11a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2zM4 10h16M8 3v4M16 3v4',
    running: 'M12.500 5a1.500 1.500 0 1 0 3 0a1.500 1.500 0 1 0-3 0M6 11l3.500-3l4 1.500l-2.500 4.500l3 2.500v4.500M10.500 15.500L8 18.500H4M14 10.500l2 2.500h3.500',
    together: 'M5.500 8a3 3 0 1 0 6 0a3 3 0 1 0-6 0M3 20c0-4 2-6 5.500-6s5.500 2 5.500 6M15 5.200a3 3 0 0 1 0 5.600M17 14.500c2.500.600 4 2.500 4 5.500',
    journey: 'M9 5.500a2.500 2.500 0 1 0-5 0c0 2 2.500 4.500 2.500 4.500S9 7.500 9 5.500zM20 14.500a2.500 2.500 0 1 0-5 0c0 2 2.500 4.500 2.500 4.500s2.500-2.500 2.500-4.500zM6.500 13.500c0 7 6 2 7.500 7',
    grow: 'M14 4h6v6M10 20H4v-6M20 4l-7 7M4 20l7-7',
    shrink: 'M20 10h-6V4M4 14h6v6M14 10l7-7M10 14l-7 7',
    steps: 'M7 4c2 0 3 2 3 4.500S9 13 7.500 13S5 11 5 8.500S5.500 4 7 4M5.500 16h3.500v1.500a1.700 1.700 0 0 1-3.500 0zM17 7c1.500 0 2 2 2 4.500S18 16 16.500 16S14 14 14 11.500S15 7 17 7M15 19h3.500v.500a1.700 1.700 0 0 1-3.500 0z',
    balance: 'M12 4v16M8 20h8M5 7h14M5 7l-3 7h6zM19 7l-3 7h6z',
    dumbbell: 'M8 12h8M5.500 7v10M8 6v12M16 6v12M18.500 7v10M3 10v4M21 10v4',
    repeat: 'M4 11a7 7 0 0 1 12-4l3 3M19 5v5h-5M20 13a7 7 0 0 1-12 4l-3-3M5 19v-5h5',
    timer: 'M5 13.500a7 7 0 1 0 14 0a7 7 0 1 0-14 0M12 10v3.500M10 3h4',
    flag: 'M6 21V4h12l-3 4l3 4H6',
    settings: 'M4 7h9M17 7h3M4 17h3M11 17h9M13 7a2 2 0 1 0 4 0a2 2 0 1 0-4 0M7 17a2 2 0 1 0 4 0a2 2 0 1 0-4 0',
    flame: 'M12 3c1 4 6 6 6 11a6 6 0 0 1-12 0c0-2 1-3.500 2-4.500c.3 1.500 1 2.500 2 3c0-3.500 0-6.500 2-9.500z',
    check: 'M5 12.500l4.500 4.500L19 7.500',
    lock: 'M7 11V8a5 5 0 0 1 10 0v3M6 11h12v9H6z',
    up: 'M12 19V5M6 11l6-6l6 6',
    down: 'M12 5v14M6 13l6 6l6-6',
    left: 'M15 5l-7 7l7 7',
    right: 'M9 5l7 7l-7 7',
    pause: 'M9 6v12M15 6v12',
    rest: 'M20 14.500a8.500 8.500 0 1 1-10.500-10.500a7 7 0 0 0 10.500 10.500z',
    sick: 'M10 14V5.500a2 2 0 0 1 4 0V14a4 4 0 1 1-4 0zM12 9v7.500',
    holiday: 'M8 12a4 4 0 1 0 8 0a4 4 0 1 0-8 0M12 3v2M12 19v2M3 12h2M19 12h2M5.600 5.600L7 7M17 17l1.400 1.400M5.600 18.400L7 17M17 7l1.400-1.400',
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
