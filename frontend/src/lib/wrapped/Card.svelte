<script lang="ts" module>
  export const WIDTH = 1080
  export const HEIGHT = 1350
</script>

<script lang="ts">
  import {
    amount,
    count,
    day,
    daysInYear,
    duration,
    finale,
    inWords,
    marathons,
    monthNames,
    raceFacts,
    top,
    trained,
    weekdayNames,
    type Card,
    type Summary,
  } from './story'

  // Everything that shapes a card is an attribute, not CSS, because the saved image
  // is made from this SVG alone. CSS only adds the entrance on screen.
  let { card, summary, name, live = false }: { card: Card; summary: Summary; name: string; live?: boolean } = $props()

  const ORANGE = '#f0701c'
  const TEAL = '#00a888'
  const MAGENTA = '#c23f9a'
  const BLUE = '#338ced'
  const INK = '#14171c'
  const grounds = {
    dark: { bg: '#0b0d11', text: '#f4f5f7', soft: '#9aa3ae', faint: '#2a3038' },
    light: { bg: '#ffffff', text: INK, soft: '#5a6370', faint: '#d3d7dd' },
    steps: { bg: ORANGE, text: INK, soft: INK, faint: '#c95a12' },
    run: { bg: MAGENTA, text: '#ffffff', soft: '#ffffff', faint: '#9d2f7b' },
    exercise: { bg: TEAL, text: INK, soft: INK, faint: '#008a70' },
    sleep: { bg: BLUE, text: INK, soft: INK, faint: '#2873c4' },
  }
  const g = $derived(grounds[card.ground])

  const LEFT = 84
  const INNER = WIDTH - 2 * LEFT

  /** The largest size, up to max, at which text fits the width. Widths are Onest's, bold. */
  function fit(text: string, max: number, width = INNER): number {
    let em = 0
    for (const c of text) em += /[.,' ilj]/.test(c) ? 0.3 : /[mwMW]/.test(c) ? 0.92 : /[A-Z]/.test(c) ? 0.72 : 0.63
    return Math.min(max, Math.floor(width / em))
  }

  const total = $derived(daysInYear(summary.year))
  /** A point on a ring that starts on 1 January at the top. */
  function polar(cx: number, cy: number, r: number, index: number): [number, number] {
    const a = ((index + 0.5) / total) * 2 * Math.PI - Math.PI / 2
    return [cx + r * Math.cos(a), cy + r * Math.sin(a)]
  }
  function spoke(cx: number, cy: number, from: number, to: number, index: number): string {
    const [x1, y1] = polar(cx, cy, from, index)
    const [x2, y2] = polar(cx, cy, to, index)
    return `M${x1.toFixed(1)} ${y1.toFixed(1)}L${x2.toFixed(1)} ${y2.toFixed(1)}`
  }
  const dayIndex = (date: string) => (Date.parse(date) - Date.UTC(summary.year, 0, 1)) / 86_400_000

  const daily = $derived(summary.steps?.daily ?? [])
  const mostSteps = $derived(summary.steps?.best.value ?? 1)
  const calendar = $derived(summary.active?.calendar ?? '')
  const exercised = (i: number) => calendar[i] === '2' || calendar[i] === '3'

  /** A column with a rounded top that stands on y. */
  function column(x: number, y: number, w: number, h: number): string {
    const r = Math.min(10, h, w / 2)
    return `M${x} ${y}v${-(h - r)}q0 ${-r} ${r} ${-r}h${w - 2 * r}q${r} 0 ${r} ${r}v${h - r}z`
  }
  /** A bar with a rounded end that starts at x. */
  function bar(x: number, y: number, w: number, h: number): string {
    const r = Math.min(10, w, h / 2)
    return `M${x} ${y}h${w - r}q${r} 0 ${r} ${r}v${h - 2 * r}q0 ${r} ${-r} ${r}h${-(w - r)}z`
  }

  /** The most even grid of n marks that fills the space. */
  function grid(n: number, width: number, height: number) {
    let cols = 1
    while (Math.ceil(n / cols) * (width / cols) > height) cols++
    return { cols, cell: Math.min(width / cols, 150) }
  }
</script>

{#snippet head(y = 170, max = 210)}
  <text class="rise" x={LEFT} {y} font-size={fit(card.title, 52)} font-weight="500" fill={g.text}>{card.title}</text>
  <text
    class="rise late"
    x={LEFT - 6}
    y={y + 40 + fit(card.value, max) * 0.78}
    font-size={fit(card.value, max)}
    font-weight="700"
    letter-spacing="-0.03em"
    fill={g.text}>{card.value}</text
  >
{/snippet}

{#snippet notes(bottom = 1190)}
  {const size = $derived(Math.min(...card.notes.map((line) => fit(line, 44))))}
  {#each card.notes as line, i (i)}
    <text
      class="rise late"
      x={LEFT}
      y={bottom - (card.notes.length - 1 - i) * 60}
      font-size={size}
      font-weight="500"
      fill={g.text}>{line}</text
    >
  {/each}
{/snippet}

{#snippet columns(values: (number | null)[], fill: (index: number) => string, label?: (v: number) => string)}
  {const most = $derived(Math.max(...values.map((v) => v ?? 0)))}
  {#each values as v, i (i)}
    {const x = $derived(LEFT + i * (INNER / 12))}
    {#if v}
      <path class="up" style:--i={i} d={column(x + 10, 1000, 56, (v / most) * 440)} fill={fill(i)} />
      {#if label}
        <text x={x + 38} y={980 - (v / most) * 440} font-size="26" font-weight="600" text-anchor="middle" fill={g.text}>
          {label(v)}
        </text>
      {/if}
    {/if}
    <text x={x + 38} y="1048" font-size="30" font-weight="500" text-anchor="middle" fill={g.soft}>
      {monthNames[i][0]}
    </text>
  {/each}
{/snippet}

{#snippet facts(items: { label: string; value: string; note: string }[], colour: string)}
  {#each items as f, i (f.label)}
    {const y = $derived(560 + i * 190)}
    <g class="rise" style:--i={i * 2}>
      <rect x={LEFT} y={y - 40} width="14" height="130" rx="7" fill={colour} />
      <text x={LEFT + 46} {y} font-size="38" font-weight="500" fill={g.soft}>{f.label}</text>
      <text x={LEFT + 44} y={y + 84} font-size={fit(f.value, 84, 560)} font-weight="700" letter-spacing="-0.02em" fill={g.text}>
        {f.value}
      </text>
      <text x={WIDTH - LEFT} y={y + 84} font-size="36" font-weight="500" text-anchor="end" fill={g.soft}>{f.note}</text>
    </g>
  {/each}
{/snippet}

<svg
  viewBox="0 0 {WIDTH} {HEIGHT}"
  xmlns="http://www.w3.org/2000/svg"
  role="img"
  aria-label={inWords(card, summary)}
  font-family="'Onest Variable', system-ui, sans-serif"
  class={{ live }}
>
  <rect width={WIDTH} height={HEIGHT} fill={g.bg} />

  {#if card.id === 'cover'}
    {#each { length: total } as _, i (i)}
      {const steps = $derived(daily[i])}
      <path
        class="spoke"
        style:--i={i}
        d={spoke(540, 600, 290, steps ? 300 + (steps / mostSteps) * 170 : 294, i)}
        stroke={steps ? ORANGE : g.faint}
        stroke-width="3.4"
        stroke-linecap="round"
      />
      {#if exercised(i)}
        {const [x, y] = $derived(polar(540, 600, 268, i))}
        <circle class="spoke" style:--i={i} cx={x} cy={y} r="3.4" fill={TEAL} />
      {/if}
    {/each}
    <text x="540" y="560" font-size={fit(card.title, 56, 400)} font-weight="500" text-anchor="middle" fill={g.text}>
      {card.title}
    </text>
    <text x="540" y="700" font-size="164" font-weight="700" letter-spacing="-0.03em" text-anchor="middle" fill={g.text}>
      {card.value}
    </text>
    <text x="540" y="1172" font-size="40" font-weight="500" text-anchor="middle" fill={g.text}>{card.notes[0]}</text>
    <g font-size="34" fill={g.soft}>
      {#if summary.steps && /[23]/.test(calendar)}
        <circle cx="372" cy="1223" r="9" fill={ORANGE} /><text x="394" y="1235">steps</text>
        <circle cx="552" cy="1223" r="9" fill={TEAL} /><text x="574" y="1235">exercise</text>
      {:else}
        <text x="540" y="1235" text-anchor="middle">{summary.steps ? 'Longer means more steps' : /[23]/.test(calendar) ? 'Dots are exercise days' : ''}</text>
      {/if}
    </g>
  {:else if card.id === 'steps' && summary.steps}
    {@render head()}
    {#each daily as steps, i (i)}
      {#if steps}
        {const w = $derived(INNER / total)}
        {const h = $derived((steps / mostSteps) * 420)}
        <rect class="up" style:--i={i / 30} x={LEFT + i * w} y={900 - h} width={w * 0.72} height={h} fill={INK} />
      {/if}
    {/each}
    <rect x={LEFT} y="900" width={INNER} height="3" fill={INK} />
    <text x={LEFT} y="948" font-size="30" font-weight="500" fill={g.text}>1 January</text>
    <text x={WIDTH - LEFT} y="948" font-size="30" font-weight="500" text-anchor="end" fill={g.text}>31 December</text>
    {@render notes()}
  {:else if card.id === 'months' && summary.steps}
    {@render head()}
    {const best = $derived(top(summary.steps.months))}
    {@render columns(summary.steps.months, (i) => (i === best ? ORANGE : '#4a525d'))}
    {@render notes()}
  {:else if card.id === 'distance' && summary.distance}
    {@render head()}
    {const n = $derived(marathons(summary.distance.total_km))}
    {const { cols, cell } = $derived(grid(Math.max(n, 1), INNER, 560))}
    {#each { length: n } as _, i (i)}
      <circle
        class="pop"
        style:--i={i / 6}
        cx={LEFT + ((i % cols) + 0.5) * cell}
        cy={500 + (Math.floor(i / cols) + 0.5) * cell}
        r={cell * 0.4}
        fill={ORANGE}
      />
    {/each}
    {#if n === 0}
      <rect x={LEFT} y="700" width={INNER} height="24" rx="12" fill={g.faint} />
      <rect x={LEFT} y="700" width={Math.max(24, (INNER * summary.distance.total_km) / 42.195)} height="24" rx="12" fill={ORANGE} />
    {/if}
    {@render notes()}
  {:else if card.id === 'best-day' && summary.steps}
    {@render head()}
    {const average = $derived(summary.steps.average)}
    <path class="right" d={bar(LEFT, 560, INNER, 150)} fill={INK} />
    <text x={LEFT + 32} y="652" font-size="44" font-weight="600" fill={ORANGE}>That day</text>
    <path class="right" d={bar(LEFT, 790, INNER * (average / mostSteps), 150)} fill={g.faint} />
    <text x={LEFT + 32} y="882" font-size="44" font-weight="600" fill={INK}>
      {average / mostSteps > 0.62 ? `Average day, ${count(average)}` : count(average)}
    </text>
    {#if average / mostSteps <= 0.62}
      <text x={LEFT + INNER * (average / mostSteps) + 28} y="882" font-size="40" font-weight="500" fill={INK}>average day</text>
    {/if}
    {@render notes()}
  {:else if card.id === 'weekdays' && summary.steps?.weekdays}
    {@render head()}
    {const values = $derived(summary.steps.weekdays)}
    {#each values as v, i (i)}
      {const y = $derived(500 + i * 84)}
      <text x={LEFT} y={y + 40} font-size="34" font-weight="500" fill={g.text}>{weekdayNames[i].slice(0, 3)}</text>
      <path
        class="right"
        style:--i={i}
        d={bar(LEFT + 100, y, 620 * (v / Math.max(...values)), 54)}
        fill={i === top(values) ? ORANGE : '#4a525d'}
      />
      <text x={LEFT + 122 + 620 * (v / Math.max(...values))} y={y + 40} font-size="34" font-weight="600" fill={g.text}>
        {count(v)}
      </text>
    {/each}
    {@render notes()}
  {:else if card.id === 'runs' && summary.runs}
    {@render head()}
    {#each summary.runs.daily as metres, i (i)}
      {#if metres}
        {const h = $derived((metres / Math.max(...summary.runs.daily)) * 420)}
        <rect class="up" style:--i={i / 30} x={LEFT + (i * (INNER - 5)) / total} y={900 - h} width="5" height={h} rx="2.5" fill={g.text} />
      {/if}
    {/each}
    <rect x={LEFT} y="900" width={INNER} height="3" fill={g.text} />
    <text x={LEFT} y="948" font-size="30" font-weight="500" fill={g.text}>1 January</text>
    <text x={WIDTH - LEFT} y="948" font-size="30" font-weight="500" text-anchor="end" fill={g.text}>31 December</text>
    {@render notes()}
  {:else if card.id === 'race' && summary.runs?.race}
    {@render head()}
    {@render facts(raceFacts(summary.runs.race), MAGENTA)}
    {@render notes()}
  {:else if card.id === 'exercises' && summary.exercises}
    {@render head()}
    {#each trained(summary) as x, i (i)}
      {const y = $derived(505 + i * 67)}
      <g class="rise" style:--i={i} font-size="42" fill={g.text}>
        <text x={LEFT} {y} font-size={fit(x.name, 42, 560)} font-weight="500">{x.name}</text>
        <text x={WIDTH - LEFT} {y} font-weight="700" text-anchor="end">{x.value}</text>
      </g>
    {/each}
    {@render notes()}
  {:else if card.id === 'favourite' && summary.exercises}
    {const x = $derived(summary.exercises.items[0])}
    {@render head()}
    {const items = $derived([
      { label: 'In total', value: amount(x.total, x), note: '' },
      { label: 'Best day', value: amount(x.best_day.value, x), note: day(x.best_day.date) },
      x.best_set && {
        label: x.unit === 'seconds' ? 'Longest hold' : x.unit === 'weight' ? 'Heaviest set' : 'Best set',
        value: amount(x.best_set.value, x),
        note: day(x.best_set.date),
      },
    ].filter((f) => !!f))}
    {@render facts(items, TEAL)}
    {@render notes()}
  {:else if card.id === 'active'}
    {@render head()}
    {#each { length: total } as _, i (i)}
      {const date = $derived(new Date(Date.UTC(summary.year, 0, i + 1)))}
      {const mark = $derived(calendar[i])}
      <rect
        class="pop"
        style:--i={i / 24}
        x={LEFT + 76 + (date.getUTCDate() - 1) * 27}
        y={470 + date.getUTCMonth() * 50}
        width="23"
        height="42"
        rx="6"
        fill={mark === '3' ? g.text : mark === '2' ? TEAL : mark === '1' ? ORANGE : g.faint}
      />
    {/each}
    {#each monthNames as month, i (i)}
      <text x={LEFT} y={502 + i * 50} font-size="28" font-weight="500" fill={g.soft}>{month.slice(0, 3)}</text>
    {/each}
    <g font-size="34" font-weight="500" fill={g.text}>
      {#if summary.steps?.goal}
        <rect x={LEFT} y="1120" width="23" height="42" rx="6" fill={ORANGE} /><text x={LEFT + 38} y="1153">step target</text>
        <rect x={LEFT + 290} y="1120" width="23" height="42" rx="6" fill={TEAL} /><text x={LEFT + 328} y="1153">exercise</text>
        <rect x={LEFT + 540} y="1120" width="23" height="42" rx="6" fill={g.text} /><text x={LEFT + 578} y="1153">both</text>
      {:else}
        <rect x={LEFT} y="1120" width="23" height="42" rx="6" fill={TEAL} /><text x={LEFT + 38} y="1153">exercise</text>
      {/if}
    </g>
  {:else if card.id === 'streak' && summary.active}
    {const { from, to } = $derived(summary.active.longest)}
    {const [a, b] = $derived([dayIndex(from), dayIndex(to)])}
    <!-- Within the streak, only days off are not active. -->
    {#each { length: total } as _, i (i)}
      {const on = $derived(i >= a && i <= b && calendar[i] !== '0')}
      <path
        class="spoke"
        style:--i={i}
        d={spoke(540, 610, on ? 320 : 350, on ? 440 : 400, i)}
        stroke={on ? ORANGE : g.faint}
        stroke-width="4"
        stroke-linecap="round"
      />
    {/each}
    <text x="540" y="470" font-size="46" font-weight="500" text-anchor="middle" fill={g.text}>{card.title}</text>
    <text x="540" y="700" font-size={fit(card.value, 270, 480)} font-weight="700" letter-spacing="-0.03em" text-anchor="middle" fill={g.text}>
      {card.value}
    </text>
    <text x="540" y="776" font-size="46" font-weight="500" text-anchor="middle" fill={g.text}>days in a row</text>
    <text x="540" y="1190" font-size={fit(card.notes[0], 44)} font-weight="500" text-anchor="middle" fill={g.text}>
      {card.notes[0]}
    </text>
  {:else if card.id === 'sleep' && summary.sleep}
    {@render head()}
    {@render columns(
      summary.sleep.months,
      () => INK,
      (v) => `${Math.floor(v / 60)}:${String(v % 60).padStart(2, '0')}`,
    )}
    {@render notes()}
  {:else if card.id === 'finale'}
    {const figures = $derived(finale(summary))}
    {@render head(150, 170)}
    {#each figures as f, i (f.label)}
      {const x = $derived(LEFT + (i % 2) * 470)}
      {const y = $derived(figures.length > 6 ? 470 + Math.floor(i / 2) * 160 : 500 + Math.floor(i / 2) * 200)}
      <g class="rise" style:--i={i * 2}>
        <text {x} {y} font-size={fit(f.value, 84, 430)} font-weight="700" letter-spacing="-0.02em" fill={g.text}>{f.value}</text>
        <text {x} y={y + 54} font-size="36" font-weight="500" fill={g.soft}>{f.label}</text>
      </g>
    {/each}
    {#each { length: total } as _, i (i)}
      {const w = $derived(INNER / total)}
      {const h = $derived(daily[i] ? (daily[i]! / mostSteps) * 200 : 4)}
      <rect
        class="up"
        style:--i={i / 30}
        x={LEFT + i * w}
        y={1266 - h}
        width={w * 0.72}
        height={h}
        fill={daily[i] ? ORANGE : g.faint}
      />
    {/each}
  {/if}

  <!-- An image is often seen without the others, so each one says whose year it is. -->
  {#if card.id !== 'cover' && card.id !== 'finale'}
    <text x={LEFT} y="1276" font-size={fit(name, 32, 500)} font-weight="600" fill={g.text}>{name}</text>
    <text x={WIDTH - LEFT} y="1276" font-size="32" font-weight="600" text-anchor="end" fill={g.text}>
      {summary.year}{summary.complete ? '' : ` until ${day(summary.to)}`}
    </text>
  {/if}
</svg>

<style>
  svg {
    display: block;
    width: 100%;
    height: auto;
  }
  @media (prefers-reduced-motion: no-preference) {
    .live :is(.rise, .up, .right, .pop, .spoke) {
      animation: 0.6s cubic-bezier(0.2, 0.8, 0.2, 1) backwards;
      animation-delay: calc(var(--i, 0) * 45ms + 120ms);
    }
    .live .rise {
      animation-name: rise;
    }
    .live .late {
      animation-delay: 220ms;
    }
    .live .up {
      animation-name: up;
      transform-box: fill-box;
      transform-origin: bottom;
    }
    .live .right {
      animation-name: right;
      transform-box: fill-box;
      transform-origin: left;
    }
    .live .pop {
      animation-name: pop;
      transform-box: fill-box;
      transform-origin: center;
    }
    .live .spoke {
      animation-name: fade;
      animation-delay: calc(var(--i) * 3ms + 100ms);
    }
  }
  @keyframes rise {
    from {
      opacity: 0;
      transform: translateY(40px);
    }
  }
  @keyframes up {
    from {
      transform: scaleY(0);
    }
  }
  @keyframes right {
    from {
      transform: scaleX(0);
    }
  }
  @keyframes pop {
    from {
      opacity: 0;
      transform: scale(0.3);
    }
  }
  @keyframes fade {
    from {
      opacity: 0;
    }
  }
</style>
