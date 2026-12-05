<script lang="ts">
  import { onDestroy, onMount } from 'svelte'
  import { ApplySelectedEdits, Compile, ExportSource, GetSettings, RepairCompile, SaveDraft, SaveSettings, Shorten, Tailor } from '../wailsjs/go/main/App.js'
  import type { main } from '../wailsjs/go/models'

  let tex = `\\documentclass[letterpaper,11pt]{article}
\\usepackage[margin=0.7in]{geometry}
\\usepackage{enumitem}
\\usepackage[hidelinks]{hyperref}
\\newcommand{\\resumeItem}[1]{\\item #1}

\\begin{document}
\\begin{center}
  {\\LARGE\\bfseries Your Name}\\\\
  \\small your.email@example.com \\;|\\; City, Country
\\end{center}

\\section*{Summary}
\\begin{itemize}[nosep]
  \\item A concise professional summary grounded in your actual experience.
\\end{itemize}

\\section*{Experience}
\\textbf{Role — Company} \\hfill 2024--Present
\\begin{itemize}[nosep]
  \\resumeItem{Add a concise accomplishment with a measurable result.}
\\end{itemize}

\\section*{Education}
\\textbf{Degree — University} \\hfill 2020--2024

\\end{document}
`
  let pdfUrl = ''
  let compileLog = ''
  let error = ''
  let warning = ''
  let errorTitle = 'Compilation failed'
  let compiling = false
  let tailoring = false
  let proposedEdits: main.UnitEdit[] = []
  let acceptedEditIDs = new Set<string>()
  let repairAttempted = false
  let jobDescription = ''
  let facts = ''
  let pageCount = 0
  let pdfBase64 = ''
  let company = ''
  let role = ''
  let exportMessage = ''
  let settingsOpen = false
  let settings = {
    baseUrl: 'https://api.openai.com/v1',
    model: 'gpt-4o-mini',
    apiKeyConfigured: false,
  }
  let apiKey = ''
  let clearAPIKey = false
  let settingsMessage = ''
  let settingsError = ''

  async function compile(resetRepairAttempt = true): Promise<void> {
    if (compiling || !tex.trim()) return
    if (resetRepairAttempt) repairAttempted = false
    compiling = true
    error = ''
    warning = ''
    pdfBase64 = ''
    errorTitle = 'Compilation failed'
    compileLog = ''
    try {
      const result = await Compile(tex)
      compileLog = result.log
      if (result.error) {
        error = result.error
        return
      }
      pdfBase64 = result.pdfBase64
      if (pdfUrl) URL.revokeObjectURL(pdfUrl)
      const binary = atob(result.pdfBase64)
      const bytes = Uint8Array.from(binary, (character) => character.charCodeAt(0))
      pdfUrl = URL.createObjectURL(new Blob([bytes], { type: 'application/pdf' }))
      pageCount = result.pages
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause)
    } finally {
      compiling = false
    }
  }

  async function askModelToFix(): Promise<void> {
    if (repairAttempted || compiling || tailoring || !compileLog) return
    repairAttempted = true
    error = ''
    errorTitle = 'Repair failed'
    try {
      const result = await RepairCompile(facts, tex, compileLog)
      if (result.error) {
        error = result.error
        return
      }
      tex = result.tex
      await compile(false)
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause)
    }
  }

  async function tailorAndCompile(): Promise<void> {
    if (tailoring || compiling || !jobDescription.trim()) return
    tailoring = true
    error = ''
    warning = ''
    errorTitle = 'Tailoring failed'
    compileLog = ''
    try {
      const result = await Tailor(jobDescription, facts, tex)
      if (result.error) {
        error = result.error
        return
      }
      proposedEdits = result.edits
      acceptedEditIDs = new Set(result.edits.map((edit) => edit.id))
      if (proposedEdits.length === 0) return
      return
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause)
    } finally {
      tailoring = false
    }
  }

  async function applyReviewedEdits(): Promise<void> {
    if (!proposedEdits.length || compiling || tailoring) return
    if (acceptedEditIDs.size === 0) {
      proposedEdits = []
      return
    }
    tailoring = true
    error = ''
    warning = ''
    errorTitle = 'Compilation failed'
    try {
      tex = await ApplySelectedEdits(tex, proposedEdits.filter((edit) => acceptedEditIDs.has(edit.id)))
      proposedEdits = []
      await compile()
      if (error || pageCount <= 1) return
      const shortened = await Shorten(jobDescription, facts, tex, Array.from(acceptedEditIDs))
      if (shortened.error) {
        warning = `The PDF is still ${pageCount} pages. Automatic shortening failed: ${shortened.error}`
        return
      }
      tex = shortened.tex
      await compile()
      if (!error && pageCount > 1) {
        warning = `The PDF is still ${pageCount} pages after one shortening attempt.`
      }
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause)
    } finally {
      tailoring = false
    }
  }

  function toggleEdit(id: string): void {
    const next = new Set(acceptedEditIDs)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    acceptedEditIDs = next
  }

  async function copySource(): Promise<void> {
    try {
      await navigator.clipboard.writeText(tex)
      exportMessage = 'LaTeX source copied.'
    } catch (cause) {
      exportMessage = cause instanceof Error ? cause.message : String(cause)
    }
  }

  async function saveDraft(): Promise<void> {
    try {
      const saved = await SaveDraft(tex, pdfBase64, company, role)
      exportMessage = saved ? `Saved ${saved}.{tex,pdf}` : ''
    } catch (cause) {
      exportMessage = cause instanceof Error ? cause.message : String(cause)
    }
  }

  async function exportSource(): Promise<void> {
    try {
      const saved = await ExportSource(tex)
      exportMessage = saved ? `Exported ${saved} (source only).` : ''
    } catch (cause) {
      exportMessage = cause instanceof Error ? cause.message : String(cause)
    }
  }

  onMount(() => {
    void GetSettings().then((saved) => {
      settings = saved
    }).catch((cause) => {
      settingsError = cause instanceof Error ? cause.message : String(cause)
    })
    const saveShortcut = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 's') {
        event.preventDefault()
        void compile()
      }
    }
    window.addEventListener('keydown', saveShortcut)
    return () => window.removeEventListener('keydown', saveShortcut)
  })

  onDestroy(() => {
    if (pdfUrl) URL.revokeObjectURL(pdfUrl)
  })

  async function saveSettings(): Promise<void> {
    settingsMessage = ''
    settingsError = ''
    try {
      await SaveSettings(settings, apiKey, clearAPIKey)
      settings = {
        ...settings,
        apiKeyConfigured: clearAPIKey ? false : apiKey.trim() ? true : settings.apiKeyConfigured,
      }
      apiKey = ''
      clearAPIKey = false
      settingsMessage = 'Settings saved on this device.'
    } catch (cause) {
      settingsError = cause instanceof Error ? cause.message : String(cause)
    }
  }
