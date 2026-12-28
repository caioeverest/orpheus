#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
printf '# Orpheus\n\nThe MIT license covers the original code. Music and icons require separate permission.\n\n'
cat LICENSE
printf '\n'
printf '# Inter Medium\n\n'
cat "orpheu/Inter Font License.txt"
printf '\n\n# Frontend dependencies\n\n'
cat orpheu/dist/licenses.md

printf '\n\n# Go runtime and standard library\n\n'
cat "$(go env GOROOT)/LICENSE"

go list -deps -tags production -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' . |
  sort -u |
  while read -r module version dir; do
    [[ -n "$module" ]] || continue
    printf '\n\n# %s %s\n\n' "$module" "$version"
    license="$dir/LICENSE"
    if [[ ! -f "$license" ]]; then
      license="$dir/LICENSE.txt"
    fi
    cat "$license"
    for notice in NOTICE PATENTS; do
      if [[ -f "$dir/$notice" ]]; then
        printf '\n'
        cat "$dir/$notice"
      fi
    done
  done
