#!/usr/bin/env bash
# The dashboard's browser audit, run locally (spc-2610040741034208 D27):
# `make dashboard-audit` calls this. It gates nothing: neither `make precheck`
# nor `make preflight` runs it, and no CI job a merge waits on does.
#
# It fetches the Playwright that .github/workflows/site-screenshots.yml pins
# (adr-47's one sanctioned Node dependency): its two packages, as tarballs
# from the public npm registry over HTTPS, each checked against the integrity
# recorded below for that version, then unpacked into a fresh private folder
# under ~/.abcd.noindex/dashboard-audit/, outside the repository, and removed
# when the script leaves. No install step runs, so no package script runs,
# and the audit loads Playwright from that folder by path. Playwright then fetches the
# Chromium and WebKit builds that version names into its own browser cache.
# Nothing is written into the checkout and no node manifest is committed.
#
# It starts the audit's fixture (TestServeAuditFixture, which serves the board
# on the loopback address through the dashboard's own handler and listens in
# a test file alone), runs internal/surface/dashboard/audit/audit.js against
# it, and writes the report to the main checkout's local tier,
# .abcd/.work.local/logs/dashboard-audit/<UTC stamp>/, which is never
# committed. On a development machine, if WebKit cannot be fetched (offline,
# say), the audit runs in Chromium alone and the report says so.
#
# On a development machine the fixture's test run waits at abcd's load gate
# like every other test run. On a GitHub Actions runner (GITHUB_ACTIONS=true,
# which the runner sets, unlike a CI variable any shell may carry) the runner
# is the job's own: the test runs directly, Playwright installs the browsers'
# system libraries, and the run fails if any engine asked for did not run.
# The fixture stops when this script leaves, by a file it watches, and by
# itself after thirty minutes.
#
# Usage: scripts/dashboard-audit.sh [engine,engine]   (default chromium,webkit)
set -euo pipefail

src="${BASH_SOURCE[0]}"
root="$(CDPATH='' cd -P -- "$(dirname -- "$src")/.." && pwd)"
cd "$root"

for tool in node curl go git tar openssl; do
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

# The integrity of the two packages at the version the values were recorded
# for (the registry's dist.integrity, sha512). When the workflow's pin moves,
# record the new version's values here in the same change.
integrity_for="1.62.1"
integrity_playwright="sha512-0M+L3LAD8/nm554LOla9Ayx0j0tmFZ0FBcoQ7F1VuVHpM/XpiC8RcDzBQB8W5+hA8L22THxELzeF+2WcUzvcLg=="
integrity_playwright_core="sha512-wPYSwEBJY9GHraISXqyqtx0na0LpO3XEX7jNDhntbex7tzUS7kLnZsOlFruFJB4Hi/rhDMjXGqHewDZ68nYZVw=="
if [ "$version" != "$integrity_for" ]; then
	echo "dashboard-audit: the workflow pins playwright $version, and this script holds integrity values for $integrity_for; record the new version's values here; nothing ran" >&2
	exit 2
fi

on_runner=false
if [ "${GITHUB_ACTIONS:-}" = "true" ]; then
	on_runner=true
fi

# The report goes to the main checkout's local tier, also from a worktree.
common="$(git rev-parse --path-format=absolute --git-common-dir)"
main="$(dirname -- "$common")"
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
report="$main/.abcd/.work.local/logs/dashboard-audit/$stamp"
mkdir -p "$report"

# The work folder: made fresh for each run, readable by the person alone,
# under ~/.abcd.noindex/dashboard-audit. Each of those two folders, before
# anything is made beneath it, is this account's own, no link, and writable
# by no other account, or it is made so here; otherwise nothing runs.
home="${HOME:-}"
case $home in
/*) ;;
*)
	echo "dashboard-audit: HOME is not an absolute path; nothing ran" >&2
	exit 2
	;;
esac
store="$home/.abcd.noindex"
runs="$store/dashboard-audit"
for dir in "$store" "$runs"; do
	if [ ! -e "$dir" ] && [ ! -L "$dir" ]; then
		mkdir -m 700 "$dir"
	fi
	if [ -L "$dir" ] || [ ! -d "$dir" ] || [ ! -O "$dir" ] || [ -n "$(find "$dir" -maxdepth 0 \( -perm -020 -o -perm -002 \) -print)" ]; then
		echo "dashboard-audit: $dir is not a folder of this account's own that no other account can write; nothing ran" >&2
		exit 2
	fi
done
chmod 700 "$runs"
work="$(mktemp -d "$runs/run.XXXXXX")"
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
	"$runs"/run.*) rm -rf -- "$work" ;;
	esac
}
trap finish EXIT

echo "dashboard-audit: fetching playwright@$version into a private work folder"
mkdir -p "$work/tgz" "$work/node/node_modules/playwright" "$work/node/node_modules/playwright-core"
for name in playwright playwright-core; do
	case $name in
	playwright) want="$integrity_playwright" ;;
	playwright-core) want="$integrity_playwright_core" ;;
	esac
	tgz="$work/tgz/$name-$version.tgz"
	curl --fail --silent --show-error --location --proto =https --output "$tgz" "https://registry.npmjs.org/$name/-/$name-$version.tgz"
	got="sha512-$(openssl dgst -sha512 -binary "$tgz" | openssl base64 -A)"
	if [ "$got" != "$want" ]; then
		echo "dashboard-audit: $name-$version.tgz does not match the integrity recorded for it; nothing ran" >&2
		exit 1
	fi
	tar -xzf "$tgz" -C "$work/node/node_modules/$name" --strip-components=1
done
# Playwright's own command line, run by node by name.
pwcli="$work/node/node_modules/playwright/cli.js"

engines="${1:-chromium,webkit}"
# A runner installs the browsers' system libraries too; a development
# machine is left as it is.
deps=()
if [ "$on_runner" = "true" ]; then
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
if [ "$on_runner" = "true" ]; then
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
ABCD_AUDIT_MODULES="$work/node/node_modules" node internal/surface/dashboard/audit/audit.js "$base" "$report" "$ready" || status=$?

# On a runner every engine asked for must have run: one that could not be
# fetched or could not start fails the run there, which gates nothing.
if [ "$on_runner" = "true" ] && [ "$status" -eq 0 ]; then
	if [ "$ready" != "$engines" ] || grep -q '"skipped"' "$report/report.json"; then
		echo "dashboard-audit: not every engine asked for ($engines) ran on this runner; see engines.txt and report.json" >&2
		status=1
	fi
fi

shown="$report"
# shellcheck disable=SC2088
case $report in "${HOME:-/nonexistent}"/*) shown="~/${report#"$HOME"/}" ;; esac
echo "dashboard-audit: report in $shown"
exit "$status"
