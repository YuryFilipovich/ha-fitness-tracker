<script lang="ts">
  import PersonForm from './PersonForm.svelte'
  import type { Me, Person } from './people'

  let {
    people,
    me,
    onsaved,
    onlink,
  }: {
    people: Person[]
    me: Me
    onsaved: (p: Person) => void
    onlink: (id: number) => void
  } = $props()

  let editing = $state<number | 'new' | null>(null)
  const mine = $derived(people.find((p) => p.id === me.person_id))

  function saved(p: Person) {
    editing = null
    onsaved(p)
  }
</script>

<h2>People</h2>
{#each people as p (p.id)}
  {#if editing === p.id}
    <PersonForm person={p} onsaved={saved} oncancel={() => (editing = null)} />
  {:else}
    <div class="card person">
      <span class="dot" style:background={p.colour}></span>
      <div class="about">
        <strong>{p.name}</strong>
        <small class="muted">
          {p.step_goal ? `${p.step_goal.toLocaleString('en-GB')} steps in ${p.goal_year}` : 'No step goal'}
          · {p.step_sensor ? 'steps are automatic' : 'no steps sensor yet'}
        </small>
      </div>
      <button class="btn" onclick={() => (editing = p.id)} aria-label="Edit {p.name}">Edit</button>
    </div>
  {/if}
{/each}
{#if editing === 'new'}
  <PersonForm onsaved={saved} oncancel={() => (editing = null)} />
{:else}
  <button class="btn" onclick={() => (editing = 'new')}>Add a person</button>
{/if}

<h2 class="next">This login</h2>
<div class="card login">
  {#if me.user}
    <p>
      Home Assistant says you are <strong>{me.user.name || 'a user without a name'}</strong>.
      {mine ? `The app opens on ${mine.name}.` : 'This login is not linked to a person yet.'}
    </p>
  {:else}
    <p>Home Assistant did not say who is logged in, so this phone remembers the person you choose.</p>
  {/if}
  <label for="link">Open the app as</label>
  <select id="link" value={me.person_id ?? ''} onchange={(e) => onlink(Number(e.currentTarget.value))}>
    {#if !mine}<option value="" disabled>Choose a person</option>{/if}
    {#each people as p (p.id)}<option value={p.id}>{p.name}</option>{/each}
  </select>
</div>

<style>
  .person {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }
  .dot {
    flex: none;
    width: 14px;
    height: 14px;
    border-radius: 50%;
  }
  .about {
    flex: 1;
    min-width: 0;
    display: grid;
  }
  .next {
    margin-top: 1rem;
  }
  .login {
    display: grid;
    gap: 0.75rem;
  }
  label {
    font-weight: 600;
  }
</style>
