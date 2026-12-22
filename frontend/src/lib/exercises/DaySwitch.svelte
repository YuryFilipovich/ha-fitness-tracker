<script lang="ts">
  import { addDays, firstDate, formatDate } from './log'

  let { date, today, disabled, onchange }: {
    date: string
    today: string
    disabled: boolean
    onchange: (date: string) => void
  } = $props()

  const yesterday = $derived(addDays(today, -1))
  const other = $derived(date !== today && date !== yesterday)

  function openPicker(event: MouseEvent & { currentTarget: HTMLInputElement }) {
    try {
      event.currentTarget.showPicker()
    } catch {
      // The browser opens it by itself.
    }
  }
</script>

<div class="days" role="group" aria-label="Day">
  <button type="button" aria-pressed={date === today} {disabled} onclick={() => onchange(today)}>Today</button>
  <button type="button" aria-pressed={date === yesterday} {disabled} onclick={() => onchange(yesterday)}>Yesterday</button>
  <label class={{ active: other }}>
    <span>{other ? formatDate(date) : 'Other day'}</span>
    <input
      type="date"
      aria-label="Other day"
      min={firstDate}
      max={today}
      value={date}
      {disabled}
      onclick={openPicker}
      onchange={(e) => {
        const picked = e.currentTarget.value
        // On a PC the year is typed digit by digit: 0002, 0020, 0202.
        if (picked && picked < firstDate) return
        if (picked && picked <= today) onchange(picked)
        else e.currentTarget.value = date
      }}
    />
  </label>
</div>

<style>
  .days {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 4px;
    padding: 4px;
    border-radius: 14px;
    background: var(--surface);
  }
  button,
  label {
    position: relative;
    display: grid;
    place-items: center;
    min-height: 44px;
    border: 0;
    border-radius: 10px;
    background: none;
    color: var(--muted);
    font: inherit;
    font-size: 0.95rem;
    text-align: center;
    cursor: pointer;
  }
  label {
    overflow: hidden;
  }
  button[aria-pressed='true'],
  label.active {
    background: var(--surface-2);
    color: var(--text);
    font-weight: 600;
  }
  input {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    opacity: 0;
    font-size: 16px;
    cursor: pointer;
  }
  button:focus-visible,
  label:focus-within {
    outline: 2px solid var(--accent);
  }
</style>
