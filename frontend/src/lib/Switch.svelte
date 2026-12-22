<script lang="ts">
  /** A setting that is on or off. It only moves once `onchange` has changed `on`. */
  let { title, about, on, disabled, onchange }: {
    title: string
    about: string
    on: boolean
    disabled: boolean
    onchange: (on: boolean) => void
  } = $props()
</script>

<label>
  <span>
    <strong>{title}</strong>
    <small class="muted">{about}</small>
  </span>
  <input
    type="checkbox"
    role="switch"
    checked={on}
    {disabled}
    onchange={(e) => {
      const wanted = e.currentTarget.checked
      e.currentTarget.checked = on
      onchange(wanted)
    }}
  />
</label>

<style>
  label {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    cursor: pointer;
  }
  span {
    display: grid;
    min-width: 0;
    overflow-wrap: anywhere;
    gap: 0.25rem;
  }
  input {
    flex: none;
    appearance: none;
    position: relative;
    width: 56px;
    height: 32px;
    margin: 0;
    border-radius: 16px;
    background: var(--muted);
    cursor: pointer;
    transition: background 0.15s;
  }
  input::before {
    content: '';
    position: absolute;
    top: 4px;
    left: 4px;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background: var(--surface);
    transition: translate 0.15s;
  }
  input:checked {
    background: var(--accent);
  }
  input:checked::before {
    translate: 24px 0;
  }
  input:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
