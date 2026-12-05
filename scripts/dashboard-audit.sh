#!/usr/bin/env bash
# The dashboard's browser audit, run locally (spc-2610040741034208 D27):
# `make dashboard-audit` calls this. It gates nothing: neither `make precheck`
# nor `make preflight` runs it, and no CI job a merge waits on does.
#
# It installs the Playwright that .github/workflows/site-screenshots.yml pins
# (adr-47's one sanctioned Node dependency) into a temporary folder outside
# the repository, with the Chromium and WebKit builds that version names,
# which Playwright keeps in its own browser cache; nothing is written into
# the checkout and no node manifest is committed. It starts the audit's
# fixture (TestServeAuditFixture, which serves the board on the loopback
# address through the dashboard's own handler and listens in a test file
# alone), runs internal/surface/dashboard/audit/audit.js against it, and
# writes the report to the main checkout's local tier,
# .abcd/.work.local/logs/dashboard-audit/<UTC stamp>/, which is never
# committed. If WebKit cannot be fetched (offline, say), the audit runs in
# Chromium alone and the report says so.
#
# On a development machine the fixture's test run waits at abcd's load gate
# like every other test run; in CI (CI=true) the runner is the job's own and
# the test runs directly. The fixture stops when this script leaves, by a file
# it watches, and by itself after thirty minutes.
#
# Usage: scripts/dashboard-audit.sh [engine,engine]   (default chromium,webkit)
set -euo pipefail

src="${BASH_SOURCE[0]}"
root="$(CDPATH='' cd -P -- "$(dirname -- "$src")/.." && pwd)"
cd "$root"

for tool in node npm go git; do
	if ! command -v "$tool" >/dev/null 2>&1; then
		echo "dashboard-audit: $tool is not on PATH; nothing ran" >&2
		exit 2
	fi
done

# The one pin, read from the workflow that sanctions it.
version="$(sed -n "s/^ *PLAYWRIGHT_VERSION: *'\([0-9.]*\)'.*/\1/p" .github/workflows/site-screenshots.yml | head -n 1)"
if [ -z "$version" ]; then
	echo "dashboard-audit: no PLAYWRIGHT_VERSION pin in .github/workflows/site-screenshots.yml; nothing ran" >&2
	exit 2
fi

# The report goes to the main checkout's local tier, also from a worktree.
common="$(git rev-parse --path-format=absolute --git-common-dir)"
main="$(dirname -- "$common")"
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
report="$main/.abcd/.work.local/logs/dashboard-audit/$stamp"
mkdir -p "$report"

work="$(mktemp -d "${TMPDIR:-/tmp}/abcd-dashboard-audit.XXXXXX")"
mkdir -p "$work/fixture"
fixture_pid=""
# shellcheck disable=SC2329 # run by the EXIT trap below
finish() {
	# The fixture watches for this file and stops; nothing is signalled.
	: >"$work/fixture/stop"
	if [ -n "$fixture_pid" ]; then
		wait "$fixture_pid" 2>/dev/null || true
	fi
	case $work in
	"${TMPDIR:-/tmp}"/abcd-dashboard-audit.*) rm -rf -- "$work" ;;
	esac
}
trap finish EXIT

echo "dashboard-audit: installing playwright@$version into a temporary folder"
npm install --prefix "$work/node" --no-fund --no-audit --no-save --loglevel=error "playwright@$version" >"$report/npm.log" 2>&1
# Playwright's own command line, run by node by name.
pwcli="$work/node/node_modules/playwright/cli.js"

engines="${1:-chromium,webkit}"
# A CI runner installs the browsers' system libraries too; a development
# machine is left as it is.
deps=()
if [ "${CI:-}" = "true" ]; then
	deps=(--with-deps)
fi
ready=""
for engine in ${engines//,/ }; do
	if node "$pwcli" install ${deps[@]+"${deps[@]}"} "$engine" >>"$report/browsers.log" 2>&1; then
		ready="${ready:+$ready,}$engine"
	else
		echo "dashboard-audit: $engine could not be fetched (see browsers.log); the audit runs without it" >&2
		echo "$engine: could not be fetched" >>"$report/engines.txt"
	fi
done
if [ -z "$ready" ]; then
	echo "dashboard-audit: no browser could be fetched; nothing ran" >&2
	exit 2
fi

echo "dashboard-audit: starting the fixture"
fixture_cmd=(go test -trimpath -count=1 -timeout 40m -run '^TestServeAuditFixture$' ./internal/surface/dashboard/)
if [ "${CI:-}" = "true" ]; then
	ABCD_DASHBOARD_AUDIT_DIR="$work/fixture" "${fixture_cmd[@]}" >"$report/fixture.log" 2>&1 &
else
	ABCD_DASHBOARD_AUDIT_DIR="$work/fixture" "$root/scripts/abcd.sh" implement load --wait --narrow --timeout 2h -- "${fixture_cmd[@]}" >"$report/fixture.log" 2>&1 &
fi
fixture_pid=$!
while [ ! -s "$work/fixture/addr" ]; do
	if ! kill -0 "$fixture_pid" 2>/dev/null; then
		echo "dashboard-audit: the fixture ended before it served (see fixture.log)" >&2
		exit 1
	fi
	sleep 1
done
base="$(head -n 1 "$work/fixture/addr")"

status=0
NODE_PATH="$work/node/node_modules" node internal/surface/dashboard/audit/audit.js "$base" "$report" "$ready" || status=$?

shown="$report"
# shellcheck disable=SC2088
case $report in "${HOME:-/nonexistent}"/*) shown="~/${report#"$HOME"/}" ;; esac
echo "dashboard-audit: report in $shown"
exit "$status"
