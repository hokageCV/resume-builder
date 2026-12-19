#!/usr/bin/env bash
set -euo pipefail

app_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
app_path="$HOME/.local/opt/resume-tailor/resume-tailor"
launcher_path="$HOME/.local/opt/resume-tailor/launch-linux.sh"
icon_path="$HOME/.local/share/pixmaps/resume-tailor.png"
desktop_path="$HOME/.local/share/applications/resume-tailor.desktop"

if [[ ! -x "$app_dir/build/bin/resume-tailor" ]]; then
  echo "Build the app first: PATH=\"\$HOME/go/bin:\$PATH\" wails build -tags webkit2_41" >&2
  exit 1
fi

install -Dm755 "$app_dir/build/bin/resume-tailor" "$app_path"
install -Dm755 "$app_dir/launch-linux.sh" "$launcher_path"
install -Dm644 "$app_dir/build/appicon.png" "$icon_path"
install -d "$(dirname "$desktop_path")"

escaped_app_path="${launcher_path//\\/\\\\}"
escaped_app_path="${escaped_app_path//\"/\\\"}"
cat > "$desktop_path" <<EOF
[Desktop Entry]
Type=Application
Name=Resume Tailor
Comment=Edit and tailor LaTeX resumes
Exec="$escaped_app_path"
Icon=resume-tailor
Terminal=false
Categories=Office;
EOF
chmod 644 "$desktop_path"

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$HOME/.local/share/applications" >/dev/null
fi

printf 'Installed Resume Tailor.\nLauncher: %s\nRun directly: %s\n' "$desktop_path" "$app_path"
