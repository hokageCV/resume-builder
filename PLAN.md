# Local LaTeX Resume Tailor

## Goal
Desktop app: base `.tex` resume + job description → tailored `.tex` + PDF preview.
Layout and preamble are never touched by the LLM.

## Non-goals
Cover letters, multi-page resumes, resume parsing from PDF/Word, cloud sync, user accounts.

## Stack
- Wails v2 (Go) with the Svelte or vanilla TS template (no React/Tailwind)
- Tectonic for compilation (fallback: system `pdflatex`)
- LLM: `sashabaranov/go-openai` with configurable BaseURL + key + model
  (covers OpenAI, Ollama, Gemini and Anthropic compat endpoints)
- UI: `<textarea>` for the JD, `<textarea>` for the .tex (CodeMirror later if wanted),
  PDF shown via blob URL in `<iframe>`

## Key design: edits, not rewrites
1. Go parses the body and extracts editable units (`\resumeItem{...}`, summary line).
   Each gets an ID: `b1`, `b2`, ...
2. LLM receives: JD + units as JSON + `facts.md` (your true skills/experience).
   LLM returns JSON only: `[{"id":"b3","text":"..."}]`.
3. Go validates:
   - IDs exist, text is non-empty
   - Length is at most the original +10%
   - Only skills present in `facts.md` or the original text
4. Go escapes `& % $ # _ { } ~ ^ \` in the text, then splices it into the original .tex.
5. Preamble and macros are never sent to the LLM, so there is nothing to protect.

## Phases

### Phase 0: Feasibility (half day)
- [x] Compile a representative one-file resume with Tectonic on the CLI.
- [x] Decide: Tectonic only for the first version; defer pdflatex fallback.
      The existing Overleaf resume uses pdfTeX-only commands and a package that
      crashes this system's Tectonic build, but the app does not need that template.

### Phase 1: Compile pipeline
- [x] `wails init -n resume-tailor -t svelte-ts`
- [x] `Compile(tex string) (pdfBase64, log string, err)`:
      temp dir, `tectonic -X compile`, 60s timeout via context, cleanup after.
- [x] Page count via `pdfcpu`, returned with the result.
- [x] UI: .tex textarea + PDF iframe + Compile button (Cmd/Ctrl+S).

### Phase 2: Tailoring
- [x] Settings JSON in `os.UserConfigDir()`; API key in OS keyring (`zalando/go-keyring`).
- [x] Optional Codex sign-in through the installed Codex CLI; do not read or store its OAuth tokens.
- [x] Unit extractor + splicer + escaper (unit-tested, no LLM needed).
- [x] Tailor(jd) → JSON edits → apply → compile.
- [x] If pages > 1: one retry asking the LLM to shorten the longest edited units.
- [x] If compile fails: show log; optional single "Ask LLM to fix" button (max 1 retry).

### Phase 3: Workflow polish
- [x] Per-bullet diff with accept/reject (simple list: old vs new, checkbox).
- [x] Save `.tex` and PDF to a chosen folder as `Company_Role_YYYY-MM-DD.{tex,pdf}`.
- [ ] Copy .tex / Export .zip (.tex + .cls + assets).

## Done when
- A real JD produces a 1-page PDF in under 30s.
- Preamble is byte-identical to the original.
- No invented skills versus `facts.md`.
- Escaping and splicing have unit tests.
