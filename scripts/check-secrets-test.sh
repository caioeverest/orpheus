#!/usr/bin/env bash
set -euo pipefail

repo=$(mktemp -d)
trap 'rm -rf "$repo"' EXIT
cp .gitleaks*.toml .gitignore scripts/check-secrets.sh "$repo/"
cd "$repo"
git init -q
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
git config user.name Fixture
git config user.email "$(git config user.name)@unit.invalid"
git config core.hooksPath /dev/null
git config commit.gpgsign false
git config tag.gpgsign false

expect_blocked() {
  if ./check-secrets.sh "$@" >scan.log 2>&1 || ! grep -q 'leaks found: [1-9]' scan.log; then
    echo "Expected a finding in $1" >&2
    exit 1
  fi
}

email=$(git config user.email)
git commit -qm "test: metadata $email" --allow-empty
git tag -a test -m "tagger $email"
./check-secrets.sh publication

printf 'Authorization: Bearer %s\n' "$(git rev-parse HEAD)" >message
expect_blocked message message
for file in AGENTS.md main.go; do
  echo "$email" >"$file"
  git add "$file"
  expect_blocked staged
  git restore --staged "$file"
done
git add AGENTS.md
git commit -qm 'test: add personal data'
git rm -q AGENTS.md
git commit -qm 'test: remove personal data'
expect_blocked history
