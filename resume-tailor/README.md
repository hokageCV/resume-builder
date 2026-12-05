# Resume Tailor

A local-first desktop app for editing and previewing LaTeX resumes.

## Requirements

- Go
- Node.js and npm
- Tectonic on `PATH`
- On Fedora Linux: `gtk3-devel`, `webkit2gtk4.1-devel`, and `libsoup3-devel`

The Fedora WebKitGTK 4.1 build requires Wails' `webkit2_41` Go build tag.

## Development

```sh
cd resume-tailor
PATH="$HOME/go/bin:$PATH" wails dev -tags webkit2_41
```

The editor compiles a single `.tex` document in a temporary directory. Tectonic
may download missing TeX packages the first time a document is compiled.

## Build

```sh
PATH="$HOME/go/bin:$PATH" wails build -tags webkit2_41
```
