<script lang="ts">
  import { onDestroy, onMount } from 'svelte'
  import { ApplySelectedEdits, Compile, ExportSource, GetSettings, RepairCompile, SaveDraft, SavePDF, SaveSettings, Shorten, StartCodexLogin, Tailor } from '../wailsjs/go/main/App.js'
  import type { main } from '../wailsjs/go/models'
  import { blankEducation, blankExperience, blankProject, blankResume, defaultLayout, defaultSectionOrder, normalizeSectionOrder, resumeToLatex, type ResumeData, type ResumeSection } from './resume'

  function createStarterResume(): ResumeData {
    return {
      ...blankResume(),
      name: 'Chaitanya Varu',
      email: 'chaitanyavaru@gmail.com',
      location: 'India',
      website: 'www.chaitanyavaru.com',
      linkedin: 'linkedin.com/in/chaitanya-varu',
      github: 'github.com/hokageCV',
      summary: 'Software engineer focused on performance optimization and background processing. Reduced production newsfeed response time from 12s to 3s and built an AI pipeline that converts voice recordings into structured survey responses, eliminating manual data entry.',
      experience: [
        { company: 'Makerble', companyURL: 'https://discover.makerble.com', stack: 'Ruby on Rails | PostgreSQL | Redis | JavaScript | Docker', title: 'Software Engineer II', dates: 'Feb 2025 - Jun 2026', bullets: ['Optimized the newsfeed by replacing full ActiveRecord object loads with targeted pluck queries, reducing response time from 12s to 3s and preventing production server overload.', 'Built a multi-stage background job pipeline that converted voice recordings into structured survey responses through transcription and AI summarization, eliminating manual data entry.', 'Led and mentored a team of 3 developers, improving onboarding, collaboration, and team efficiency.'] },
        { company: 'Makerble', companyURL: 'https://discover.makerble.com', stack: '', title: 'Software Engineer I', dates: 'Mar 2024 - Jan 2025', bullets: ['Built a reusable request-cancellation mechanism using AbortController, preventing stale API responses when users changed filters.', 'Introduced automated code quality checks through git pre-commit hooks, saving 4–5 hours per week across the team.', 'Streamlined Postman API configuration updates with scripts, eliminating repetitive manual changes during local development.'] },
        { company: 'Makerble', companyURL: 'https://discover.makerble.com', stack: '', title: 'Ruby on Rails Intern', dates: 'Sep 2023 - Feb 2024', bullets: ['Achieved a 40% improvement in search performance by optimizing data retrieval functions.', 'Developed a microservice for QR code generation and URL shortening, enabling branded and offline survey distribution.'] },
      ],
      projects: [
        { name: 'Simple RSS', url: 'github.com/hokageCV/simple-rss', liveURL: 'https://simple-rss.chaitanyavaru.com', description: ['Built a self-hosted RSS reader with AI-powered summarization and read-later integration.', 'Designed an async summarization pipeline using RubyLLM, OpenAI, and GoodJob for non-blocking article summaries.', 'Integrated Raindrop.io to bookmark and organize articles for later reading.', 'Added OPML feed import/export, enabling users to migrate subscriptions between RSS readers.', 'Stack: Ruby on Rails | Hotwire | PostgreSQL'] },
        { name: 'Pravah', url: 'github.com/hokageCV/pravah', liveURL: 'https://pravah.chaitanyavaru.com', description: ['Designed a habit-tracker with a goal-driven heatmap to visualize daily consistency.', 'Enabled collaborative habit tracking through user groups that encourage accountability.', 'Deployed on Cloudflare Workers for low-latency, globally distributed access.', 'Stack: React | Hono.js | SQLite'] },
      ],
      skills: 'Languages: JavaScript, TypeScript, Ruby\nFrameworks: Node.js, React, Ruby on Rails\nDatabase: PostgreSQL, SQLite\nDeveloper Tools: Redis, Git, Docker, Postman',
      education: [{ school: 'Bhilai Institute of Technology', location: 'Durg', degree: 'B.Tech, Computer Science Engineering', dates: 'Jul 2019 - Jun 2023' }],
    }
  }
  type ResumeVariant = {
    id: string
    name: string
    parentId: string | null
    updatedAt: string
    data: ResumeData
  }
  const variantsStorageKey = 'resume-tailor-variants'
  const activeVariantStorageKey = 'resume-tailor-active-variant'
  function loadVariants(): ResumeVariant[] {
    try {
      const stored = localStorage.getItem(variantsStorageKey)
      if (stored) {
        const parsed = JSON.parse(stored) as ResumeVariant[]
        if (Array.isArray(parsed) && parsed.length > 0) {
          return parsed.map((variant) => ({
            ...variant,
            parentId: variant.parentId ?? null,
            updatedAt: variant.updatedAt || new Date().toISOString(),
            data: loadResumeData(variant.data ?? {}),
          }))
        }
      }
    } catch {
      // Migrate from the previous single-draft storage below.
    }

    let base = createStarterResume()
    try {
      const legacy = localStorage.getItem('resume-tailor-manual-resume')
      if (legacy) base = loadResumeData(JSON.parse(legacy))
    } catch {
      // Fall back to the starter resume if the old draft is invalid.
    }
    const variant: ResumeVariant = {
      id: crypto.randomUUID(),
      name: 'Base resume',
      parentId: null,
      updatedAt: new Date().toISOString(),
      data: base,
    }
    localStorage.setItem(variantsStorageKey, JSON.stringify([variant]))
    return [variant]
  }
  const initialVariants = typeof localStorage === 'undefined' ? [] : loadVariants()
  const savedActiveVariantId = typeof localStorage === 'undefined' ? '' : localStorage.getItem(activeVariantStorageKey)
  const initialActiveVariantId = initialVariants.some((variant) => variant.id === savedActiveVariantId)
    ? savedActiveVariantId!
    : initialVariants[0]?.id || ''
  let variants = $state<ResumeVariant[]>(initialVariants)
  let activeVariantId = $state(initialActiveVariantId)
  let resume: ResumeData = $state(initialVariants.find((variant) => variant.id === initialActiveVariantId)?.data ?? createStarterResume())
  let variantNameDraft = $state('')
  let showVariantForm = $state(false)
  let tex = $state('')
  let sourceMode = $state(false)
  let pdfUrl = $state('')
  let compileLog = $state('')
  let error = $state('')
  let warning = $state('')
  let errorTitle = $state('Compilation failed')
  let compiling = $state(false)
  let tailoring = $state(false)
  let proposedEdits: main.UnitEdit[] = []
  let acceptedEditIDs = new Set<string>()
  let repairAttempted = $state(false)
  let jobDescription = ''
  let facts = ''
  let pageCount = $state(0)
  let pdfBase64 = $state('')
  let company = $state('')
  let role = $state('')
  let exportMessage = $state('')
  let settingsOpen = $state(false)
  let settings = $state({
    provider: 'openai-compatible',
    baseUrl: 'https://api.openai.com/v1',
    model: 'gpt-4o-mini',
    apiKeyConfigured: false,
    codexLoggedIn: false,
  })
  let apiKey = $state('')
  let clearAPIKey = $state(false)
  let settingsMessage = $state('')
  let settingsError = $state('')
  type CollapsibleSection = ResumeSection | 'layout' | 'contact'
  const defaultCollapsedSections: Record<CollapsibleSection, boolean> = {
    layout: false,
    contact: false,
    summary: false,
    experience: false,
    projects: false,
    skills: false,
    education: false,
  }
  let collapsedSections = $state<Record<CollapsibleSection, boolean>>({ ...defaultCollapsedSections })
  let draggedSection = $state<ResumeSection | null>(null)
  let draggedEntry = $state<{ section: 'experience' | 'projects'; index: number } | null>(null)
  const collapsedStorageKey = 'resume-tailor-collapsed-sections'
  try {
    const savedCollapsed = JSON.parse(localStorage.getItem(collapsedStorageKey) || '{}')
    collapsedSections = { ...defaultCollapsedSections, ...savedCollapsed }
  } catch {
    // Ignore invalid collapse state.
  }

  function syncResume(): void {
    tex = resumeToLatex(resume)
    if (typeof localStorage === 'undefined') return
    localStorage.setItem('resume-tailor-manual-resume', JSON.stringify(resume))
    if (!activeVariantId) return
    const updatedAt = new Date().toISOString()
    variants = variants.map((variant) => variant.id === activeVariantId ? { ...variant, data: resume, updatedAt } : variant)
    localStorage.setItem(variantsStorageKey, JSON.stringify(variants))
  }

  function autoSize(node: HTMLTextAreaElement, _value: string) {
    const resize = () => {
      node.style.height = 'auto'
      node.style.height = `${node.scrollHeight + 2}px`
    }
    resize()
    node.addEventListener('input', resize)
    return {
      update: resize,
      destroy() {
        node.removeEventListener('input', resize)
      },
    }
  }

  function switchVariant(id: string): void {
    if (id === activeVariantId) return
    const selected = variants.find((variant) => variant.id === id)
    if (!selected) return
    activeVariantId = id
    resume = loadResumeData(selected.data)
    localStorage.setItem(activeVariantStorageKey, id)
    proposedEdits = []
    acceptedEditIDs = new Set()
    error = ''
    warning = ''
    pageCount = 0
    pdfBase64 = ''
    if (pdfUrl) URL.revokeObjectURL(pdfUrl)
    pdfUrl = ''
    syncResume()
  }

  function createVariant(): void {
    const name = variantNameDraft.trim()
    if (!name) return
    const variant: ResumeVariant = {
      id: crypto.randomUUID(),
      name,
      parentId: activeVariantId || null,
      updatedAt: new Date().toISOString(),
      data: loadResumeData(resume),
    }
    variants = [...variants, variant]
    activeVariantId = variant.id
    localStorage.setItem(variantsStorageKey, JSON.stringify(variants))
    localStorage.setItem(activeVariantStorageKey, variant.id)
    variantNameDraft = ''
    showVariantForm = false
    proposedEdits = []
    acceptedEditIDs = new Set()
    error = ''
    warning = ''
    pdfBase64 = ''
    pageCount = 0
    if (pdfUrl) URL.revokeObjectURL(pdfUrl)
    pdfUrl = ''
    syncResume()
    exportMessage = `Created ${variant.name} as a copy of the current resume.`
  }

  function loadResumeData(data: Partial<ResumeData>): ResumeData {
    const defaults = blankResume()
    return {
      ...defaults,
      ...data,
      layout: { ...defaultLayout, ...data.layout },
      sectionOrder: normalizeSectionOrder(data.sectionOrder),
      experience: Array.isArray(data.experience)
        ? data.experience.map((item) => {
            const experience = { ...blankExperience(), ...item }
            if (experience.company === 'Makerble' && experience.title === 'Software Engineer II' && !experience.stack) {
              experience.stack = 'Ruby on Rails | PostgreSQL | Redis | JavaScript | Docker'
            }
            return experience
          })
        : defaults.experience,
      projects: Array.isArray(data.projects)
        ? data.projects.map((item) => {
            const project = { ...blankProject(), ...item }
            if (project.name === 'Simple RSS' && !project.liveURL) project.liveURL = 'https://simple-rss.chaitanyavaru.com'
            if (project.name === 'Pravah' && !project.liveURL) project.liveURL = 'https://pravah.chaitanyavaru.com'
            return project
          })
        : defaults.projects,
      education: Array.isArray(data.education)
        ? data.education.map((item) => ({ ...blankEducation(), ...item }))
        : defaults.education,
    }
  }

  function moveSection(section: ResumeSection, offset: number): void {
    const order = [...resume.sectionOrder]
    const index = order.indexOf(section)
    const target = index + offset
    if (target < 0 || target >= order.length) return
    ;[order[index], order[target]] = [order[target], order[index]]
    resume.sectionOrder = order
    syncResume()
  }

  function setSectionCollapsed(section: CollapsibleSection, collapsed: boolean): void {
    collapsedSections[section] = collapsed
    localStorage.setItem(collapsedStorageKey, JSON.stringify(collapsedSections))
  }

  function startSectionDrag(event: DragEvent, section: ResumeSection): void {
    if (!(event.target instanceof Element) || !event.target.closest('.drag-handle')) {
      event.preventDefault()
      return
    }
    draggedSection = section
    event.dataTransfer?.setData('text/plain', section)
    if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move'
  }

  function startEntryDrag(event: DragEvent, section: 'experience' | 'projects', index: number): void {
    if (!(event.target instanceof Element) || !event.target.closest('.drag-handle')) {
      event.preventDefault()
      return
    }
    draggedEntry = { section, index }
    event.dataTransfer?.setData('text/plain', `${section}:${index}`)
    if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move'
  }

  function moveEntry<T>(itemsToMove: T[], assign: (items: T[]) => void, from: number, to: number): void {
    const items = [...itemsToMove]
    if (to < 0 || to >= items.length || from === to) return
    const [item] = items.splice(from, 1)
    items.splice(to, 0, item)
    assign(items)
    syncResume()
  }

  function dropSection(target: ResumeSection): void {
    if (!draggedSection || draggedSection === target) return
    const order = [...resume.sectionOrder]
    const from = order.indexOf(draggedSection)
    const to = order.indexOf(target)
    order.splice(from, 1)
    order.splice(to, 0, draggedSection)
    resume.sectionOrder = order
    draggedSection = null
    syncResume()
  }

  function dropEntry(section: 'experience' | 'projects', target: number): void {
    if (!draggedEntry || draggedEntry.section !== section) {
      draggedEntry = null
      return
    }
    if (section === 'experience') {
      moveEntry(resume.experience, (items) => { resume.experience = items }, draggedEntry.index, target)
    } else {
      moveEntry(resume.projects, (items) => { resume.projects = items }, draggedEntry.index, target)
    }
    syncResume()
    draggedEntry = null
  }

  function addExperience(): void {
    resume.experience = [...resume.experience, blankExperience()]
    syncResume()
  }

  function addProject(): void {
    resume.projects = [...resume.projects, blankProject()]
    syncResume()
  }

  function addEducation(): void {
    resume.education = [...resume.education, blankEducation()]
    syncResume()
  }

  function removeExperience(index: number): void {
    resume.experience = resume.experience.filter((_, i) => i !== index)
    syncResume()
  }

  function removeProject(index: number): void {
    resume.projects = resume.projects.filter((_, i) => i !== index)
    syncResume()
  }

  function removeEducation(index: number): void {
    resume.education = resume.education.filter((_, i) => i !== index)
    syncResume()
  }

  function updateExperienceBullet(index: number, value: string): void {
    resume.experience[index].bullets = value.split('\n')
    syncResume()
  }

  function updateProjectDescription(index: number, value: string): void {
    resume.projects[index].description = value.split('\n')
    syncResume()
  }

  function editResumeField<T extends keyof ResumeData>(field: T, value: ResumeData[T]): void {
    resume[field] = value
    syncResume()
  }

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
      exportMessage = saved ? `Saved ${saved}.tex and ${saved}.pdf` : ''
    } catch (cause) {
      exportMessage = cause instanceof Error ? cause.message : String(cause)
    }
  }

  async function downloadPDF(): Promise<void> {
    try {
      const saved = await SavePDF(pdfBase64)
      exportMessage = saved ? `PDF saved to ${saved}` : ''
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
    syncResume()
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

  async function startCodexLogin(): Promise<void> {
    settingsError = ''
    try {
      await StartCodexLogin()
      settingsMessage = 'Codex sign-in started. Finish it in the browser, then check status here.'
    } catch (cause) {
      settingsError = cause instanceof Error ? cause.message : String(cause)
    }
  }

  async function checkCodexLogin(): Promise<void> {
    try {
      settings = await GetSettings()
      settingsMessage = settings.codexLoggedIn ? 'Codex ChatGPT sign-in is ready.' : 'No ChatGPT sign-in found. Run codex login first.'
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
      <label for="provider">MODEL PROVIDER</label>
      <select id="provider" bind:value={settings.provider} onchange={() => {
        if (settings.provider === 'codex' && settings.model === 'gpt-4o-mini') settings.model = ''
        else if (settings.provider === 'openai-compatible' && !settings.model) settings.model = 'gpt-4o-mini'
      }}>
        <option value="openai-compatible">OpenAI-compatible API</option>
        <option value="codex">Codex CLI / ChatGPT sign-in</option>
      </select>
      {#if settings.provider === 'codex'}
        <p class="settings-note">Uses the official Codex CLI and its existing ChatGPT sign-in. Install Codex CLI and sign in with <code>codex login</code>.</p>
        <p class:settings-success={settings.codexLoggedIn} class:settings-error={!settings.codexLoggedIn} role="status">
          {settings.codexLoggedIn ? 'ChatGPT sign-in detected.' : 'ChatGPT sign-in not detected.'}
        </p>
        <div class="settings-actions">
          <button class="settings-secondary" onclick={startCodexLogin}>Sign in with Codex</button>
          <button class="settings-secondary" onclick={checkCodexLogin}>Check sign-in</button>
        </div>
      {:else}
        <label for="base-url">API base URL</label>
        <input id="base-url" bind:value={settings.baseUrl} autocomplete="url" />
      {/if}
      <label for="model-name">Model</label>
      <input id="model-name" bind:value={settings.model} autocomplete="off" placeholder={settings.provider === 'codex' ? 'Leave blank for Codex default' : ''} />
      {#if settings.provider === 'openai-compatible'}
        <label for="api-key">API key <span>{settings.apiKeyConfigured ? 'KEY STORED IN KEYRING' : 'OPTIONAL FOR LOCAL MODELS'}</span></label>
        <input id="api-key" bind:value={apiKey} type="password" autocomplete="new-password" placeholder={settings.apiKeyConfigured ? 'Leave blank to keep current key' : 'Enter API key'} />
        {#if settings.apiKeyConfigured}
          <label class="clear-key"><input type="checkbox" bind:checked={clearAPIKey} /> Remove saved API key</label>
        {/if}
      {/if}
      {#if settingsError}<p class="settings-error" role="alert">{settingsError}</p>{/if}
      {#if settingsMessage}<p class="settings-success" role="status">{settingsMessage}</p>{/if}
      <button class="compile-button save-settings" onclick={saveSettings}>Save settings <span aria-hidden="true">↗</span></button>
      <p class="settings-note">{settings.provider === 'codex' ? 'Authentication is managed by Codex CLI; this app does not read or store its OAuth tokens.' : 'The API key is stored in your OS keyring. Other preferences stay in your user config directory.'}</p>
    </dialog>
  {/if}

  <section class="intro">
    <div>
      <p class="eyebrow">YOUR DOCUMENT, YOUR MACHINE</p>
      <h1>Make the next draft<br /><em>the right one.</em></h1>
    </div>
  </section>

  <section class="workspace" aria-label="Resume editor and preview">
    <div class="editor-panel">
      <div class="panel-heading">
        <div>
          <span class="step">RESUME VARIANTS</span>
          <div class="resume-heading-row">
            <select class="variant-select" aria-label="Switch resume variant" value={activeVariantId} onchange={(event) => switchVariant(event.currentTarget.value)}>
              {#each variants as variant}
                <option value={variant.id}>{variant.name}</option>
              {/each}
            </select>
          </div>
        </div>
        <div class="panel-heading-actions">
          <button class="source-toggle" onclick={() => { sourceMode = !sourceMode; if (!sourceMode) syncResume() }}>
            {sourceMode ? 'Back to form' : 'Advanced source'}
          </button>
          <button class="variant-fork-button" onclick={() => { variantNameDraft = ''; showVariantForm = !showVariantForm }}>Fork</button>
        </div>
      </div>
      {#if showVariantForm}
        <form class="variant-form" onsubmit={(event) => { event.preventDefault(); createVariant() }}>
          <label for="variant-name">FORK CURRENT RESUME AS</label>
          <input id="variant-name" bind:value={variantNameDraft} placeholder="e.g. Backend roles" maxlength="60" required />
          <button class="variant-fork-button" type="submit" disabled={!variantNameDraft.trim()}>Fork resume</button>
          <button class="variant-cancel" type="button" onclick={() => { showVariantForm = false; variantNameDraft = '' }}>Cancel</button>
        </form>
      {/if}
      {#if sourceMode}
        <label class="sr-only" for="tex-source">LaTeX source</label>
        <textarea id="tex-source" bind:value={tex} spellcheck="false" aria-label="LaTeX source"></textarea>
      {:else}
        <div class="form-scroll">
          <section class="form-section">
            <div class="utility-section-header">
              <button class="collapse-button" aria-expanded={!collapsedSections.layout} onclick={() => setSectionCollapsed('layout', !collapsedSections.layout)}>
                <span class="accordion-chevron" aria-hidden="true">›</span><span>Page layout</span>
              </button>
            </div>
            {#if !collapsedSections.layout}
              <div class="layout-grid">
                <label>Top margin <span>{resume.layout.marginTop.toFixed(2)} in</span><input type="range" min="0.25" max="1.1" step="0.01" bind:value={resume.layout.marginTop} oninput={syncResume} /></label>
                <label>Bottom margin <span>{resume.layout.marginBottom.toFixed(2)} in</span><input type="range" min="0.25" max="1.1" step="0.01" bind:value={resume.layout.marginBottom} oninput={syncResume} /></label>
                <label>Side margins <span>{resume.layout.marginHorizontal.toFixed(2)} in</span><input type="range" min="0.35" max="1.1" step="0.01" bind:value={resume.layout.marginHorizontal} oninput={syncResume} /></label>
                <label>Space after section <span>{resume.layout.sectionGap} pt</span><input type="range" min="0" max="16" step="1" bind:value={resume.layout.sectionGap} oninput={syncResume} /></label>
                <label>Item gap <span>{resume.layout.itemGap} pt</span><input type="range" min="-5" max="8" step="1" bind:value={resume.layout.itemGap} oninput={syncResume} /></label>
              </div>
              <button class="add-button layout-reset" onclick={() => { resume.layout = { ...defaultLayout }; syncResume() }}>Reset layout</button>
            {/if}
          </section>
          <section class="form-section">
            <div class="utility-section-header">
              <button class="collapse-button" aria-expanded={!collapsedSections.contact} onclick={() => setSectionCollapsed('contact', !collapsedSections.contact)}>
                <span class="accordion-chevron" aria-hidden="true">›</span><span>Contact</span>
              </button>
            </div>
            {#if !collapsedSections.contact}
              <div class="form-grid">
                <label>Full name<input bind:value={resume.name} oninput={syncResume} placeholder="Your name" /></label>
                <label>Email<input type="text" inputmode="email" bind:value={resume.email} oninput={syncResume} placeholder="you@example.com" /></label>
                <label>Phone<input type="tel" bind:value={resume.phone} oninput={syncResume} placeholder="+1 555 123 4567" /></label>
                <label>Location<input bind:value={resume.location} oninput={syncResume} placeholder="City, Country" /></label>
                <label>Website<input type="text" inputmode="url" bind:value={resume.website} oninput={syncResume} placeholder="yourwebsite.com" /></label>
                <label>LinkedIn<input type="text" inputmode="url" bind:value={resume.linkedin} oninput={syncResume} placeholder="linkedin.com/in/you" /></label>
                <label>GitHub<input type="text" inputmode="url" bind:value={resume.github} oninput={syncResume} placeholder="github.com/you" /></label>
              </div>
            {/if}
          </section>
          <section class="form-section">
            <div class="reorder-section" role="listitem" draggable="true" ondragstart={(event) => startSectionDrag(event, 'summary')} ondragover={(event) => event.preventDefault()} ondrop={() => dropSection('summary')} ondragend={() => { draggedSection = null }}>
              <span class="drag-handle" aria-hidden="true">⠿</span>
              <button class="collapse-button" aria-expanded={!collapsedSections.summary} onclick={() => setSectionCollapsed('summary', !collapsedSections.summary)}>
                <span class="accordion-chevron" aria-hidden="true">›</span><span>Professional summary</span>
              </button>
              <span class="reorder-actions">
                <button aria-label="Move Professional summary up" onclick={(event) => { event.stopPropagation(); moveSection('summary', -1) }}>↑</button>
                <button aria-label="Move Professional summary down" onclick={(event) => { event.stopPropagation(); moveSection('summary', 1) }}>↓</button>
              </span>
            </div>
            {#if !collapsedSections.summary}
              <label class="field-label">Summary<textarea class="form-textarea" use:autoSize={resume.summary} bind:value={resume.summary} oninput={syncResume} placeholder="A short overview of your strengths and experience."></textarea></label>
            {/if}
          </section>
          <section class="form-section">
            <div class="reorder-section" role="listitem" draggable="true" ondragstart={(event) => startSectionDrag(event, 'experience')} ondragover={(event) => event.preventDefault()} ondrop={() => dropSection('experience')} ondragend={() => { draggedSection = null }}>
              <span class="drag-handle" aria-hidden="true">⠿</span>
              <button class="collapse-button" aria-expanded={!collapsedSections.experience} onclick={() => setSectionCollapsed('experience', !collapsedSections.experience)}>
                <span class="accordion-chevron" aria-hidden="true">›</span><span>Experience</span>
                <span class="entry-count">{resume.experience.length}</span>
              </button>
              <span class="reorder-actions">
                <button aria-label="Move Experience up" onclick={(event) => { event.stopPropagation(); moveSection('experience', -1) }}>↑</button>
                <button aria-label="Move Experience down" onclick={(event) => { event.stopPropagation(); moveSection('experience', 1) }}>↓</button>
              </span>
              <button class="add-button" onclick={addExperience}>+ Add</button>
            </div>
            {#if !collapsedSections.experience}
            {#each resume.experience as item, index}
              <div class="entry-card" role="listitem" draggable="true" ondragstart={(event) => startEntryDrag(event, 'experience', index)} ondragover={(event) => event.preventDefault()} ondrop={() => dropEntry('experience', index)} ondragend={() => { draggedEntry = null }}>
                <button class="remove-button" aria-label="Remove experience" onclick={() => removeExperience(index)}>Delete</button>
                <span class="entry-reorder">
                  <span class="drag-handle" aria-hidden="true">⠿</span>
                  <button aria-label={`Move experience ${index + 1} up`} onclick={(event) => { event.stopPropagation(); moveEntry(resume.experience, (items) => { resume.experience = items }, index, index - 1); syncResume() }}>↑</button>
                  <button aria-label={`Move experience ${index + 1} down`} onclick={(event) => { event.stopPropagation(); moveEntry(resume.experience, (items) => { resume.experience = items }, index, index + 1); syncResume() }}>↓</button>
                </span>
                <div class="form-grid">
                  <label>Job title<input bind:value={item.title} oninput={syncResume} placeholder="Software Engineer" /></label>
                  <label>Company<input bind:value={item.company} oninput={syncResume} placeholder="Company name" /></label>
                  <label>Company URL<input bind:value={item.companyURL} oninput={syncResume} placeholder="company.com" /></label>
                  <label>Stack<input bind:value={item.stack} oninput={syncResume} placeholder="Tools and technologies" /></label>
                  <label class="wide-field">Dates<input bind:value={item.dates} oninput={syncResume} placeholder="Jan 2024 – Present" /></label>
                </div>
                <label class="field-label">Achievements <span class="field-hint">One bullet per line</span>
                  <textarea class="form-textarea" use:autoSize={item.bullets.join('\n')} value={item.bullets.join('\n')} oninput={(event) => updateExperienceBullet(index, event.currentTarget.value)} placeholder="Describe an impact or accomplishment."></textarea>
                </label>
              </div>
            {/each}
            {/if}
          </section>
          <section class="form-section">
            <div class="reorder-section" role="listitem" draggable="true" ondragstart={(event) => startSectionDrag(event, 'projects')} ondragover={(event) => event.preventDefault()} ondrop={() => dropSection('projects')} ondragend={() => { draggedSection = null }}>
              <span class="drag-handle" aria-hidden="true">⠿</span>
              <button class="collapse-button" aria-expanded={!collapsedSections.projects} onclick={() => setSectionCollapsed('projects', !collapsedSections.projects)}>
                <span class="accordion-chevron" aria-hidden="true">›</span><span>Projects</span>
                <span class="entry-count">{resume.projects.length}</span>
              </button>
              <span class="reorder-actions">
                <button aria-label="Move Projects up" onclick={(event) => { event.stopPropagation(); moveSection('projects', -1) }}>↑</button>
                <button aria-label="Move Projects down" onclick={(event) => { event.stopPropagation(); moveSection('projects', 1) }}>↓</button>
              </span>
              <button class="add-button" onclick={addProject}>+ Add</button>
            </div>
            {#if !collapsedSections.projects}
            {#each resume.projects as item, index}
              <div class="entry-card" role="listitem" draggable="true" ondragstart={(event) => startEntryDrag(event, 'projects', index)} ondragover={(event) => event.preventDefault()} ondrop={() => dropEntry('projects', index)} ondragend={() => { draggedEntry = null }}>
                <button class="remove-button" aria-label="Remove project" onclick={() => removeProject(index)}>Delete</button>
                <span class="entry-reorder">
                  <span class="drag-handle" aria-hidden="true">⠿</span>
                  <button aria-label={`Move project ${index + 1} up`} onclick={(event) => { event.stopPropagation(); moveEntry(resume.projects, (items) => { resume.projects = items }, index, index - 1); syncResume() }}>↑</button>
                  <button aria-label={`Move project ${index + 1} down`} onclick={(event) => { event.stopPropagation(); moveEntry(resume.projects, (items) => { resume.projects = items }, index, index + 1); syncResume() }}>↓</button>
                </span>
                <div class="form-grid">
                  <label>Project name<input bind:value={item.name} oninput={syncResume} placeholder="Project name" /></label>
                  <label>URL<input type="text" inputmode="url" bind:value={item.url} oninput={syncResume} placeholder="github.com/you/project" /></label>
                  <label>Live URL<input type="text" inputmode="url" bind:value={item.liveURL} oninput={syncResume} placeholder="project.example.com" /></label>
                </div>
                <label class="field-label">Details <span class="field-hint">One bullet per line</span>
                  <textarea class="form-textarea" use:autoSize={item.description.join('\n')} value={item.description.join('\n')} oninput={(event) => updateProjectDescription(index, event.currentTarget.value)} placeholder="What did you build?"></textarea>
                </label>
              </div>
            {/each}
            {/if}
          </section>
          <section class="form-section">
            <div class="reorder-section" role="listitem" draggable="true" ondragstart={(event) => startSectionDrag(event, 'skills')} ondragover={(event) => event.preventDefault()} ondrop={() => dropSection('skills')} ondragend={() => { draggedSection = null }}>
              <span class="drag-handle" aria-hidden="true">⠿</span>
              <button class="collapse-button" aria-expanded={!collapsedSections.skills} onclick={() => setSectionCollapsed('skills', !collapsedSections.skills)}>
                <span class="accordion-chevron" aria-hidden="true">›</span><span>Skills</span>
              </button>
              <span class="reorder-actions">
                <button aria-label="Move Skills up" onclick={(event) => { event.stopPropagation(); moveSection('skills', -1) }}>↑</button>
                <button aria-label="Move Skills down" onclick={(event) => { event.stopPropagation(); moveSection('skills', 1) }}>↓</button>
              </span>
            </div>
            {#if !collapsedSections.skills}
              <label class="field-label">Skills<textarea class="form-textarea" use:autoSize={resume.skills} bind:value={resume.skills} oninput={syncResume} placeholder="Languages, frameworks, tools, and technologies"></textarea></label>
            {/if}
          </section>
          <section class="form-section">
            <div class="reorder-section" role="listitem" draggable="true" ondragstart={(event) => startSectionDrag(event, 'education')} ondragover={(event) => event.preventDefault()} ondrop={() => dropSection('education')} ondragend={() => { draggedSection = null }}>
              <span class="drag-handle" aria-hidden="true">⠿</span>
              <button class="collapse-button" aria-expanded={!collapsedSections.education} onclick={() => setSectionCollapsed('education', !collapsedSections.education)}>
                <span class="accordion-chevron" aria-hidden="true">›</span><span>Education</span>
                <span class="entry-count">{resume.education.length}</span>
              </button>
              <span class="reorder-actions">
                <button aria-label="Move Education up" onclick={(event) => { event.stopPropagation(); moveSection('education', -1) }}>↑</button>
                <button aria-label="Move Education down" onclick={(event) => { event.stopPropagation(); moveSection('education', 1) }}>↓</button>
              </span>
              <button class="add-button" onclick={addEducation}>+ Add</button>
            </div>
            {#if !collapsedSections.education}
            {#each resume.education as item, index}
              <div class="entry-card compact-entry">
                <button class="remove-button" aria-label="Remove education" onclick={() => removeEducation(index)}>Delete</button>
                <div class="form-grid">
                  <label>School<input bind:value={item.school} oninput={syncResume} placeholder="University or institution" /></label>
                  <label>Degree<input bind:value={item.degree} oninput={syncResume} placeholder="Degree, field of study" /></label>
                  <label>Location<input bind:value={item.location} oninput={syncResume} placeholder="City, Country" /></label>
                  <label class="wide-field">Dates<input bind:value={item.dates} oninput={syncResume} placeholder="2019 – 2023" /></label>
                </div>
              </div>
            {/each}
            {/if}
          </section>
        </div>
      {/if}
      <div class="editor-footer">
        <span><kbd>⌘</kbd><kbd>S</kbd> to create PDF</span>
        <button class="compile-button" onclick={() => compile()} disabled={compiling || !tex.trim()}>
          {#if compiling}<span class="spinner"></span> Creating PDF{:else}Create PDF <span aria-hidden="true">↗</span>{/if}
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
      <div class="source-actions export-actions">
        <button onclick={copySource}>Copy .tex</button>
        <button onclick={exportSource}>Export .tex ZIP</button>
        {#if pdfBase64}<button onclick={downloadPDF}>Download PDF</button><button onclick={saveDraft}>Save .tex + PDF</button>{/if}
      </div>
      {#if exportMessage}<p class="export-message" role="status">{exportMessage}</p>{/if}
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
    <span>TECTONIC · LOCAL PDF COMPILATION</span>
  </footer>
</main>
