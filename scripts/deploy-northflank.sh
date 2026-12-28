#!/usr/bin/env bash
set -euo pipefail

head_sha=$(gh api "repos/$GITHUB_REPOSITORY/commits/main" --jq .sha)
test -n "$head_sha"
if [[ "$head_sha" != "$GITHUB_SHA" ]]; then
  echo "Skipping $GITHUB_SHA because main has advanced to $head_sha."
  exit 0
fi

: "${NORTHFLANK_API_TOKEN:?Missing Northflank token in the production environment}"
: "${NORTHFLANK_REGISTRY_ID:?Missing Northflank GHCR credential ID}"
payload=$(jq -nc --arg image "$SERVER_IMAGE" --arg credentials "$NORTHFLANK_REGISTRY_ID" \
  '{deployment: {instances: 1, external: {imagePath: $image, credentials: $credentials}}}')
curl --request PATCH --fail --silent --show-error --max-time 60 \
  --header "Authorization: Bearer $NORTHFLANK_API_TOKEN" \
  --header 'Content-Type: application/json' --data "$payload" --output /dev/null \
  https://api.northflank.com/v1/projects/default/services/deployment/orpheus-server

ready() {
  curl --fail --silent --max-time 10 "https://$1.everest.codes/healthz" |
    jq -e --arg sha "$GITHUB_SHA" '.version == $sha and .db == "ok" and .mode == "production"' >/dev/null
}

for _ in {1..30}; do
  if ready eurydice && ready hades; then
    echo "Both domains serve $GITHUB_SHA with PostgreSQL connected."
    exit 0
  fi
  sleep 10
done
echo "Deployment did not become healthy on both domains. Check startup and migration logs." >&2
exit 1
