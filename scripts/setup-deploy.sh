#!/usr/bin/env bash
# scripts/setup-deploy.sh
#
# Bootstraps the single Heroku production app + the GitHub repo
# configuration the release.yml / migrate.yml workflows need for the
# Orpheus cloud server. Idempotent: re-running reuses the existing app,
# refreshes stale secrets, leaves intact whatever is already correct.
#
# This is an enthusiast setup — one production app, no staging, no
# canary, no pipeline. A release lands directly on prod and the
# preceding ci.yml gate on every PR is the safety net.
#
# Prerequisites:
#   - heroku CLI authenticated  (heroku auth:whoami succeeds)
#   - gh     CLI authenticated  (gh   auth   status   succeeds)
#   - openssl available (mints the host key)
#   - jq     available (parses Heroku JSON outputs)
#   - run from inside the orpheus repo checkout (the git remote tells gh
#     which repo to configure)
#   - go (via mise) available IF you want VAPID keys minted automatically;
#     otherwise the script prints how to set them manually.
#
# Defaults target the cheapest viable Heroku setup:
#   - 1× heroku-postgresql:essential-0  ($5/mo)
#   - 1× eco web dyno  (~$5/mo shared eco-hours pool)
#   Monthly total ~$10 USD.
#
# Override via env vars or flags:
#   PROD_APP          (default: orpheus)
#   REGION            (default: us)
#   POSTGRES_TIER     (default: essential-0)
#   DYNO_TIER         (default: eco)
#   PROD_HOSTNAME     (default: orpheus.everest.codes — custom domain on
#                                 the app; set to ${PROD_APP}.herokuapp.com
#                                 to skip the custom domain)
#
# Usage:
#   scripts/setup-deploy.sh
#   PROD_APP=caioeverest-orpheus scripts/setup-deploy.sh
#   scripts/setup-deploy.sh --prod-app foo --prod-hostname my.example.com

set -euo pipefail

PROD_APP="${PROD_APP:-orpheus}"
REGION="${REGION:-us}"
POSTGRES_TIER="${POSTGRES_TIER:-essential-0}"
DYNO_TIER="${DYNO_TIER:-eco}"
PROD_HOSTNAME="${PROD_HOSTNAME:-orpheus.everest.codes}"

# ---------- arg parsing -------------------------------------------------------

while [[ $# -gt 0 ]]; do
	case "$1" in
	--prod-app)
		PROD_APP="$2"
		shift 2
		;;
	--region)
		REGION="$2"
		shift 2
		;;
	--postgres-tier)
		POSTGRES_TIER="$2"
		shift 2
		;;
	--dyno-tier)
		DYNO_TIER="$2"
		shift 2
		;;
	--prod-hostname)
		PROD_HOSTNAME="$2"
		shift 2
		;;
	-h | --help)
		sed -n '2,46p' "$0"
		exit 0
		;;
	*)
		echo "unknown flag: $1" >&2
		exit 2
		;;
	esac
done

# ---------- pretty output -----------------------------------------------------

if [[ -t 1 ]]; then
	BOLD=$'\033[1m'
	DIM=$'\033[2m'
	GREEN=$'\033[32m'
	YELLOW=$'\033[33m'
	RED=$'\033[31m'
	RESET=$'\033[0m'
else
	BOLD=""
	DIM=""
	GREEN=""
	YELLOW=""
	RED=""
	RESET=""
fi
info() { printf "%s\n" "${DIM}→ $*${RESET}"; }
ok() { printf "%s\n" "${GREEN}✓ $*${RESET}"; }
warn() { printf "%s\n" "${YELLOW}! $*${RESET}"; }
fail() {
	printf "%s\n" "${RED}✗ $*${RESET}" >&2
	exit 1
}
section() { printf "\n%s\n" "${BOLD}─── $* ───${RESET}"; }

# ---------- preflight ---------------------------------------------------------

section "preflight"

for bin in heroku gh openssl jq git; do
	command -v "$bin" >/dev/null 2>&1 || fail "missing required binary: $bin"
done
ok "all required binaries present (heroku, gh, openssl, jq, git)"

heroku auth:whoami >/dev/null 2>&1 || fail "heroku CLI not authenticated. run: heroku login"
HEROKU_EMAIL=$(heroku auth:whoami)
ok "heroku: $HEROKU_EMAIL"

gh auth status >/dev/null 2>&1 || fail "gh CLI not authenticated. run: gh auth login"
GH_LOGIN=$(gh api user --jq .login)
GH_USER_ID=$(gh api user --jq .id)
ok "gh:     $GH_LOGIN (id $GH_USER_ID)"

