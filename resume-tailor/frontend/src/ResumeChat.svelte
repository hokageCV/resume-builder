<script lang="ts">
  import { tick } from 'svelte'
  import { ChatResume } from '../wailsjs/go/main/App.js'
  import type { main } from '../wailsjs/go/models'

  let { context, units, snapshot, compiling, apply }: {
    context: string
    units: main.EditableUnit[]
    snapshot: () => string
    compiling: boolean
    apply: (edit: main.MatchSuggestion) => void
  } = $props()

  type Proposal = { edit: main.MatchSuggestion; status: 'Pending' | 'Applied' | 'Rejected' | 'Superseded' }
  type Turn = { request: string; reply: string; proposals: Proposal[] }
  let turns = $state<Turn[]>([])
  let draft = $state('')
  let pending = $state('')
  let error = $state('')
  let reviewed = $state('')
  let log: HTMLDivElement
  let composer: HTMLTextAreaElement

  async function send() {
    const request = draft.trim()
    if (!request || pending) return
    const version = snapshot()
    const history = turns.slice(-4).flatMap(turn => [
      `User: ${turn.request}`,
      `Assistant: ${turn.reply}\n${turn.proposals.map(p => `${p.status} ${p.edit.id}: ${p.edit.text}`).join('\n')}`,
    ])
    pending = request
    draft = error = ''
    try {
      const response = ChatResume(request, history, context, units)
      await tick()
      if (log) log.scrollTop = log.scrollHeight
      const result = await response
      if (result.error) throw new Error(result.error)
      if (version !== snapshot()) throw new Error('The resume changed. Send your request again.')
      for (const proposal of turns.at(-1)?.proposals ?? []) {
        if (proposal.status === 'Pending') proposal.status = 'Superseded'
      }
      reviewed = version
      turns.push({
        request, reply: result.summary,
        proposals: (result.suggestions ?? []).map(edit => ({ edit, status: 'Pending' })),
      })
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause)
      draft = request
    } finally {
      pending = ''
      await tick()
      composer?.focus({ preventScroll: true })
    }
  }

  function accept(proposal: Proposal) {
    if (reviewed !== snapshot() || !units.some(u => u.id === proposal.edit.id && u.text === proposal.edit.originalText)) {
      error = 'The resume changed. Request fresh suggestions before applying.'
      return
    }
    apply(proposal.edit)
    reviewed = snapshot()
    proposal.status = 'Applied'
  }
</script>

<section aria-label="Resume chat">
  <div class="thread" bind:this={log} role="log">
    {#if !turns.length && !pending}
      <span class="step">EDIT WITH CHAT</span>
      <h2>What would you like to change?</h2>
      <p>Review each rewrite before it updates this variant. Chat can revise existing summaries, skills, achievements and project bullets. Leaving chat clears the conversation.</p>
      {#each ['Shorten my summary to two sentences.', 'Lead my experience bullets with measurable results.'] as example}
        <button class="example" onclick={() => draft = example}>{example}</button>
      {/each}
    {/if}
    {#each turns as turn}
      <p class="request">{turn.request}</p>
      <p>{turn.reply}</p>
      {#each turn.proposals as proposal}
        <article>
          <strong>{proposal.edit.title || proposal.edit.id}</strong>
          <p>{proposal.edit.rationale}</p>
          <div class="suggestion-diff"><del>{proposal.edit.originalText}</del><span>{proposal.edit.text}</span></div>
          {#if proposal.status === 'Pending' && proposal.edit.id.includes('.')}
            <small>Applying replaces the bullet, including any inline formatting.</small>
          {/if}
          <footer>
            {#if proposal.status === 'Pending'}
              <button class="source-toggle" disabled={!!pending} onclick={() => proposal.status = 'Rejected'}>Reject</button>
              <button class="variant-fork-button" disabled={compiling || !!pending} onclick={() => accept(proposal)}>Apply edit</button>
            {:else}
              <span class="step">{proposal.status}</span>
            {/if}
          </footer>
        </article>
      {/each}
    {/each}
    {#if pending}<p class="request">{pending}</p><p>Reviewing your resume…</p>{/if}
  </div>
  <form onsubmit={event => { event.preventDefault(); void send() }}>
    {#if error}<p role="alert">{error}</p>{/if}
    <textarea bind:this={composer} aria-label="Resume instructions" rows="2" bind:value={draft} disabled={!!pending}
      placeholder="Describe an edit or ask a follow-up…"
      onkeydown={event => {
        if (event.key === 'Enter' && !event.shiftKey && !event.isComposing) {
          event.preventDefault()
          void send()
        }
      }}></textarea>
    <button class="compile-button" disabled={!!pending || !draft.trim()}>Send ↑</button>
    <small>Sending shares resume text, contact details and recent chat with your configured model.</small>
  </form>
</section>

<style>
  section { display: flex; flex-direction: column; height: max(480px, 65vh); font-size: 14px; line-height: 1.55; }
  .thread { flex: 1; overflow: auto; padding: 24px; overflow-wrap: anywhere; }
  h2 { margin: 10px 0; letter-spacing: -.03em; }
  p, .suggestion-diff { white-space: pre-wrap; }
  .request { margin-left: auto; width: fit-content; max-width: 88%; background: var(--primary); color: var(--primary-text); padding: 10px 16px; border-radius: 14px 14px 2px 14px; }
  article, .example { display: block; background: var(--surface-deep); border: 1px solid var(--line); border-radius: 8px; padding: 14px; margin-top: 12px; text-align: left; }
  .example:hover { border-color: var(--accent); }
  form { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: 6px 10px; padding: 12px 18px; border-top: 1px solid var(--line); }
  form small, form p { grid-column: 1 / -1; margin: 0; }
  textarea { height: auto; min-height: 0; width: 100%; resize: none; padding: 8px 12px; font: inherit; color: inherit; background: var(--field); border: 1px solid var(--line); border-radius: 8px; }
  footer { display: flex; justify-content: flex-end; align-items: center; gap: 12px; margin-top: 10px; }
  small { margin-right: auto; color: var(--text-soft); }
  [role=alert] { color: var(--red); }
</style>
