#!/bin/sh
# Desktop sessions may skip the shell configuration that adds pnpm to PATH.
export PATH="$PATH:$HOME/.local/share/pnpm/bin"
exec "$HOME/.local/opt/resume-tailor/resume-tailor" "$@"
