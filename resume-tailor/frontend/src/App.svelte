<script lang="ts">
  import { onDestroy, onMount } from 'svelte'
  import { Compile } from '../wailsjs/go/main/App.js'

  let tex = `\\documentclass[letterpaper,11pt]{article}
\\usepackage[margin=0.7in]{geometry}
\\usepackage{enumitem}
\\usepackage[hidelinks]{hyperref}

\\begin{document}
\\begin{center}
  {\\LARGE\\bfseries Your Name}\\\\
  \\small your.email@example.com \\;|\\; City, Country
\\end{center}

\\section*{Experience}
\\textbf{Role — Company} \\hfill 2024--Present
\\begin{itemize}[nosep]
  \\item Add a concise accomplishment with a measurable result.
\\end{itemize}

\\section*{Education}
\\textbf{Degree — University} \\hfill 2020--2024

\\end{document}
`
  let pdfUrl = ''
  let compileLog = ''
  let error = ''
  let compiling = false
  let pageCount = 0

  async function compile(): Promise<void> {
    if (compiling || !tex.trim()) return
    compiling = true
    error = ''
    compileLog = ''
    try {
      const result = await Compile(tex)
      compileLog = result.log
      if (result.error) {
        error = result.error
        return
      }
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

  onMount(() => {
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
    <div class="local-status"><span></span> LOCAL WORKSPACE</div>
  </header>

  <section class="intro">
    <div>
      <p class="eyebrow">YOUR DOCUMENT, YOUR MACHINE</p>
      <h1>Make the next draft<br /><em>the right one.</em></h1>
    </div>
    <p class="intro-note">A quiet workspace for shaping and checking your resume. Nothing leaves this device unless you choose to.</p>
  </section>

  <section class="workspace" aria-label="Resume editor and preview">
    <div class="editor-panel">
      <div class="panel-heading">
        <div>
          <span class="step">01 / SOURCE</span>
          <h2>LaTeX document</h2>
        </div>
        <span class="file-chip"><span class="file-dot"></span> main.tex</span>
      </div>
      <label class="sr-only" for="tex-source">LaTeX source</label>
      <textarea id="tex-source" bind:value={tex} spellcheck="false" aria-label="LaTeX source"></textarea>
      <div class="editor-footer">
        <span><kbd>⌘</kbd><kbd>S</kbd> to compile</span>
        <button class="compile-button" onclick={compile} disabled={compiling || !tex.trim()}>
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
          <summary>Compilation failed</summary>
          <pre>{error}{compileLog ? `\n\n${compileLog}` : ''}</pre>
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
