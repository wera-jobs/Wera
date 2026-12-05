#!/usr/bin/env bash
# The extension's nightly live test (wera-extension#139), on the home server.
#
#   deploy/live-test/nightly.sh     (from cron: see README.md)
#
# 1. Updates its own clones of Wera and the extension (main) in WORK, so the
#    checkouts people work in, and the dist/ they may load, are never touched.
# 2. Starts a Wera API on 127.0.0.1:8092 against the wera_dev database (never
#    the live one), with the test account in ACCOUNT_ENV.
# 3. Builds the extension's test build and runs Autofill on fresh postings
#    from public board APIs. Nothing is sent to any site; nothing is submitted.
# 4. Records the night in the live database through the running API
#    container (wera live-test import), for the admin app's Autofill quality.
set -euo pipefail
# Cron's PATH is short: Go lives in /usr/local/go, typst (the API's PDF
# renderer) in ~/.local/bin. Without typst every cover letter PDF is a 503
# and attaching one is never tested (#364).
export PATH=/usr/local/go/bin:$HOME/.local/bin:/usr/local/bin:/usr/bin:/bin:$PATH
command -v typst >/dev/null || { echo "typst is not installed: the API could not make PDFs" >&2; exit 1; }

work=${LIVE_TEST_DIR:-$HOME/wera-live-test}
account_env=${ACCOUNT_ENV:-$HOME/.config/wera/live-test.env} # WERA_EMAIL=... WERA_PASSWORD=... (a test account on wera_dev)
repo=$(cd "$(dirname "$0")/../.." && pwd)                    # this checkout: its .env and docker compose
port=8092
mkdir -p "$work"
# shellcheck source=/dev/null
source "$account_env"
: "${WERA_EMAIL:?set WERA_EMAIL in $account_env}" "${WERA_PASSWORD:?set WERA_PASSWORD in $account_env}"

update() { # repo-url dir
	if [[ -d $2/.git ]]; then
		# Under cron there may be no SSH agent: then the night runs on the last copy.
		if git -C "$2" fetch -q origin main; then git -C "$2" reset -q --hard origin/main; else echo "could not update $2; using the copy there"; fi
	else
		git clone -q -b main "$1" "$2"
	fi
}
update git@github.com:wera-jobs/Wera.git "$work/wera"
update git@github.com:wera-jobs/wera-extension.git "$work/wera-extension"

(cd "$work/wera" && go build -o "$work/wera-api" ./cmd/wera)
(cd "$work/wera-extension" && npm ci --silent && npx playwright install chromium >/dev/null && WERA_OPEN_SHADOW=1 npm run -s build >/dev/null)

# The API on wera_dev. The database URL is given explicitly: cmd/wera would otherwise read the live one from .env.
password=$(grep -E '^POSTGRES_PASSWORD=' "$repo/.env" | cut -d= -f2-)
# The schema first: the API must never serve a night on the old one (#364).
(cd "$repo" && DATABASE_URL="postgres://wera:${password}@localhost:5433/wera_dev?sslmode=disable" "$work/wera-api" migrate >/dev/null)
(
	cd "$repo"
	DATABASE_URL="postgres://wera:${password}@localhost:5433/wera_dev?sslmode=disable" HTTP_ADDR=127.0.0.1:$port \
		PUBLIC_ORIGINS=http://127.0.0.1:$port COOKIE_SECURE=false exec "$work/wera-api" serve
) >"$work/api.log" 2>&1 &
api=$!
trap 'kill $api 2>/dev/null || true' EXIT
for _ in $(seq 1 60); do curl -sf "http://127.0.0.1:$port/healthz" >/dev/null && break; sleep 1; done

night="$work/night-$(date +%F).json"
out="$work/out-$(date +%F)"
(cd "$work/wera-extension" && WERA_API=http://127.0.0.1:$port WERA_EMAIL=$WERA_EMAIL WERA_PASSWORD=$WERA_PASSWORD \
	timeout 3h node scripts/live-test.mjs dist "$out" >"$night")

(cd "$repo" && docker compose exec -T wera-api /app/wera live-test import - <"$night")
# Keep two weeks of runs.
find "$work" -maxdepth 1 \( -name 'night-*.json' -o -name 'out-*' \) -mtime +14 -exec rm -rf {} +