REPO=$(gh repo view --json nameWithOwner -q .nameWithOwner 2>/dev/null || true)
[[ -n "$REPO" ]] || fail "could not resolve current github repository — are you inside a checkout with a github remote?"
ok "repo:   $REPO"

# A go toolchain (preferably via mise) lets us mint VAPID keys with the app's
# own `vapid-keys` subcommand. Resolve a runner now; empty means "not available".
GO_RUN=""
if command -v mise >/dev/null 2>&1 && mise exec -- go version >/dev/null 2>&1; then
	GO_RUN="mise exec -- go"
elif command -v go >/dev/null 2>&1; then
	GO_RUN="go"
fi

PUBLIC_URL="https://${PROD_HOSTNAME}"
[[ "$PROD_HOSTNAME" == "${PROD_APP}.herokuapp.com" ]] && PUBLIC_URL="https://${PROD_APP}.herokuapp.com"

# ---------- step 1: heroku app -----------------------------------------------

section "heroku app"

if heroku apps:info -a "$PROD_APP" --json >/dev/null 2>&1; then
	ok "exists: $PROD_APP"
else
	info "creating $PROD_APP (region=$REGION, stack=container)…"
	heroku apps:create "$PROD_APP" --region "$REGION" --stack container >/dev/null
	ok "created: $PROD_APP"
fi

# ---------- step 2: postgres add-on ------------------------------------------

section "postgres add-on"

if heroku addons --app "$PROD_APP" --json | jq -e '.[] | select(.addon_service.name=="heroku-postgresql")' >/dev/null 2>&1; then
	ok "postgres already on $PROD_APP"
else
	info "provisioning heroku-postgresql:${POSTGRES_TIER} on ${PROD_APP}…"
	heroku addons:create "heroku-postgresql:$POSTGRES_TIER" -a "$PROD_APP" --wait >/dev/null
	ok "provisioned postgres on $PROD_APP"
fi
PROD_PG=$(heroku addons --app "$PROD_APP" --json | jq -r '.[] | select(.addon_service.name=="heroku-postgresql") | .name' | head -n1)
ok "postgres: $PROD_PG (provides DATABASE_URL)"

# ---------- step 3: custom domain --------------------------------------------

section "custom domain"

if [[ "$PROD_HOSTNAME" == "${PROD_APP}.herokuapp.com" ]]; then
	ok "PROD_HOSTNAME is the default herokuapp.com hostname; skipping custom domain"
else
	if heroku domains -a "$PROD_APP" --json | jq -e --arg host "$PROD_HOSTNAME" '.[] | select(.hostname==$host)' >/dev/null 2>&1; then
		ok "domain $PROD_HOSTNAME already on $PROD_APP"
	else
		info "adding domain $PROD_HOSTNAME to ${PROD_APP}…"
		heroku domains:add "$PROD_HOSTNAME" -a "$PROD_APP" >/dev/null
		ok "added domain: $PROD_HOSTNAME"
	fi

	DNS_TARGET=$(heroku domains -a "$PROD_APP" --json | jq -r --arg host "$PROD_HOSTNAME" '.[] | select(.hostname==$host) | .cname')

	# certs:auto:enable is a no-op if already on. ACM auto-issues a Let's
	# Encrypt cert once DNS resolves.
	heroku certs:auto:enable -a "$PROD_APP" >/dev/null 2>&1 || true
	ok "ACM enabled on $PROD_APP — Let's Encrypt cert auto-issues once DNS resolves"

	warn "DNS action required (skip if already configured):
   At your DNS provider for $(echo "$PROD_HOSTNAME" | sed -E 's/^[^.]+\.//'), add a CNAME record:
     name:   $(echo "$PROD_HOSTNAME" | cut -d. -f1)
     target: $DNS_TARGET
     TTL:    300
   ACM provisioning takes ~45 min after DNS resolves. Watch with:
     heroku certs:auto -a $PROD_APP"
fi

# ---------- step 4: app config vars ------------------------------------------

section "app config"

# ORPHEUS_HOST_KEY resolution (a re-run must never rotate the live host key,
# which would lock out an active desktop host):
#   1. caller-supplied $ORPHEUS_HOST_KEY env var (explicit override)
#   2. existing key on the prod app, if any (the desired re-run path)
#   3. mint a fresh 32-byte key (true first-time setup)
HOST_KEY="${ORPHEUS_HOST_KEY:-}"
if [[ -z "$HOST_KEY" ]]; then
	HOST_KEY=$(heroku config:get ORPHEUS_HOST_KEY -a "$PROD_APP" 2>/dev/null || true)
	[[ -n "$HOST_KEY" ]] && info "reusing existing ORPHEUS_HOST_KEY from ${PROD_APP}"
