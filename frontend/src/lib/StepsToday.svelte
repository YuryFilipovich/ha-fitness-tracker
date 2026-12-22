<script lang="ts">
  import { api, explain } from './api'
  import type { Person } from './people'

  let { person }: { person: Person } = $props()

  type Answer = { days: { date: string; steps: number | null }[]; last_sync: string | null; today: string }

  let steps = $state<number | null>(null)
  let lastSync = $state<string | null>(null)
  let loaded = $state(false)
  let error = $state('')

  async function load() {
    try {
      const got = await api<Answer>(`api/people/${person.id}/days`)
      steps = got.days.find((d) => d.date === got.today)?.steps ?? null
      lastSync = got.last_sync
      loaded = true
      error = ''
    } catch (err) {
      error = explain(err)
    }
  }

  // The page can stay open for days inside the Home Assistant app.
  $effect(() => {
    load()
    const timer = setInterval(load, 60_000)
    return () => clearInterval(timer)
  })

  function syncTime(iso: string): string {
    const at = new Date(iso)
    const format = (o: Intl.DateTimeFormatOptions) => at.toLocaleString('en-GB', { timeZone: 'Europe/Warsaw', ...o })
    const isToday =
      format({ dateStyle: 'short' }) ===
      new Date().toLocaleString('en-GB', { timeZone: 'Europe/Warsaw', dateStyle: 'short' })
    const clock = format({ hour: '2-digit', minute: '2-digit' })
    return isToday ? clock : `${format({ day: 'numeric', month: 'short' })}, ${clock}`
  }
</script>

<svelte:document onvisibilitychange={() => document.visibilityState === 'visible' && load()} />

<section aria-label="Steps today">
  {#if error}
    <p class="error">{error}</p>
  {:else if !loaded}
    <p class="muted">Loading steps…</p>
  {:else if !person.step_sensor && steps === null}
    <p class="muted">Steps are not automatic yet. Choose the steps sensor in Settings.</p>
  {:else}
    <p>
      {#if steps === null}
        No steps received today yet.
      {:else}
        <strong>{steps.toLocaleString('en-GB')}</strong> steps today
      {/if}
    </p>
    <small class="muted">
      {lastSync ? `Last sync ${syncTime(lastSync)}` : 'The first reading can take a minute.'}
    </small>
  {/if}
</section>

<style>
  strong {
    font-size: 2rem;
    line-height: 1.1;
    font-variant-numeric: tabular-nums;
  }
</style>
