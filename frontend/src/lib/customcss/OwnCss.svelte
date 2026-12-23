<script lang="ts">
  import { example } from './example'
  import { ownCss } from './own-css.svelte'

  /** `owner` is the person whose look this is: the one who uses this login or phone. */
  let { owner }: { owner: string } = $props()

  const guide = 'https://github.com/YuryFilipovich/ha-fitness-tracker/blob/main/docs/custom-css.md'
  /** Few people need it, so it starts closed. What someone saved or began is always in view. */
  let open = $state(ownCss.saved !== '' || ownCss.draft !== '')
  const changed = $derived(ownCss.draft !== ownCss.saved)
</script>

<div class="card" data-part="own-css">
  <p>
    The app has its default look until you add your own CSS here. It changes the app for
    <strong>{owner}</strong> on every device, and for nobody else.
    <a href={guide} target="_blank" rel="noreferrer">Names and colours you can use</a>
  </p>
  {#if !ownCss.allowed}
    <p role="status">Own CSS is switched off in the app’s configuration in Home Assistant, so everyone sees the default look.</p>
  {/if}
  {#if !open}
    <button type="button" class="btn" data-needed onclick={() => (open = true)}>Write your own CSS</button>
  {:else}
    <label for="own-css">Your CSS</label>
    <textarea
      id="own-css"
      data-needed
      rows="10"
      spellcheck="false"
      autocapitalize="off"
      autocomplete="off"
      bind:value={ownCss.draft}
    ></textarea>
    {#if ownCss.problem}<p class="error" role="alert">{ownCss.problem}</p>{/if}
    <div class="buttons">
      <button
        type="button"
        class="btn primary"
        data-needed
        disabled={!ownCss.allowed || ownCss.busy || ownCss.left > 0 || !changed || !ownCss.draft.trim()}
        onclick={() => ownCss.try()}>Try it</button
      >
      {#if !ownCss.draft.trim()}
        <button type="button" class="btn" onclick={() => (ownCss.draft = example)}>Start with an example</button>
      {/if}
      {#if ownCss.saved}
        <button type="button" class="btn" data-needed disabled={ownCss.busy} onclick={() => ownCss.reset()}>Use the default look</button>
      {/if}
    </div>
    <small class="muted">A trial lasts 30 seconds. If you do not keep it, for example because you can no longer see the button, the app goes back by itself.</small>
  {/if}
</div>

<style>
  .card {
    display: grid;
    gap: 0.75rem;
  }
  label {
    font-weight: 600;
  }
  a {
    color: inherit;
  }
  textarea {
    font-family: ui-monospace, Consolas, monospace;
    line-height: 1.5;
    resize: vertical;
    tab-size: 2;
  }
  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
</style>
