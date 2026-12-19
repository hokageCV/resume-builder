# Resume Tailor

A local-first desktop app for editing and previewing LaTeX resumes.

## How it works

- Compile a single `.tex` document locally with Tectonic.
- Tailor only `\resumeItem{...}` bullets and the first `\item` in a Summary
  section. The preamble and other document structure are not sent to the model.
- Configure an OpenAI-compatible endpoint in Settings. API keys go in the OS
  keyring; the endpoint, model, and settings stay in the user config directory.
  Set a separate default export filename there, with an optional timestamp.
  When timestamps are off, repeated exports use a numbered suffix rather than
  overwriting an existing file. The current value applies to exports
  immediately; use **Save settings** to retain it between launches.
- Alternatively, select **Codex CLI / ChatGPT sign-in**. This invokes the
  installed Codex CLI with read-only sandboxing and ephemeral sessions; sign-in
  is managed by Codex (`codex login`), and this app does not read OAuth tokens.
- Tailoring sends the job description, supplied facts, and extracted text to
  that endpoint only after you choose **Tailor + compile**.
- When Codex is selected, the same tailoring data is sent to OpenAI through the
  ChatGPT account configured in Codex CLI. ChatGPT plan availability and usage
  limits apply.
- Proposed edits are reviewed individually before they are applied. After a
  successful compile, save the `.tex` and PDF to a chosen folder or copy the
  source. ZIP export currently contains `main.tex` only; multi-file projects
  and bundling `.cls` files/assets require project import, which is not yet
  supported.
- Choose **Edit with chat** in the resume editor to rewrite existing summary,
  skills, experience or project text. Press Enter to send or Shift+Enter for a
  new line. Each request shares resume text (including contact details and
  links) and up to four recent exchanges with your configured provider.
  **Apply edit** saves that change to the active variant and rebuilds the PDF.
  Fork first to keep the original. Rewritten bullets use plain text and lose
  any inline formatting. A new reply replaces pending proposals. Leaving
  chat or switching variants clears the conversation.
- Use **JD Matcher** to compare a saved resume variant with a job description.
  The review includes a fit score, strengths, gaps, and optional resume edits.
  Prompt and positioning guidance can be added for each review; the review
  itself and that guidance are not saved.
- Accepting selected suggestions creates a new resume variant named for the
  company. The source variant is left unchanged. The matcher sends the job
  description, header/contact text, resume links, summary, skills, achievements,
  project details, and any guidance you entered to the configured model. Link
  context is sent as plain text; PDF icon glyphs and LaTeX markup are excluded.

## Requirements

- Go
- Node.js and npm
- Tectonic on `PATH`
- Optional: Codex CLI on `PATH` for ChatGPT sign-in
- On Fedora Linux: `gtk3-devel`, `webkit2gtk4.1-devel`, and `libsoup3-devel`

The Fedora WebKitGTK 4.1 build requires Wails' `webkit2_41` Go build tag.

## Development

```sh
cd resume-tailor
PATH="$HOME/go/bin:$PATH" WAILS_DEV_ALLOWED_HOSTS=wails.localhost wails dev -tags webkit2_41
```

The editor compiles a single `.tex` document in a temporary directory. Tectonic
may download missing TeX packages the first time a document is compiled.
External assets and multi-file projects are not supported yet.

## Build

```sh
cd resume-tailor
PATH="$HOME/go/bin:$PATH" wails build -tags webkit2_41
```

## Install on Fedora Linux

After building, install the executable and desktop-menu launcher for the current
user (no `sudo` required). Run the same command again after rebuilding to
upgrade the installed app:

```sh
cd resume-tailor
./install-linux.sh
```

Launch **Resume Tailor** from the desktop app menu, or run
`~/.local/opt/resume-tailor/resume-tailor` directly. The Wails executable
includes the frontend, but Linux WebKitGTK/GTK runtime libraries must be
installed on the system. Tectonic must also be on `PATH` for PDF compilation;
Codex CLI is optional and only needed for Codex sign-in.
