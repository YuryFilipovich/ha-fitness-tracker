<script lang="ts">
  import { matching, type Sensor } from './people'

  /**
   * A text field that suggests sensors while someone types. The list is drawn here and not
   * by a <datalist>: the Home Assistant app on Android shows that one without a background.
   */
  let { label, value, sensors, note, onchange }: {
    label: string
    value: string
    sensors: Sensor[]
    /** What the chosen sensor says now, or why it cannot be used. */
    note: { text: string; bad?: boolean }
    onchange: (value: string) => void
  } = $props()

  const id = $props.id()

  // A home can have thousands of sensors.
  const most = 50

  let wanted = $state(false)
  let active = $state(-1)
  const found = $derived(wanted ? matching(sensors, value) : [])
  const shown = $derived(found.slice(0, most))
  // Nothing is left to choose once the whole name is there.
  const open = $derived(found.length > 0 && !(found.length === 1 && found[0].entity_id === value))

  function show() {
    wanted = true
    active = -1
  }

  function choose(s: Sensor) {
    onchange(s.entity_id)
    wanted = false
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.isComposing) return
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      const down = e.key === 'ArrowDown'
      if (!open) show()
      else active = down ? (active + 1) % shown.length : (active <= 0 ? shown.length : active) - 1
    } else if (open && e.key === 'Enter' && shown[active]) {
      e.preventDefault()
      choose(shown[active])
    } else if (open && e.key === 'Escape') {
      e.preventDefault()
      wanted = false
    }
  }

  const intoView = (node: HTMLElement) => node.scrollIntoView({ block: 'nearest' })
</script>

<div class="field">
  <label for={id}>{label}</label>
  <div class="sensor">
    <input
      {id}
      {value}
      oninput={(e) => {
        onchange(e.currentTarget.value.trim())
        show()
      }}
      onclick={show}
      onblur={() => (wanted = false)}
      {onkeydown}
      role="combobox"
      aria-autocomplete="list"
      aria-expanded={open}
      aria-controls={open ? `${id}-list` : undefined}
      aria-activedescendant={open && active >= 0 ? `${id}-${active}` : undefined}
      placeholder="sensor."
      autocapitalize="none"
      autocomplete="off"
      autocorrect="off"
      spellcheck="false"
    />
    {#if open}
      <!-- The field keeps the focus, or the list would close before the tap counts. -->
      <div class="list" role="presentation" onmousedown={(e) => e.preventDefault()} {@attach intoView}>
        <ul id="{id}-list" role="listbox" aria-label="Sensors">
          {#each shown as s, i (s.entity_id)}
            <!-- The keys are handled by the field, which has the focus. -->
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <li
              id="{id}-{i}"
              role="option"
              aria-selected={i === active}
              onclick={() => choose(s)}
              {@attach i === active && intoView}
            >
              {s.entity_id}
              <small class="muted">{s.name}</small>
            </li>
          {/each}
        </ul>
        {#if found.length > most}<small class="more muted">{found.length - most} more. Keep typing to find them.</small>{/if}
      </div>
    {/if}
  </div>
  {#if note.text}<small class={note.bad ? 'error' : 'muted'}>{note.text}</small>{/if}
</div>

<style>
  .field {
    display: grid;
    gap: 0.375rem;
    min-width: 0;
  }
  label {
    font-size: 0.9375rem;
    font-weight: 600;
  }
  .sensor {
    position: relative;
  }
  .list {
    position: absolute;
    inset: calc(100% + 4px) 0 auto;
    /* Below the bar with the tabs, which is 8. */
    z-index: 7;
    max-height: min(17rem, 40dvh);
    display: flex;
    flex-direction: column;
    overflow: hidden;
    /* Room for that bar when the list is scrolled into view. */
    scroll-margin-bottom: calc(72px + env(safe-area-inset-bottom));
    background: var(--surface-2);
    border: 1px solid var(--line);
    border-radius: 12px;
    box-shadow: 0 8px 24px rgb(0 0 0 / 0.35);
  }
  ul {
    overflow-y: auto;
    overscroll-behavior: contain;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    align-content: center;
    min-height: 48px;
    padding: 0.5rem 0.75rem;
    line-height: 1.3;
    overflow-wrap: anywhere;
    cursor: pointer;
  }
  li + li {
    border-top: 1px solid var(--line);
  }
  li[aria-selected='true'] {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
    border-radius: 12px;
  }
  @media (hover: hover) {
    li:hover {
      background: var(--surface);
    }
  }
  .more {
    display: block;
    padding: 0.625rem 0.75rem;
    border-top: 1px solid var(--line);
  }
</style>
