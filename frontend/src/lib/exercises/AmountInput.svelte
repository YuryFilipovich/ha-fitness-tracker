<script lang="ts">
  import { typedNumber } from '../key'
  import type { Unit } from './log'

  let { unit, amount, label, onchange }: {
    unit: Unit
    amount: number | null
    label: string
    onchange: (amount: number | null) => void
  } = $props()

  // Kilometres and kilograms are typed with decimals and stored as metres and grams.
  const decimal = $derived(unit === 'kilometres' || unit === 'weight')
  const suffix = $derived({ reps: '', seconds: '', metres: 'm', kilometres: 'km', weight: 'kg' }[unit])
  let typed = $state('')
  const thousandths = (text: string) => {
    const n = typedNumber(text)
    return n === null || Number.isNaN(n) ? null : Math.round(n * 1000)
  }
  // What was typed stays as it is, such as "12.", until something else changes the amount.
  const text = $derived(!decimal ? (amount ?? '') : thousandths(typed) === amount ? typed : amount === null ? '' : amount / 1000)

  let first = $state<HTMLInputElement>()

  /** Must run inside the tap that opened the form: iOS then shows the number pad. */
  export function focus() {
    first?.focus()
    first?.select()
  }

  const digits = (text: string) => {
    const only = text.replace(/\D/g, '').slice(0, 6)
    return only === '' ? null : Number(only)
  }

  const minutes = $derived(amount === null ? null : Math.floor(amount / 60))
  const seconds = $derived(amount === null ? null : amount % 60)

  // Typing 90 in the seconds field is allowed. It turns into 1:30 on leaving the field.
  // The minutes are held meanwhile, so the 1 in 1:30 is not counted twice.
  let typedSeconds = $state<string | null>(null)
  let typedMinutes = $state<number | null>(null)

  function setTime(m: number | null, s: number | null) {
    onchange(m === null && s === null ? null : (m ?? 0) * 60 + (s ?? 0))
  }
</script>

{#if unit !== 'seconds'}
  <div class={['plain', { suffixed: suffix }]}>
    <input
      bind:this={first}
      class="number"
      type="text"
      inputmode={decimal ? 'decimal' : 'numeric'}
      pattern={decimal ? undefined : '[0-9]*'}
      autocomplete="off"
      aria-label={label}
      placeholder="0"
      value={text}
      onfocus={(e) => e.currentTarget.select()}
      oninput={(e) => {
        typed = e.currentTarget.value
        onchange(decimal ? thousandths(typed) : digits(typed))
      }}
    />
    {#if suffix}<span aria-hidden="true">{suffix}</span>{/if}
  </div>
{:else}
  <div class="time">
    <input
      bind:this={first}
      class="number"
      type="text"
      inputmode="numeric"
      pattern="[0-9]*"
      autocomplete="off"
      aria-label="{label}, minutes"
      placeholder="0"
      value={(typedSeconds === null ? minutes : typedMinutes) ?? ''}
      onfocus={(e) => e.currentTarget.select()}
      oninput={(e) => setTime(digits(e.currentTarget.value), seconds)}
    />
    <span aria-hidden="true">:</span>
    <input
      class="number"
      type="text"
      inputmode="numeric"
      pattern="[0-9]*"
      autocomplete="off"
      aria-label="{label}, seconds"
      placeholder="00"
      value={typedSeconds ?? (seconds === null ? '' : String(seconds).padStart(2, '0'))}
      onfocus={(e) => {
        typedSeconds = e.currentTarget.value
        typedMinutes = minutes
        e.currentTarget.select()
      }}
      oninput={(e) => {
        typedSeconds = e.currentTarget.value
        setTime(typedMinutes, digits(typedSeconds))
      }}
      onblur={() => (typedSeconds = null)}
    />
  </div>
{/if}

<style>
  .number {
    width: 100%;
    min-width: 0;
    height: 88px;
    padding: 0;
    border: 0;
    border-radius: 14px;
    background: var(--surface-2);
    color: var(--text);
    font: inherit;
    font-size: 3.5rem;
    font-weight: 700;
    text-align: center;
  }
  .number:focus {
    outline: 2px solid var(--accent);
  }
  .number::placeholder {
    color: var(--muted);
    opacity: 0.6;
  }
  .plain {
    position: relative;
  }
  .plain span {
    position: absolute;
    right: 14px;
    bottom: 8px;
    color: var(--muted);
    font-weight: 600;
  }
  .suffixed .number {
    padding: 0 var(--side, 40px);
  }
  .time {
    display: grid;
    grid-template-columns: 1fr auto 1fr;
    align-items: center;
    gap: 8px;
    font-size: 3rem;
    font-weight: 700;
  }
</style>