</script>

<svelte:head>
  <title>Resume Tailor — Local LaTeX Studio</title>
  <meta name="description" content="Compile and preview your LaTeX resume locally." />
  <link rel="icon" href="/favicon.svg" type="image/svg+xml" />
</svelte:head>

<main class="shell">
  <header class="topbar">
    <a class="wordmark" href="/" aria-label="Resume Tailor home">
      <span class="mark">R</span>
      <span>resume<span class="wordmark-light">/</span>tailor</span>
    </a>
    <div class="topbar-actions">
      <button class="settings-toggle" onclick={() => { settingsOpen = !settingsOpen; settingsMessage = ''; settingsError = '' }}>Settings</button>
      <div class="local-status"><span></span> LOCAL WORKSPACE</div>
    </div>
  </header>

  {#if settingsOpen}
    <dialog open class="settings-panel" aria-labelledby="settings-title">
      <div class="settings-heading">
        <div><span class="step">PREFERENCES</span><h2 id="settings-title">Model connection</h2></div>
        <button class="close-settings" aria-label="Close settings" onclick={() => settingsOpen = false}>×</button>
      </div>
      <label for="base-url">API base URL</label>
      <input id="base-url" bind:value={settings.baseUrl} autocomplete="url" />
      <label for="model-name">Model</label>
      <input id="model-name" bind:value={settings.model} autocomplete="off" />
      <label for="api-key">API key <span>{settings.apiKeyConfigured ? 'KEY STORED IN KEYRING' : 'OPTIONAL FOR LOCAL MODELS'}</span></label>
      <input id="api-key" bind:value={apiKey} type="password" autocomplete="new-password" placeholder={settings.apiKeyConfigured ? 'Leave blank to keep current key' : 'Enter API key'} />
      {#if settings.apiKeyConfigured}
        <label class="clear-key"><input type="checkbox" bind:checked={clearAPIKey} /> Remove saved API key</label>
      {/if}
      {#if settingsError}<p class="settings-error" role="alert">{settingsError}</p>{/if}
      {#if settingsMessage}<p class="settings-success" role="status">{settingsMessage}</p>{/if}
      <button class="compile-button save-settings" onclick={saveSettings}>Save settings <span aria-hidden="true">↗</span></button>
      <p class="settings-note">The API key is stored in your OS keyring. Other preferences stay in your user config directory.</p>
    </dialog>
  {/if}

  <section class="intro">
    <div>
      <p class="eyebrow">YOUR DOCUMENT, YOUR MACHINE</p>
      <h1>Make the next draft<br /><em>the right one.</em></h1>
    </div>
    <p class="intro-note">A quiet workspace for shaping and checking your resume. Nothing leaves this device unless you choose to.</p>
  </section>

  <section class="targeting" aria-label="Tailoring inputs">
    <div class="targeting-heading">
      <div><span class="step">OPTIONAL / TAILORING</span><h2>Give this draft a target</h2></div>
      <button class="tailor-button" onclick={tailorAndCompile} disabled={tailoring || compiling || !jobDescription.trim()}>
        {#if tailoring}<span class="spinner"></span> Tailoring…{:else}Tailor + compile <span aria-hidden="true">↗</span>{/if}
      </button>
    </div>
    <div class="targeting-fields">
      <label for="job-description">JOB DESCRIPTION<textarea id="job-description" bind:value={jobDescription} placeholder="Paste the role description here…" spellcheck="true"></textarea></label>
      <label for="facts">YOUR FACTS<textarea id="facts" bind:value={facts} placeholder="Skills, tools, experience, and results you can substantiate…" spellcheck="true"></textarea></label>
    </div>
    <div class="naming-fields">
      <label>COMPANY <input bind:value={company} placeholder="Company" /></label>
      <label>ROLE <input bind:value={role} placeholder="Role" /></label>
    </div>
    <p class="privacy-note">Tailoring sends only the job description, facts, and extracted editable text to the model endpoint in Settings. The LaTeX preamble and layout stay on this device.</p>
  </section>

  <section class="workspace" aria-label="Resume editor and preview">
    <div class="editor-panel">
      {#if proposedEdits.length}
        <section class="edit-review" aria-label="Review proposed edits">
          <div class="review-heading">
            <div><span class="step">REVIEW / {proposedEdits.length} CHANGES</span><h2>Choose what to keep</h2></div>
            <button class="compile-button" onclick={applyReviewedEdits} disabled={tailoring || compiling}>
              Apply selected + compile
            </button>
          </div>
          {#each proposedEdits as edit (edit.id)}
            <label class="edit-card">
              <input type="checkbox" checked={acceptedEditIDs.has(edit.id)} onchange={() => toggleEdit(edit.id)} />
              <span class="edit-copy">
                <span class="edit-id">{edit.id} · ORIGINAL</span><span class="edit-original">{edit.originalText}</span>
                <span class="edit-id">PROPOSED</span><span class="edit-proposed">{edit.text}</span>
              </span>
            </label>
          {/each}
          <button class="review-reject" onclick={() => { proposedEdits = []; acceptedEditIDs = new Set() }}>Reject all</button>
        </section>
      {/if}
      <div class="panel-heading">
        <div>
          <span class="step">01 / SOURCE</span>
          <h2>LaTeX document</h2>
        </div>
        <span class="file-chip"><span class="file-dot"></span> main.tex</span>
      </div>
      <div class="source-actions">
        <button onclick={copySource}>Copy .tex</button>
        <button onclick={exportSource}>Export ZIP</button>
        {#if pdfBase64}<button onclick={saveDraft}>Save .tex + PDF</button>{/if}
      </div>
      {#if exportMessage}<p class="export-message" role="status">{exportMessage}</p>{/if}
      <label class="sr-only" for="tex-source">LaTeX source</label>
      <textarea id="tex-source" bind:value={tex} spellcheck="false" aria-label="LaTeX source"></textarea>
      <div class="editor-footer">
        <span><kbd>⌘</kbd><kbd>S</kbd> to compile</span>
        <button class="compile-button" onclick={() => compile()} disabled={compiling || tailoring || !tex.trim()}>
          {#if compiling}<span class="spinner"></span> Compiling{:else}Compile PDF <span aria-hidden="true">↗</span>{/if}
        </button>
      </div>
    </div>

    <div class="preview-panel">
      <div class="panel-heading preview-heading">
        <div>
          <span class="step">02 / PREVIEW</span>
          <h2>Page proof</h2>
        </div>
      {#if pageCount > 0}<span class:over-limit={pageCount > 1} class="page-count">{pageCount} {pageCount === 1 ? 'PAGE' : 'PAGES'}</span>{/if}
      </div>
      {#if warning}<p class="page-warning" role="status">{warning}</p>{/if}
      {#if pdfUrl}
        <iframe class="pdf-frame" title="Compiled resume PDF preview" src={pdfUrl}></iframe>
      {:else}
        <div class="empty-preview">
          <div class="paper-icon"><span></span><span></span><span></span><span></span></div>
          <p>Your proof appears here</p>
          <span>Compile the source to inspect the PDF.</span>
        </div>
      {/if}
      {#if error}
        <details class="compile-error" open>
          <summary>{errorTitle}</summary>
          <pre>{error}{compileLog ? `\n\n${compileLog}` : ''}</pre>
          {#if errorTitle === 'Compilation failed' && !repairAttempted}
            <button class="repair-button" onclick={askModelToFix}>Ask model to fix text <span>(one retry)</span></button>
          {/if}
        </details>
      {:else if compileLog}
        <details class="compile-log">
          <summary>Compiler log</summary>
          <pre>{compileLog}</pre>
        </details>
      {/if}
    </div>
  </section>

  <footer class="bottomline">
    <span>BUILT FOR THE WORK THAT COMES NEXT</span>
    <span>TECTONIC · LOCAL PDF COMPILATION</span>
  </footer>
</main>