fi
if [[ -z "$HOST_KEY" ]]; then
	HOST_KEY=$(openssl rand -hex 32)
	info "minted a fresh ORPHEUS_HOST_KEY (first-time setup)"
fi

# VAPID keys resolution (rotating them invalidates every stored push
# subscription, so reuse aggressively):
#   1. caller-supplied env vars (both must be set)
#   2. existing pair on the prod app
#   3. mint a fresh pair with the app's own `vapid-keys` subcommand (needs go)
VAPID_PUBLIC="${ORPHEUS_VAPID_PUBLIC:-}"
VAPID_PRIVATE="${ORPHEUS_VAPID_PRIVATE:-}"
if [[ -z "$VAPID_PUBLIC" || -z "$VAPID_PRIVATE" ]]; then
	EXIST_PUB=$(heroku config:get ORPHEUS_VAPID_PUBLIC -a "$PROD_APP" 2>/dev/null || true)
	EXIST_PRIV=$(heroku config:get ORPHEUS_VAPID_PRIVATE -a "$PROD_APP" 2>/dev/null || true)
	if [[ -n "$EXIST_PUB" && -n "$EXIST_PRIV" ]]; then
		VAPID_PUBLIC="$EXIST_PUB"
		VAPID_PRIVATE="$EXIST_PRIV"
		info "reusing existing VAPID key pair from ${PROD_APP}"
	fi
fi
if [[ -z "$VAPID_PUBLIC" || -z "$VAPID_PRIVATE" ]]; then
	if [[ -n "$GO_RUN" ]]; then
		info "minting a fresh VAPID key pair via 'vapid-keys'…"
		VAPID_OUT=$($GO_RUN run -tags server . vapid-keys)
		VAPID_PUBLIC=$(echo "$VAPID_OUT" | sed -n 's/^ORPHEUS_VAPID_PUBLIC=//p')
		VAPID_PRIVATE=$(echo "$VAPID_OUT" | sed -n 's/^ORPHEUS_VAPID_PRIVATE=//p')
		[[ -n "$VAPID_PUBLIC" && -n "$VAPID_PRIVATE" ]] || fail "could not parse VAPID keys from 'vapid-keys' output"
		ok "minted a fresh VAPID key pair"
	else
		warn "no go toolchain found — skipping VAPID key generation.
   Web Push will be disabled until you set them. Mint and set later with:
     KEYS=\$(mise exec -- go run -tags server . vapid-keys)
     heroku config:set -a $PROD_APP \$KEYS"
	fi
fi

info "setting config on ${PROD_APP}…"
declare -a CFG=(
	ENV=prod
	"ORPHEUS_HOST_KEY=$HOST_KEY"
	"ORPHEUS_PUBLIC_URL=$PUBLIC_URL"
)
[[ -n "$VAPID_PUBLIC" ]] && CFG+=("ORPHEUS_VAPID_PUBLIC=$VAPID_PUBLIC")
[[ -n "$VAPID_PRIVATE" ]] && CFG+=("ORPHEUS_VAPID_PRIVATE=$VAPID_PRIVATE")
heroku config:set -a "$PROD_APP" "${CFG[@]}" >/dev/null
ok "$PROD_APP: ENV=prod, ORPHEUS_HOST_KEY (hidden), ORPHEUS_PUBLIC_URL=$PUBLIC_URL, VAPID keys ${VAPID_PUBLIC:+(set)}${VAPID_PUBLIC:-(unset)}"

info "web dyno is NOT created here — it materialises on first release.
   release.yml pins it to '$DYNO_TIER' via 'heroku ps:scale web=1:$DYNO_TIER'
   right after the first container:release, so the cheapest tier sticks."

# ---------- step 5: heroku API key for github actions ------------------------

section "heroku API key for GitHub Actions"

info "minting a long-lived API key via heroku authorizations:create…"
TOKEN_JSON=$(heroku authorizations:create -d "orpheus github actions ($REPO)" --json)
HEROKU_API_KEY=$(echo "$TOKEN_JSON" | jq -r '.access_token.token')
HEROKU_AUTH_ID=$(echo "$TOKEN_JSON" | jq -r '.id')
[[ -n "$HEROKU_API_KEY" && "$HEROKU_API_KEY" != "null" ]] || fail "could not parse access_token.token from heroku response"
ok "key minted (heroku authorization id: ${HEROKU_AUTH_ID})"
info "  to revoke this one later:  heroku authorizations:revoke ${HEROKU_AUTH_ID}"

