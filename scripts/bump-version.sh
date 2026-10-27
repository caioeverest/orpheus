#!/usr/bin/env bash
set -euo pipefail

new="${1:-}"
if [[ ! "$new" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "usage: scripts/bump-version.sh X.Y.Z" >&2
  exit 1
fi

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

old="$(tr -d '[:space:]' < internal/buildinfo/version.txt)"
if [[ "$old" == "$new" ]]; then
  echo "already $new"
  exit 0
fi

sedi() {
  if sed --version >/dev/null 2>&1; then sed -i "$@"; else sed -i '' "$@"; fi
}

files=(
  build/config.yml
  build/darwin/Info.dev.plist
  build/darwin/Info.plist
  build/linux/nfpm/nfpm.yaml
  build/windows/info.json
  build/windows/msix/app_manifest.xml
  build/windows/msix/template.xml
  build/windows/nsis/wails_tools.nsh
  build/windows/wails.exe.manifest
)

for f in "${files[@]}"; do
  sedi "s/$old\.0/$new.0/g; s/$old/$new/g" "$f"
done

printf '%s\n' "$new" > internal/buildinfo/version.txt

grep -rn "$old" "${files[@]}" internal/buildinfo/version.txt && {
  echo "stale $old remains" >&2
  exit 1
}
echo "version $old -> $new"
