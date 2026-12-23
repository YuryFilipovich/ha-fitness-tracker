<script lang="ts">
  import { explain } from './api'
  import Switch from './Switch.svelte'

  /** A card with one switch that is saved at once. */
  let { part, title, about, on, disabled = false, save }: {
    /** Its name for own CSS. */
    part: string
    title: string
    about: string
    on: boolean
    disabled?: boolean
    save: (on: boolean) => Promise<void>
  } = $props()

  let busy = $state(false)
  let error = $state('')

  async function set(wanted: boolean) {
    busy = true
    error = ''
    try {
      await save(wanted)
    } catch (err) {
      error = explain(err)
    } finally {
      busy = false
    }
  }
</script>

<div data-part={part} class="card">
  <Switch {title} {about} {on} disabled={busy || disabled} onchange={set} />
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</div>