# Revoke older keys minted by this script in previous runs (match by description).
OLD_AUTHS=$(heroku authorizations --json | jq -r --arg id "$HEROKU_AUTH_ID" --arg desc "orpheus github actions ($REPO)" '.[] | select(.description==$desc and .id!=$id) | .id')
if [[ -n "$OLD_AUTHS" ]]; then
	while IFS= read -r old; do
		[[ -z "$old" ]] && continue
		info "revoking older auth: $old"
		heroku authorizations:revoke "$old" >/dev/null || true
	done <<<"$OLD_AUTHS"
	ok "revoked older auth tokens minted by previous runs"
else
	ok "no older auth tokens from previous runs to revoke"
fi

# ---------- step 6: github secrets -------------------------------------------

section "github repository secrets"

gh secret set HEROKU_API_KEY --repo "$REPO" --body "$HEROKU_API_KEY" >/dev/null
ok "set secret: HEROKU_API_KEY"
gh secret set HEROKU_EMAIL --repo "$REPO" --body "$HEROKU_EMAIL" >/dev/null
ok "set secret: HEROKU_EMAIL"

# ---------- step 7: github repository variables ------------------------------

section "github repository variables"

set_var() {
	local name=$1 value=$2
	gh variable set "$name" --repo "$REPO" --body "$value" >/dev/null
	ok "set variable: $name=$value"
}
set_var HEROKU_APP_PROD "$PROD_APP"
set_var HEROKU_HEALTHCHECK_PATH "/healthz"
set_var HEROKU_DYNO_TIER "$DYNO_TIER"

# ---------- step 8: github deployment environment ----------------------------

section "github deployment environment"

# GitHub Free + private repos can't set protection rules; the PUT returns 422.
# Try the protected shape first; on 422 fall back to a bare environment.
create_env() {
	local env_name=$1
	local protected_body=$2

	if [[ -n "$protected_body" ]]; then
		if printf '%s' "$protected_body" | gh api --method PUT "repos/$REPO/environments/$env_name" --input - >/tmp/setup_deploy_env.log 2>&1; then
			ok "$env_name environment ready (with protection rules)"
			rm -f /tmp/setup_deploy_env.log
			return 0
		fi
		if grep -q "billing plan" /tmp/setup_deploy_env.log; then
			warn "$env_name: protection rules unavailable on the current GitHub plan; creating without gates"
		else
			warn "$env_name: protection rule request rejected:"
			sed -E 's/^/   /' /tmp/setup_deploy_env.log >&2
			warn "   falling back to bare environment"
		fi
		rm -f /tmp/setup_deploy_env.log
	fi
	gh api --method PUT "repos/$REPO/environments/$env_name" --silent
	ok "$env_name environment ready (no protection rules)"
}

PROD_PROTECTED_BODY=$(
	cat <<JSON
{
  "wait_timer": 0,
  "prevent_self_review": false,
  "reviewers": [
    { "type": "User", "id": $GH_USER_ID }
  ]
}
JSON
)
create_env production "$PROD_PROTECTED_BODY"

# ---------- summary -----------------------------------------------------------

section "summary"

cat <<EOF
${BOLD}heroku${RESET}
  app:         ${PROD_APP}  →  ${PUBLIC_URL}
  dyno:        ${DYNO_TIER} (pinned by release.yml on first release)
  postgres:    ${POSTGRES_TIER} (${PROD_PG})
  monthly:     ~\$10  (1× \$5 essential-0 postgres + \$5 eco-hours pool)
  config:      ENV=prod, ORPHEUS_HOST_KEY (hidden),
               ORPHEUS_PUBLIC_URL=${PUBLIC_URL},
               ORPHEUS_VAPID_PUBLIC/PRIVATE ${VAPID_PUBLIC:+(set)}${VAPID_PUBLIC:-(UNSET — see warning above)}

${BOLD}github${RESET}
  repo:        $REPO
  secrets:     HEROKU_API_KEY, HEROKU_EMAIL
  variables:   HEROKU_APP_PROD=$PROD_APP
               HEROKU_HEALTHCHECK_PATH=/healthz
               HEROKU_DYNO_TIER=$DYNO_TIER
  env:         production

${BOLD}next steps${RESET}
  1. (if PROD_HOSTNAME is a custom domain) finish the DNS CNAME record
     printed above; wait ~45 min for ACM to issue the cert.
  2. (if VAPID keys were not set) mint + set them as shown above.
  3. Cut a release tag:
       git tag -a v0.1.0 -m 'first cloud release' && git push origin v0.1.0
       gh release create v0.1.0 --generate-notes
  4. release.yml builds the prod image, pushes to ${PROD_APP}'s container
     registry, releases it, and pins the web dyno to ${DYNO_TIER}.
  5. migrate.yml runs in parallel — only invokes 'migrator up' if
     migrations/ changed between this tag and the prior one.

  Revoke the GitHub-Actions Heroku API key later:
    heroku authorizations:revoke ${HEROKU_AUTH_ID}
EOF
