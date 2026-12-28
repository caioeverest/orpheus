#!/usr/bin/env bash
set -euo pipefail

scan() {
  local config=.gitleaks.toml
  if [[ "$1" == metadata ]]; then
    config=.gitleaks-metadata.toml
    set -- stdin
  fi
  gitleaks "$@" --config="$config" --redact=100 --no-banner --max-decode-depth=2 --max-archive-depth=2
}

case "$1" in
  staged|history|publication)
    ignored=$(git ls-files --cached --ignored --exclude-from=.gitignore)
    if [[ -n "$ignored" ]]; then
      echo "An ignored file is tracked. Check git ls-files -ci --exclude-from=.gitignore." >&2
      exit 1
    fi
    if [[ "$1" != staged ]]; then
      git log --all --format= --name-only -z | tr '\0' '\n' | scan stdin
      scan git --log-opts="--all --full-history"
      git log --all --format=%B | scan metadata
      if [[ "$1" == publication ]]; then
        if [[ $(git rev-parse --is-shallow-repository) == true ]]; then
          echo "Fetch the complete history and tags before checking publication." >&2
          exit 1
        fi
        git for-each-ref --format='%(refname)' | scan stdin
        git for-each-ref --format='%(taggername) %(taggeremail)%0a%(contents)' refs/tags | scan metadata
        git log --all --format='%an <%ae>%n%cn <%ce>' | scan metadata
      fi
    else
      git diff --cached --name-only --diff-filter=ACMRT -z | tr '\0' '\n' | scan stdin
      scan git --pre-commit --staged
    fi
    ;;
  message)
    scan metadata < "$2"
    ;;
  *) echo "Expected staged, history, publication or message." >&2; exit 2 ;;
esac
