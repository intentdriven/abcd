BINARY := abcd
BINDIR := bin
TARGETS := darwin/arm64 darwin/amd64 linux/arm64 linux/amd64
# Version stamped into `abcd --version`. Defaults to the in-source "dev" value; the
# release build passes the git tag (VERSION=vX.Y.Z). SemVer, v-prefixed.
VERSION ?=
# -s -w strips the symbol table and DWARF debug info; -X stamps the version.
# -trimpath (in the build recipe) rewrites absolute source paths to module paths
# so no local filesystem path is embedded — a smaller, path-clean binary suitable
# for public distribution.
LDFLAGS := -s -w$(if $(VERSION), -X github.com/intentdriven/abcd/internal/core.Version=$(VERSION),)

# The Go toolchain version go.mod declares, read from the declaration rather
# than spelled here: a second spelling is a second thing to bump, and the one
# that falls behind is the one nothing runs. Drives the format gate and every
# Go step `preflight` makes, below.
GO_TOOLCHAIN_VERSION := $(shell sed -n 's/^go \([0-9][0-9.]*\)$$/\1/p' go.mod)

# Every Go step a target here makes builds under -trimpath. Without it go puts a
# package's directory in its compile key, so each worktree adds its own compiled
# copy of every package to the build cache; with it a second checkout's build of
# ./cmd/abcd added 1.9 MiB rather than 170.5 MiB. It goes through the environment,
# not onto each recipe line, for two reasons: it reaches the go a script or a test
# starts (the evals' build of abcd, the outbound checker), and it leaves every
# command line alone, since the load gate reads waiters and race runs from their
# argv and the tests hold the stages' lines to CI's. A flag in the person's own
# environment stays; one set only with `go env -w` is not read here, as CI has none.
# CI sets the same in its workflow env (TestCIBuildsUnderTrimpath), and its smoke
# and cold-reading jobs run these targets, so preflight judges the form CI runs. No
# code may read its own source path, which -trimpath breaks (sourcepath_test.go).
export GOFLAGS := $(strip $(filter-out -trimpath,$(GOFLAGS)) -trimpath)

# Every go test the load gate or the preflight's stages start here runs with
# this path, which nobody can make, as HOME, so a test that has set no home of
# its own finds none; the gate and the stages themselves keep the real one
# (internal/core/implement, TestEnv). scripts/abcd.sh sets the same.
export ABCD_TEST_HOME := /a-test-must-set-its-own-HOME

# This repository asks the load gate to start its commands, the whole preflight
# among them, under a write refusal for the person's listed settings files and
# folders (internal/core/writewall; macOS only, nothing is protected elsewhere).
# scripts/abcd.sh asks the same. The preflight proves it from inside its stages
# (cmd/write-proof). The person's protect.off turns it off, with a receipt that
# says so; `make preflight UNPROTECTED=1` turns it off for one run's stages and
# wall tests, not for the audit runs beside its wait, and mints no receipt. A
# full preflight started inside a sandbox the gate did not start,
# whatever that sandbox refuses, fails at the real-wall tests below, since none
# starts inside it; UNPROTECTED=1 and protect.off do not require those tests to
# start one, so such a run goes on. So start `make preflight` outside one.
# `implement load --wait -- make preflight` is outside one: that gate puts
# nothing around a target that hands a gate --before-the-wall. A shell or
# another program named in its place is wrapped, the preflight inside it too.
export ABCD_PROTECT_RUNS := 1
# Where the proof leaves its record for the receipt: one file per run, named
# after the run's clock, so two runs never speak for each other.
PROTECTION_RECORDS := .abcd/.work.local/preflight-protection
# The tests against the real wall have a target of their own,
# preflight-wall-tests, which the load gate runs before it puts the stages under
# the wall. Each starts a sandbox, and macOS starts none inside another, so in
# the stages they can only skip. Keep them ahead of the wall and in the turn the
# run already holds, not behind a second wait. ABCD_REQUIRE_REAL_WALL=1 makes a
# test that cannot start the wall fail instead of skipping, so that a run meant
# to be protected does not pass with the wall untried. It is left unset where
# ABCD_PROTECT_SKIPPED says the person left the run unprotected.
ifeq ($(shell uname -s),Darwin)
REAL_WALL_TESTS = ABCD_REQUIRE_REAL_WALL=$$(test -n "$$ABCD_PROTECT_SKIPPED" || echo 1) go test -count=1 -timeout 5m -run '^TestRealWall' ./internal/core/writewall ./internal/surface/cli
else
REAL_WALL_TESTS = @:
endif

.PHONY: build test vet clean preflight preflight-stages preflight-write-proof preflight-wall-tests real-wall-tests preflight-records precheck precheck-gates load-check lint-reviews lint-issues record-lint issue-drift docs-lint site-render smoke fence \
	evals-cold-reading check-attribution secrets-check vulncheck scaffold-sync scaffold-sync-check asking-sync asking-sync-check command-facts-sync command-facts-sync-check refusal-codes-sync refusal-codes-sync-check fmt fmt-check

# Cross-compile every supported target to bin/abcd-<goos>-<arch>.
# Pass VERSION=vX.Y.Z to stamp the version (release builds); omit for a dev build.
# CGO_ENABLED=0: all four programs are built alike on any machine and need no C library.
build:
	@mkdir -p $(BINDIR)
	@for target in $(TARGETS); do \
		goos=$${target%/*}; goarch=$${target#*/}; \
		out=$(BINDIR)/$(BINARY)-$$goos-$$goarch; \
		echo "building $$out"; \
		CGO_ENABLED=0 GOOS=$$goos GOARCH=$$goarch go build -trimpath -ldflags "$(LDFLAGS)" -o $$out ./cmd/abcd || exit 1; \
	done

test:
	go test ./...

# Every eval in evals/: the self-discovering smoke harness (build the binary, walk
# the Cobra tree, run every command's --help + the read-only verbs) and the
# cold-reading evals below. Behind the `smoke` build tag so they stay out of the
# unit-test lane; run explicitly here, under `make preflight`, in CI's smoke job,
# and in the release verify gate.
# The eval lanes' budget (iss-2610241228178135): with no -timeout, go test kills
# the evals package at ten minutes, which a loaded development machine reached
# with no test hung. Each workflow step that runs an eval lane sets its own,
# below its job's timeout-minutes, so a hang there still dumps goroutines
# (internal/core/lint/evallanebudget_test.go holds both).
EVAL_TIMEOUT ?= 20m
ifeq ($(strip $(EVAL_TIMEOUT)),)
override EVAL_TIMEOUT := 20m
endif

# PRECHECK_GATE is empty here, so CI's eval jobs, a plain `make smoke` and
# preflight's stages, which run inside the turn the load gate gave the whole run,
# run each lane as written. make precheck and the records-only preflight fill it
# (below, beside the precheck rule), so there the lane waits at the load gate's
# narrow admission as one go test of one package (iss-2612131723222298). It is
# set here, never taken from the environment, so an inherited value cannot
# become a recipe's command (TestTheEvalLanesTakeNoPrefixFromTheEnvironment).
PRECHECK_GATE :=

smoke:
	$(PRECHECK_GATE) go test -tags smoke -count=1 -timeout $(EVAL_TIMEOUT) ./evals

# The fenced lane (spc-2610161751056096): the tests tagged `fence` run the
# sandbox runtime that is installed, with a stand-in home and throwaway folders.
# Where abcd's own check of it fails (none installed, or a run that is fenced
# already, as a protected preflight's stages are) the lane says it was skipped
# and why, and passes; -v is what shows that line. A whole preflight runs it
# before its protection goes up (preflight-wall-tests). ABCD_FENCE_REQUIRE=1 makes a
# skip a failure, for the machine whose job is to run the lane.
fence:
	$(PRECHECK_GATE) go test -tags fence -count=1 -timeout $(EVAL_TIMEOUT) -v ./internal/core/fence/srt

# The cold-reading evals alone (evals/coldreading_*_test.go): the read-block eval
# that falsifies the assembler's blindfold by planting sentinel warm content in a
# fixture repository state and asserting its absence from what the assembler
# passes.
#
# Both this target and `smoke` are `preflight` prerequisites, so the push gate
# sees what CI sees for the eval lanes rather than trusting a job that cannot
# block a merge (iss-2608311632382737).
#
# It has its own target, and CI its own always-run job, because the diff
# classifier stands the `smoke` job down on a change confined to docs/,
# .abcd/development/, .abcd/work/ and the root prose files — and those are
# precisely the paths these evals read. A record-only change is the diff MOST
# able to introduce warm content into material the assembler includes, so
# standing the eval down there is anti-correlated with the risk, and a stood-down
# job still reports its check context green. The same reasoning is why the merge
# queue runs every Linux test before a change lands, whatever it touches: the
# tests read the live tree under the allowlist.
#
# The selection is a BUILD TAG, not a list of test names: every file carrying
# `//go:build smoke || coldreading` runs here and under `make smoke` both, so a
# second cold-reading eval joins the lane by carrying that constraint, with no
# edit to this target or to the workflow.
evals-cold-reading:
	$(PRECHECK_GATE) go test -tags coldreading -count=1 -timeout $(EVAL_TIMEOUT) ./evals

# Format gate, resolved through the toolchain go.mod declares
# (iss-2609081953452204). Not `gofmt` off PATH: gofmt's rules move between
# releases — go 1.27 re-indents a multi-value return whose operands are
# composite literals, which this tree contains at internal/core/ahoy/remote.go —
# so on a machine newer than the declaration a bare `gofmt -l .` names a file
# that CI's pinned gofmt calls correctly formatted. The developer reformats what
# the gate names and pushes a file CI then rejects in the other direction, and
# neither direction is visible in the output, which names a file and never says
# which toolchain judged it.
#
# scripts/pinned-toolchain.sh is the one resolver: `GOTOOLCHAIN=go<version> go
# env GOROOT` fetches and caches the declared toolchain if the machine lacks it,
# then reports where it landed, and the gofmt under that GOROOT is the one CI
# runs. `fmt` applies the same binary, so the remedy and the diagnosis can never
# disagree, and `preflight` exports the same GOTOOLCHAIN to every Go step it
# makes (see below), the load gate's `go run` first on the full rule, and runs
# this gate first of the gates among its stages, after the load check and the
# write proof (preflight-write-proof).
#
# It REFUSES rather than falling back when the toolchain cannot be resolved
# (offline, or the fetch declined). A fallback would print a filename judged by
# the wrong gofmt, which is precisely the false green this target removes — the
# skew is named in the refusal instead
# (.abcd/development/principles/loud-staging.md).
define pinned_gofmt
	@set -eu; \
	version='$(GO_TOOLCHAIN_VERSION)'; \
	goroot="$$(scripts/pinned-toolchain.sh "$$version")" || exit 2; \
	case '$(1)' in \
	check) \
		unformatted="$$("$$goroot/bin/gofmt" -l .)"; \
		if [ -n "$$unformatted" ]; then \
			echo "gofmt: these files are not formatted (run \`make fmt\`):" >&2; \
			echo "$$unformatted" >&2; \
			exit 1; \
		fi; \
		echo "fmt-check: the tree is formatted under go$$version's gofmt"; \
		;; \
	write) \
		"$$goroot/bin/gofmt" -l -w .; \
		;; \
	esac
endef

# The gate: name every file the declared toolchain's gofmt would rewrite, and
# exit non-zero if there is one. This is CI's `Format (gofmt)` step — the
# workflow invokes this target rather than restating the command, so the
# developer's gate and CI's gate are one thing
# (.abcd/development/principles/one-canonical-primitive.md).
fmt-check:
	$(call pinned_gofmt,check)

# The remedy: rewrite them, with the same binary the gate judged them by.
fmt:
	$(call pinned_gofmt,write)

vet:
	go vet ./...

# Deterministic gate for the .abcd/work/reviews/ charter (RD001-RD004) — a
# stopgap until these codes land in internal/core/lint. Needs full git history
# (RD002 is append-only over committed history): on a shallow checkout the
# script refuses (exit 2) rather than pass vacuously with nothing covered. The
# cases run first, as in lint-issues: a gate nobody has watched fail is an
# enforcement claim with no evidence behind it.
lint-reviews:
	@bash scripts/check-reviews-cases.sh
	@bash scripts/check-reviews.sh

# AI-attribution gate (AGENTS.md § Attribution), the commit half: the author and
# committer identity and the trailers of every commit on this branch that
# origin/main does not hold, judged as CI's attribution workflow judges them. A
# preflight prerequisite (iss-2608210738363966): a commit CI refuses here was
# otherwise found only after the push, and a pushed commit is repaired only on a
# new branch, because a force push is refused. The pull-request BODY half runs
# only in CI, where the body exists. The cases run first, as in lint-issues. The
# outbound checker is built once from this checkout and handed to the script
# (ABCD_OUTBOUND_BIN), so a branch of many commits pays one build, not one
# `go run` per commit.
check-attribution:
	@bash scripts/check-attribution-cases.sh
	@tmp=$$(mktemp -d) && trap 'rm -rf "$$tmp"' EXIT && \
		go build -o "$$tmp/abcd" ./cmd/abcd && \
		ABCD_OUTBOUND_BIN="$$tmp/abcd" bash scripts/check-attribution.sh commits origin/main HEAD

# The two scans CI runs on every pull request (iss-2610261151381604), as
# preflight prerequisites so a finding stops the run before its build and test
# stages: gitleaks over the branch's own commits (origin's default
# branch..HEAD) and govulncheck over the module, each at the version ci.yml pins,
# read from ci.yml. A gitleaks on PATH at another version, or none, is replaced
# by CI's release, sha256-checked against scripts/gitleaks-checksums.txt, and
# the scan refuses when that cannot be fetched or verified
# (iss-2611081341084748). govulncheck is built at CI's version and run as its
# own binary, not through go run, which reports a finding's exit 3 as exit 1
# (iss-2611110905076301). A govulncheck with no network for its database, or
# none to build, is skipped loudly, never passed in silence, and CI's scan still
# runs; one whose build fails its checksum verification refuses. A govulncheck
# finding on a branch that changes neither go.mod nor go.sum, when the fork point's own tree reports
# every vulnerability it names, was not brought in by the branch
# (iss-2610261151481013, iss-2610262259078996), and govulncheck is not a
# required check, so it warns and does not stop the run; any other finding
# stops it, and so does a gitleaks that runs and cannot scan. The comparison is
# by id, so a branch newly reaching an id the fork point reaches is warned of.
secrets-check:
	@bash scripts/preflight-scans.sh secrets

vulncheck:
	@bash scripts/preflight-scans.sh vulncheck

# Deterministic drift gate for the .abcd/development design record (first slice
# of internal/core/lint). Blocking: any record drift (stale tool names, dropped
# concepts, lifecycle or reference breakage) fails preflight and CI.
#
# `-agent-diff` arms agent_contract's unbumped-edit check — a changed agent
# prompt must bump its prompt_version and add its prompt-version log entry —
# over the branch's own changes, the merge-base range `origin/main...HEAD`. CI's
# step passes the same three-dot range from its base commit. Unarmed, the check
# is a no-op, and a prompt edit passed three green preflights to be refused in
# the merge queue (iss-2609021152026246). Like lint-issues, it needs
# origin/main.
record-lint:
	@go run ./cmd/record-lint -agent-diff origin/main...HEAD

# Promote-join drift gate (itd-4 AC3). Blocking: an intent naming a record in
# `related_issues` that does not name it back, a dangling id on either side, a
# shipped intent whose issue never reached resolved/, or a retired
# `promoted_to` / `promoted_from` key fails preflight and CI. `--strict` is what
# turns the verb's warning into exit 1; the receipt lands in the local tier.
issue-drift:
	@go run ./cmd/abcd intent audit --issue-drift --strict

# Deterministic issue-resolution gate (iss-2608241347321757). RS001: a
# `Resolves: iss-N` trailer must be accompanied by that record entering a terminal
# folder (resolved/ or wontfix/) in the same change, so resolution lands INSIDE
# the fix and no post-merge step
# exists to forget. RS002/RS003: a resolved_by.commit sha must name a commit
# that is actually reachable — `--commit` checks it against HEAD, and the repo
# allows squash and rebase merges, either of which rewrites a cited branch sha
# out of existence. RS005: a `Delivers: itd-N` trailer must be accompanied by
# that intent entering intents/shipped/ in the same change — the intent-store
# twin of RS001 (itd-2609111003026787). RS007: a record closed at the merge base
# must not come back open unless the range reopens it on purpose.
# The cases run first: a gate nobody has watched fail is an
# enforcement claim with no evidence behind it. Needs full git history, like
# lint-reviews: on a shallow checkout the scripts refuse (exit 2) rather than
# report unfetched commits as ledger violations.
lint-issues:
	@bash scripts/check-issue-resolution-cases.sh
	@bash scripts/check-issue-resolution.sh ledger HEAD
	@bash scripts/check-issue-resolution.sh commits origin/main HEAD

# Deterministic docs-currency gate (itd-60): the same internal/core/lint engine,
# driven over docs/ and the repo root via the transport-agnostic `abcd lint docs`
# verb. Blocking: change-narration in a doc body, a broken relative link, a
# persona the roster does not hold, or a stray root markdown file fails
# preflight and CI. The link check also walks every other committed markdown
# file record-lint does not — the root prose, the agent prompts, the plugin
# command pages and the READMEs — through links_resolve's extra_roots in
# .abcd/docs-lint.json (iss-46).
docs-lint:
	@go run ./cmd/abcd lint docs

# Site-render gate (iss-2608241845109280). The site renders the RECORD as well as
# docs/ — 852 records at the 0.6.4 cut — and the renderer supports a fixed
# markdown subset, refusing anything it would otherwise pass through unrendered.
# So a record is a site input, and a malformed one breaks the render. Nothing
# caught that before this target existed: the other lint gates read records but
# never render them, and site-screenshots.yml is path-filtered to the generator
# and docs/, so a records-only pull request changed the rendered page and
# triggered no audit. It reached a release, where `release.yml`'s site job failed
# AFTER the binaries had published.
#
# Builds into a throwaway directory, then runs `lint site` over it before
# discarding it. Build alone answers "does it render"; the publish gates
# (provenance, hero, banned-tokens, snippets, baseline, mobile, figure-labels,
# base-path, link-targets) are what release.yml's post-publish site job runs, so
# a change that renders but trips a check gate would otherwise pass every
# pre-publish gate and fail only AFTER the binaries ship. `lint site` needs no
# mkdocs — it excludes docs/ from its page walk, and link-targets leaves the
# /docs/ targets of an output with no docs tree to a note — so a plain build
# output suffices; the site workflow, which does run mkdocs, judges them. Roughly ten seconds, almost all of it writing files.
#
# Each run takes a directory of its own, so a make precheck and a make preflight
# in one worktree do not remove what the other is writing
# (iss-2611061656036069), and removes it however the run ends.
site-render:
	@mkdir -p .abcd/.work.local/scratch
	@d=$$(mktemp -d .abcd/.work.local/scratch/site-render-check.XXXXXX) && trap 'rm -rf "$$d"' EXIT && \
	go run ./cmd/abcd site build --out "$$d/personal" >/dev/null && \
	go run ./cmd/abcd lint site --out "$$d/personal" >/dev/null && \
	go run ./cmd/abcd site build --project --base-path /abcd/ --out "$$d/project" >/dev/null && \
	go run ./cmd/abcd lint site --project --base-path /abcd/ --out "$$d/project" >/dev/null
	@echo "site-render: the record and docs render and pass the site gates, and the record on the project route too"

# Propagate the pinned action refs in the committed release workflows back into
# the scaffold templates they were rendered from (iss-209), and the pins in the
# committed project-site.yml back into the site template, the github-pages
# adapter and the site package's golden renders. Dependabot only ever edits the
# rendered workflow, which breaks the self-scaffold parity test and the project
# site's; this is the one-way fix — re-rendering the template over the workflow
# would revert the bump instead.
#
# Nothing in CI calls either target. The drift is GATED by `go test`
# (TestSelfScaffoldParity, TestAbcdsRecordIsOnTheProjectRouteSetupWrites and
# TestSyncRepoPinsIsCleanToday, all under
# preflight), which is what fails a bump that only landed on the workflow;
# these are the human's read-only look at it and the one-command fix.
scaffold-sync:
	@go run ./cmd/scaffold-sync

scaffold-sync-check:
	@go run ./cmd/scaffold-sync -check

# Write the asking rules (internal/core/question: asking.go, limits.go) into the
# generated blocks of commands/intent.md (spc-2610030944505997) and of
# agents/question-drafter.md, which also carries the row count. Nothing in CI
# calls either target: the drift is GATED by `go test`
# (TestIntentPageAskingBlockIsGenerated and TestDrafterBlockIsGenerated, under
# preflight); these are the read-only look at it and the one-command fix.
asking-sync:
	@go run ./cmd/asking-sync

asking-sync-check:
	@go run ./cmd/asking-sync -check

# Write the command facts (cli.CommandFacts, read from the command tree) into
# their derived copies (spc-2610301431075964 step 3): one JSON file per
# top-level verb under docs/reference/cli/commands/, and the ask-the-binary and
# command-facts blocks of every page under commands/. Nothing in CI calls
# either target: the drift is GATED by `go test`
# (TestCommandFactsFilesMatchTheCommittedCopies and
# TestCommandPageBlocksMatchTheCommittedPages in internal/surface/cli, under
# precheck and preflight); these are the read-only look at it and the
# one-command fix.
command-facts-sync:
	@go run ./cmd/command-facts-sync

command-facts-sync-check:
	@go run ./cmd/command-facts-sync -check

# Write the ledger of refusal codes (internal/core/refusal) into
# .abcd/development/release/refusal-codes.json (spc-2610301431108175 step 1),
# which the release guard reads at the last tag. Nothing in CI calls either
# target: the drift is GATED by `go test` (TestCommittedLedgerMatchesTheRegistry
# in internal/core/refusal); these are the read-only look at it and the
# one-command fix.
refusal-codes-sync:
	@go run ./cmd/refusal-codes-sync

refusal-codes-sync-check:
	@go run ./cmd/refusal-codes-sync -check

# The run's clock (iss-2611190439574731): named first, as make preflight starts
# and before the records-only classifier below, so the run's time counts from
# here. Either rule's last lines give each stage's time and the whole run's
# checked time beside the reuse counts, with every wait for a turn left out
# (scripts/preflight-receipt.sh, clock and clock_report).
ifneq ($(filter preflight,$(MAKECMDGOALS)),)
PREFLIGHT_CLOCK := $(shell scripts/preflight-receipt.sh clock new)
endif

# A records-only change (iss-2610251555094324) takes a shorter preflight: when
# every path HEAD changes against the merge base with origin's default branch
# lies in .abcd/development/ or .abcd/work/, no test names one of them (by its
# path, its file name or its record id), and the
# tree matches HEAD, scripts/records-only.sh says so and the second preflight
# rule below runs in place of the first. It runs the same gates, build and vet,
# then precheck's test lines in place of the unit and race stages, and says so
# before its tests and in the receipt it mints. Anything else, a failed check included,
# is the full rule. The verdict is read while this Makefile is parsed, as the
# starting state is, and only yes or nothing reaches make: the reason can name a
# changed path, so it is printed by the script itself, never placed in a recipe
# line. The records rule's first step and its mint each run the classifier
# again, so a verdict that no longer holds fails the run rather than skipping
# its tests. `make preflight PREFLIGHT_RECORDS_ONLY=` takes the full rule
# whatever the change. TestPreflightRecordsRuleRunsPrechecksTests holds the
# gates of what the second rule runs (preflight-records) to every gate the full
# run runs (preflight-stages's) and its test lines to precheck's. The records
# rule waits at no whole-run gate and holds no whole run's place: its test
# lines, precheck's, and its eval lanes wait at the narrow gate, as precheck's
# do.
ifneq ($(filter preflight,$(MAKECMDGOALS)),)
PREFLIGHT_RECORDS_ONLY := $(if $(PREFLIGHT_FRESH),,$(shell scripts/records-only.sh >/dev/null 2>&1 && echo yes))
endif

ifneq ($(PREFLIGHT_RECORDS_ONLY),yes)
# Pre-push gate (run before a push, never by it: .githooks/pre-push checks the
# receipt the last step mints, below). It runs precheck's audit tests through
# the narrow gate beside its wait (below), waits at the load gate as one whole
# run, then runs its stages (preflight-stages): the load check first (a
# warning, never a failure: load-check), then the write proof
# (preflight-write-proof), then the format gate (fmt-check), the
# six lint gates
# (lint-reviews, lint-issues, record-lint, issue-drift,
# docs-lint, and check-attribution over the branch's commits), the two scans
# CI runs on every pull request (secrets-check and vulncheck), the
# site-render gate, both tagged eval lanes (smoke, evals-cold-reading) and the
# fenced lane (fence) as prerequisites, then build, vet, test,
# and race-enabled internal tests natively — every Go step on the toolchain
# go.mod declares, which is the one CI's ubuntu-suite job runs those same four Go
# steps and its format gate on. Host-native `go build` (not the
# cross-compiling build target) because it mirrors CI.
#
# The unit stage runs what the race stage cannot assert, the same two plain
# passes as CI's ubuntu-suite job (iss-2610171803053186): the packages outside
# internal/, and by name the tests that assert only without the race detector.
# The race stage runs every other test under internal/, so a plain rerun of them
# was about nine minutes of a preflight for a verdict CI does not hold a change
# to. TestPreflightUnitStageRunsWhatCIPlainPassRuns holds the two passes to CI's.
#
# The eval lanes are prerequisites because the untagged `go test ./...` step
# below cannot reach them: every eval file carries a build tag, so a defect in
# the read-block eval — the only component capable of falsifying the assembler's
# firewall — used to pass every local gate and surface only in CI, if at all
# (iss-2608311632382737). That was not hypothetical: a path-elision defect in
# the amnesia eval's own guard was unsatisfiable wherever the process temp
# directory is the Linux one, so it landed green here and was found by an
# adversarial review rather than by a gate.
#
# Both lanes are named even though `smoke` compiles a superset of
# `evals-cold-reading`'s files: they are separate tag sets, so a cold-reading
# file reaching for a smoke-only helper compiles under one and not the other,
# which is the split CI's two jobs cover. Under a minute each in CI, and
# several on a loaded machine, hence EVAL_TIMEOUT above.
#
# A preflight waits for its turn as one whole run (itd-2610262127138979,
# iss-2610241537197997): `preflight` runs the load gate's command form (`abcd
# implement load --wait -- make preflight-stages`), so a queued preflight does
# no lint, eval, build or vet work and no test work but its narrow audit runs
# (below), and the waiter is the
# parent of the whole run, its turn held until the run ends. Its prerequisites
# ran before the old gate, which stood only before the test stages, so thirty
# queued runs once kept a 10-core machine overloaded while they waited, and a
# gate inside the run waited out its two hours behind a run queued meanwhile.
# The gate stays shut while the load is at the wait limit, another go test
# -race run is live, another make preflight is running, or another waiter is
# queued ahead or running its command, under any account: it reads all of that
# from the process table, which shows every account's processes, never from a
# file another account could write. Once clear it waits 15 to 60 seconds and
# checks again, so two preflights in one quiet minute do not start together; a
# preflight whose own gate is waiting takes that waiter's place in the queue.
# It gives up after twelve hours, failing the preflight and naming what it
# still waited on, and on a CI runner it opens at once. Wrapping `make
# preflight` in the command form as well is harmless: the inner waiter is part
# of the outer one's turn and opens at once, and the outer one puts no write
# protection around it (above). How many preflights may run at
# once is the person's own machine setting, never the checkout's:
# load.preflights in ~/.abcd.noindex/config.json, or ABCD_LOAD_PREFLIGHTS in
# the environment for a trial, one by default and four at most
# (iss-2610161639025702, iss-2610282016250805), read again at every look of the
# wait, so a change reaches the runs already queued. The race stage waits at
# its own gate (`--race-gate`, spelt without --wait so an older abcd never
# reads a preflight there as queued at its first gate). At one, the race gate
# opens at once once the disk check passes. Above one, the first gate admits a
# preflight while fewer than that many others are running (one queued at its
# race gate runs nothing and takes no
# slot), a live race run does not shut it by itself, and a waiter queued ahead
# still does; and the race gate is shut while another go test
# -race run or race waiter ahead is live, the load is at the limit or the race
# gate's own hold is in force. That keeps race stages apart among checkouts
# that have this gate: one at a time within an account (or as many as the
# person's own load.race_runs allows, two at most), and one at a time across
# accounts all but a narrow window (a race waiter gone before its race run shows, or,
# after a pid wrap, two waiters whose start and pid disagree: one running abcd
# v0.15.1, or two of the start order whose whole-second ages read a tie
# differently or the later of which stopped counting the earlier past its
# five-minute cap). An older checkout's
# race stage is ungated, so set more than 1 only once none runs a preflight. Each test
# stage then takes a go test -p derived from the online cores and the load as
# the stage starts, at most the cores divided by the setting
# (cmd/test-parallelism), so one run cannot saturate the machine.
# The unit stage takes the race stage's 40-minute package budget, not go
# test's 10m default: internal/core/implement/loop ran about ten minutes alone
# on a loaded development machine (2026-10-17) and timed out at 10m with no
# test hung, and on 2026-10-25 claim, implement/loop and surface/cli each
# outran 20 minutes on a 10-core Mac at a load of 5 to 7, with no test hung
# (iss-2610250007404944). Each stage doubles that budget when the one-minute
# load passes one runnable per online core as it starts
# (`cmd/test-parallelism -timeout`), since a package on a loaded machine runs
# slower in proportion, and takes no value between, since go test's cache key
# holds the timeout: three packages hit the timeout at a load of 17.8 on ten
# cores, with no test hung (iss-2610241911052191). On a CI runner it stays 40
# minutes unscaled, so make preflight's own budget never moves with CI's steps,
# which declare their own (dcn-2611062201286033).
#
# Beside that wait, precheck's audit tests run first thing
# (iss-2611232155447855): cmd/precheck-audits starts the gate's command form and,
# alongside it, precheck's three test lines (PRECHECK_AUDIT_PACKAGES in full,
# PRECHECK_AUDIT_TESTS in PRECHECK_NAMED_PACKAGES, and the audits it chooses
# everywhere else) as narrow runs of at most three packages, each through `abcd
# implement load --wait --narrow`, which admits them beside a running preflight.
# An audit test a preflight would fail after an hour's queue fails in minutes:
# the first audit run whose tests fail stops the gate's command and every other
# run, each through the process group it leads (interrupted, so go test removes
# its work directory, and killed five seconds on), and the line exits with that run's
# failure, so no receipt is minted. When the command ends first, its verdict
# decides, and the audit runs still going stop, since its unit and race stages
# run every one of their tests. The audits run beside the wait rather than ahead
# of it because a make preflight with no waiter queued beneath it is a running
# preflight to every other run's first gate: run ahead, they would hold every
# other preflight shut for as long as they took. One audit run goes at a time,
# leaving the account's other narrow places to a drive lane's short check. An
# audit run the gate refuses, at the disk floor, an unusable setting or its
# timeout, is no verdict on the tree: it says why, the rest stop, and the whole
# run decides. A run of precheck's first two lines has that line's own flags, so
# a result precheck left in go's test cache can replay; the third line's runs
# each name only their own packages' audits, so they rerun.
#
# Before all of that, cmd/merge-check fetches origin's default branch and merges
# HEAD against it with git merge-tree (iss-2612060710383977): a branch that no
# longer merges cleanly is refused in seconds, its conflicting paths named,
# rather than after an hour on a tree the queue will never take. Offline, with
# no origin/HEAD, or where git cannot compute the merge, it warns and the run
# goes on; it touches nothing the receipt reads. The records-only rule, minutes
# long, runs no merge check; abcd land checks every branch before its push.
preflight:
	@go run ./cmd/merge-check
	go run ./cmd/precheck-audits -whole '$(PRECHECK_AUDIT_PACKAGES)' -named '$(PRECHECK_NAMED_PACKAGES)' -run '$(PRECHECK_AUDIT_TESTS)' -- go run ./cmd/abcd implement load --wait --timeout 12h --preflight-state='$(PREFLIGHT_BEGAN)'$(if $(UNPROTECTED), --unprotected) --before-the-wall=preflight-wall-tests -- $(PREFLIGHT_STAGES_MAKE)
	@scripts/preflight-receipt.sh mint "$(PREFLIGHT_BEGAN)" proof "$${ABCD_PREFLIGHT_CLOCK##*/}"

# Both test stages run through cmd/check-tests (internal/testreuse,
# itd-2611011325421304), which replays what Go's test cache holds for unchanged
# inputs, reruns what is declared or found reading past that cache, and reports
# `reused N of M` for each stage, and the receipt records both counts and how the
# stage ran. A stage's reused lines run from one fixed check directory per repository
# and account, ~/.abcd.noindex/tests/<root-sha>/, whose tree the sync reads back
# against the commit, byte for byte, before the lines run and after, writing only the
# files that differ, with file times derived from file content and -trimpath keeping
# the worktree's path out of the binary. So a fresh worktree replays what another
# worktree's check of the same inputs passed.
#
# A test named on .abcd/work/always-rerun-tests.txt on origin's default branch, or
# that the classifier finds reading what the cache cannot see, reruns on every check,
# in the worktree, and the report names a found one undeclared. The hosted run, whose
# every test step passes -count=1, is the backstop. A race stage reuses race results
# only, since its binary is another build. A working tree that differs from HEAD, and
# a list that is missing, does not read or names what the tree does not hold, run in
# the worktree reusing nothing.
#
# One check at a time holds the lock, for its reused lines and no longer, so under
# load.preflights above one a second run's reused lines wait for the first's while
# each run's rerun lines run side by side. A stage that waited takes its -p and
# -timeout again from -budget, and a race stage goes back through the race gate,
# holding nothing, since the recipe's reading of both is as old as the wait.
#
# `make preflight PREFLIGHT_FRESH=1` reuses nothing, for a person who wants that: it
# takes the full rule whatever the change, a records-only one included, and the
# receipt says `tests cut`. No cut requires it: no test the hosted release run runs
# itself reuses an earlier result.
# Nothing in go test's cache key says whether a test ran under the write
# protection, so a run whose proof recorded `proven` or `partial` reads that
# record (-protection-record) and keeps its test stages' reused results apart from
# those of a run recorded otherwise: in its first such preflight those stages
# take over nothing an unprotected run passed. The record says which of the two,
# not which list applied, and the audit runs beside the wait are not kept apart.
#
# The results to be reused run under one fixed -timeout, the larger of the two the
# budget below takes, because go test's cache key holds the timeout and a result must
# not stop being reusable when the load crosses the line.
#
# make ends a variable's value at a `#`, so the clock's name is taken here with
# basename, not with the shell's `##` that a recipe line may hold.
CHECK_TESTS_FLAGS = -cached-timeout 1h20m -budget 40m$(if $(PREFLIGHT_FRESH), -fresh,) -protection-record "$${ABCD_PREFLIGHT_CLOCK:+$(PROTECTION_RECORDS)/$$(basename "$$ABCD_PREFLIGHT_CLOCK")}"

# The flags of CI's "Test (plain-only guards)" step: the -run naming the tests
# that assert only without the race detector, and the packages that hold them.
# Read from the workflow rather than spelled again, so a guard added there
# reaches preflight with no second list (TestEveryLegRunsEveryPlainOnlyGuard
# holds the workflow's list to the test files), the way preflight-scans.sh reads
# its pins. Both of the workflow's copies are held to one list, so the first
# serves. A tree whose workflow stops matching names a package that does not
# exist, so the stage fails there and names why, rather than running go test over
# no packages, which tests the working directory and passes.
PLAIN_ONLY_GUARDS = $(or $(shell sed -n "s/^ *run: go test -count=1 \(-run '^(.*)\$$' .*\)$$/\1/p" .github/workflows/ci.yml 2>/dev/null | sed -n 1p),./ci.yml-carries-no-plain-only-guards-step)

# The make the gate runs the stages with. It is named through this variable so
# the gate's line is an ordinary recipe line: make runs a line that names MAKE
# directly even under -n, -q and -t, and a dry run would then queue at the gate
# for hours. So `make -n preflight` prints the gate's line and runs nothing;
# `make -n preflight-stages` shows the stages. The cost is make's jobserver: a
# `make -j` preflight runs its stages one job at a time.
# The 12h above is internal/core/landing's preflightGateWait, which `abcd land`
# bounds a preflight by (TestGateTimeoutOutlastsTheWholeRunWait).
PREFLIGHT_STAGES_MAKE = $(MAKE) --no-print-directory preflight-stages

# The gate starts this one itself, outside the wall (--before-the-wall). The
# fenced lane runs here too: it puts up a fence of its own, which macOS does not
# allow inside the wall, so its turn in the stages can only say it was skipped.
preflight-wall-tests:
	$(REAL_WALL_TESTS)
	$(MAKE) --no-print-directory fence

# The same tests under the name the forge's macOS shard runs them by, outside
# the runner's wall: no workflow names a preflight target.
real-wall-tests: preflight-wall-tests

# The proof that the run cannot write the listed files (cmd/write-proof). It is
# the stages' first step after the load check, before any other prerequisite of
# theirs. preflight-wall-tests, outside any protection, is done by then. The
# audit runs started beside the wait, each under its own gate's protection, are
# not held to that: some may still be waiting or running. Run without a clock,
# as `make preflight-stages` typed by hand is, the proof keeps no record. That
# run on macOS has no gate around it, so the proof finds that a write gets
# through and fails. A make stopped by that failure goes no further. One told to
# keep going (-k) runs the other prerequisites all the same, smoke and
# evals-cold-reading starting tests under no gate, and one told to ignore errors
# (-i) runs the recipe too. With the person's protect.off, or on another system,
# the stages go on. Keeping going matters inside the gate as well: under
# `make -k preflight` with a failing proof, the smoke and evals-cold-reading
# prerequisites go ahead and test, under the protection just found wanting. The
# recipe of preflight-stages, its unit and race runs included, does not start,
# and the run fails with no receipt.
preflight-write-proof:
	go run ./cmd/write-proof -record "$${ABCD_PREFLIGHT_CLOCK:+$(PROTECTION_RECORDS)/$$(basename "$$ABCD_PREFLIGHT_CLOCK")}"

# preflight's stages: its gates as prerequisites, then build, vet and the two
# test stages. It is `preflight`'s command, run inside the turn the load gate
# gave the whole run, so it waits at no first gate of its own: a second waiter
# inside a held turn waited out its two hours behind a run queued meanwhile,
# each shut by the other (TestPreflightStagesHaveNoGateOfTheirOwn). Run alone it
# is ungated and mints no receipt, and on macOS it fails at the proof
# (preflight-write-proof, above, which says what make may still run then).
# UNPROTECTED=1 does not change that: only `preflight` reads it. Run `make
# preflight`, or, for these stages under protection and with no receipt,
# `scripts/abcd.sh implement load --wait -- make preflight-stages`. The variables
# exported for `preflight` alone below reach these stages through the environment
# of the make its gate starts. That command sets none of them: its Go steps run
# on whatever go is on PATH, and each of the three longest packages runs as one
# test process. This rule is the full rule's alone: the records-only rule below
# waits at no whole-run gate (its tests wait at the narrow gate) and runs
# preflight-records, whose gates TestPreflightRecordsRuleRunsPrechecksTests holds
# to these.
#
# A run whose checkout's HEAD moved, or whose tree went dirty, since it began
# can mint no receipt (scripts/preflight-receipt.sh), so it stops before its
# next stage rather than run an hour of stages for nothing
# (iss-2612050806308979): the `still` lines before the build and before the
# unit stage compare the checkout with the state `make preflight` recorded
# (ABCD_PREFLIGHT_BEGAN, exported below), and the race gate gives up on the
# same comparison at every look (--preflight-state). Where no state was
# recorded, those lines compare nothing. The race stage takes its -p from
# `test-parallelism -race`, which above one race run at a time
# (load.race_runs) divides the cores among the live race runs.
#
# The prerequisites run in the order written, the proof ahead of every one that
# runs a test. A make told to run jobs at once (-j, MAKEFLAGS) would start them
# together, so the stages' make is held to one at a time.
ifneq ($(filter preflight-stages,$(MAKECMDGOALS)),)
.NOTPARALLEL:
endif
preflight-stages: load-check preflight-write-proof fmt-check lint-reviews lint-issues record-lint issue-drift docs-lint check-attribution secrets-check vulncheck site-render smoke fence evals-cold-reading
	@scripts/preflight-receipt.sh still "$$ABCD_PREFLIGHT_BEGAN"
	go build ./...
	go vet ./...
	@scripts/preflight-receipt.sh still "$$ABCD_PREFLIGHT_BEGAN"
	p=$$(go run ./cmd/test-parallelism) && \
	t=$$(go run ./cmd/test-parallelism -timeout 40m) && \
	go run ./cmd/check-tests $(CHECK_TESTS_FLAGS) unit go test -p "$$p" -timeout "$$t" ./cmd/... && \
	go run ./cmd/check-tests $(CHECK_TESTS_FLAGS) unit go test -p "$$p" -timeout "$$t" $(PLAIN_ONLY_GUARDS)
	@scripts/preflight-receipt.sh clock mark race
	go run ./cmd/abcd implement load --race-gate --timeout 2h --preflight-state="$$ABCD_PREFLIGHT_BEGAN" && scripts/preflight-receipt.sh clock since race
	p=$$(go run ./cmd/test-parallelism -race) && \
	t=$$(go run ./cmd/test-parallelism -timeout 40m) && \
	go run ./cmd/check-tests $(CHECK_TESTS_FLAGS) race go test -race -p "$$p" -timeout "$$t" ./internal/surface/cli ./internal/core/reading ./internal/core/launch ./internal/core/lifeboat ./internal/core/lint ./internal/adapter/scanner ./internal/core/implement/loop ./internal/core/interview ./internal/core/capture ./internal/core/ahoy ./internal/core/site ./internal/...

else
# The make of preflight-records directly beneath this one is what every
# account's load gate reads from the process table to know that this run holds
# no whole-run place (iss-2612042056121798, machineload.PreflightRecordsGoal):
# the line names MAKE itself and holds nothing a shell reads, so make starts it
# with no shell between, and `make -n preflight` shows its lines.
preflight:
	$(MAKE) --no-print-directory preflight-records
	@scripts/preflight-receipt.sh mint "$(PREFLIGHT_BEGAN)" records-only
endif

# A records-only preflight's gates, build, vet and test lines: the second
# preflight rule's sub-make. Run alone it mints no receipt; run `make
# preflight`. It is declared outside the conditional above because the make
# that runs it reads this file afresh, without preflight among its goals.
preflight-records: load-check fmt-check lint-reviews lint-issues record-lint issue-drift docs-lint check-attribution secrets-check vulncheck site-render smoke fence evals-cold-reading
	@scripts/records-only.sh
	@echo "preflight: a records-only change, so the unit and race stages are skipped and precheck's tests run in their place; the merge queue runs every Linux test before it lands"
	go build ./...
	go vet ./...
	go run ./cmd/precheck-audits -gated -whole '$(PRECHECK_AUDIT_PACKAGES)' -named '$(PRECHECK_NAMED_PACKAGES)' -run '$(PRECHECK_AUDIT_TESTS)' -long '$(PRECHECK_LONG_PACKAGES)'

# The precheck (iss-2610230016523625): the pass run before queuing a preflight,
# so a test that reads the whole tree fails before the queue rather than after
# it. Its tests wait at the narrow gate, so it takes about half an hour on an
# idle machine and longer beside whole runs (dcn-2612132142279984); a drive
# lane runs precheck-gates and its own packages' narrow tests instead. It runs
# preflight's gates (all but the load check,
# which reads the machine and only warns), build and vet, the packages whose
# tests audit the record, the generated pages and the agent definitions, in full,
# and the packages whose tests read the committed record tree whole (record ids
# and slugs, the changelog derivation, intents, release pages, decisions, the
# brief's lifeboat table), the audit that every exported core function has a
# caller (internal/reachaudit), the audit that only the resolver spells the home
# folder's name (internal/abcdhome),
# the command and site packages' audit tests, chosen by name: a test in those
# two packages that reads the committed tree carries one of the PRECHECK_AUDIT_TESTS
# words in its name, which is how a new one joins without a list to keep,
# and the audit tests of every other package, chosen by what they do: cmd/precheck-audits
# picks each test that reaches the repository root, so a new one there joins with no
# word and no list (its own comment says what it cannot see). Beside them it
# runs, in every package the change since the default branch touches, the tests
# that compare against committed testdata (iss-2612052312590004), which are fast
# and which a lane's own gated run, naming only the tests it changed, misses, and
# every test of each such package whose tests take seconds (iss-2612052215167256):
# all but the two lists above and PRECHECK_LONG_PACKAGES, whose tests take
# minutes. A refusal ledger test in a package that runs in under a second lost a
# preflight after a clean precheck. The words of the pattern also hold the
# command package's audits of its own tree, which reach no file: a test reading
# the whole command tree, or named Test...AreThe..., is one the pattern must
# match, and cmd/precheck-audits's TestPrecheckRunsEveryCommandTreeAudit fails
# on one it misses. It skips
# the full unit and race stages, mints no receipt and replaces no preflight: a
# pass says only that what it ran passes. It waits in no preflight's queue, but
# every go test it runs waits at the load gate's narrow admission
# (iss-2612131723222298): its test lines are cmd/precheck-audits -gated, which
# runs them as preflight's early audits are run, narrow runs of at most three
# packages, one at a time, with the tests the change touches added; and its two
# eval lanes take PRECHECK_GATE, the same command's one-run form. The gate's wait is
# the one preflight's audits take (twelve hours), and a run it ends without go
# test's verdict, a timeout or a refusal, fails precheck naming the gate, never
# skips the line. Several prechecks at once, beside a preflight, once held the
# one-minute load at 238 on sixteen cores; the gate could only name them.
# TestPrecheckRunsNoTestOutsideTheNarrowGate holds every go test line of the
# recipe and its prerequisites to the gate.
# TestPrecheckRunsEveryPreflightGateButTheLoadCheck holds its gates to preflight's
# and TestPrecheckRunsTheAuditTests its test lines to what this says. What the
# three lines choose checks itself (iss-2611232155463657):
# cmd/precheck-audits's TestPrecheckRunsEveryAuditNamedTest refuses a test named
# TestNo... or TestEvery... whose reach touches the tree, through a program it
# starts included, that none of the three runs, unless its notAudits says what
# it does instead. make preflight runs the same three lines beside its wait.
PRECHECK_AUDIT_PACKAGES := ./internal/core/lint ./internal/core/launch/scaffold ./internal/core/mdrecord ./internal/core/issueschema ./internal/core/guard ./internal/core/glossary ./internal/core/reading ./internal/core/recordid ./internal/core/changelog ./internal/core/intent ./internal/core/release ./internal/core/releasedigest ./internal/core/decisions ./internal/core/record/match ./internal/core/lifeboat ./internal/reachaudit ./internal/abcdhome ./cmd/precheck-audits
PRECHECK_NAMED_PACKAGES := ./internal/surface/cli ./internal/core/site
PRECHECK_LONG_PACKAGES := ./internal/surface/cli ./internal/core/site ./internal/core/claim ./internal/core/implement/loop ./internal/core/reading ./internal/core/launch ./internal/core/lifeboat ./internal/core/lint ./internal/adapter/scanner ./internal/core/interview ./internal/core/capture ./internal/core/ahoy
PRECHECK_AUDIT_TESTS := Surface|Page|Brief|Parity|Reference|Snapshot|Appendix|Appendices|Paragraph|Vocabulary|Scope|Relay|Chapter|Baseline|Domain|Definitions|Committed|Docs|Identity|InstallBlock|InstallCommand|Sentence|HookEvent|SalvageEntry|FilledInInput|SeparateLogin|StartsASession|AreThe|Annotation|ClosedSet|ListSet|CommandFacts|WorkedExample|ExplainAnswersEvery|ExplainCutsNoReal|InputRegistry|JSONInputFlag|NextCommandAndRaiser|RaisedByIsWhatTheVerbsRaise|FactsCarry|ReviewAnswers|TerminalWriters|TerminalRead|TextThatSaysWhose

# precheck's gates, build and vet, which run no test (dcn-2612132002106797): the
# one list of them, so precheck depends on it rather than naming them again, and
# a drive lane, whose harness ends each command after about ten minutes, runs it
# in place of make precheck, beside its own changed packages' narrow tests.
# TestPrecheckGatesRunNoTest holds it, and its prerequisites, to no go test.
precheck-gates: fmt-check lint-reviews lint-issues record-lint issue-drift docs-lint check-attribution secrets-check vulncheck site-render
	go build ./...
	go vet ./...

precheck-gates: export GOTOOLCHAIN := go$(GO_TOOLCHAIN_VERSION)

precheck: precheck-gates smoke fence evals-cold-reading
	go run ./cmd/precheck-audits -gated -whole '$(PRECHECK_AUDIT_PACKAGES)' -named '$(PRECHECK_NAMED_PACKAGES)' -run '$(PRECHECK_AUDIT_TESTS)' -long '$(PRECHECK_LONG_PACKAGES)'

precheck: export GOTOOLCHAIN := go$(GO_TOOLCHAIN_VERSION)

# The eval lanes' gate (PRECHECK_GATE, above smoke) for precheck and for the
# records-only preflight's preflight-records, which runs precheck's lines. A target's variable reaches
# its prerequisites and not the make the full preflight rule's gate starts, which
# reads the Makefile afresh, so the full rule's eval lanes, inside its turn, are
# left as written.
precheck preflight preflight-records: PRECHECK_GATE = go run ./cmd/precheck-audits -gated --

# One sequence token for every gated command of one run of either target, drawn
# once (simply expanded) and exported, so the eval lanes' runs and the audit lines
# stand aside for overdue whole runs for five minutes in all, not five per command
# (dcn-2612132002106797). A draw that prints nothing exports an empty value,
# which cmd/precheck-audits refuses before any run.
# TestPrecheckDrawsOneSequenceForAllItsGatedRuns holds it.
precheck preflight: export ABCD_PRECHECK_SEQUENCE := $(shell od -An -N8 -tx1 /dev/urandom | tr -d ' \n')

# The push receipt (iss-2608290810036869, iss-2608210738378295). The pre-push hook
# never runs this target: git opens a push's connection before it runs the hook,
# and a preflight inside it held that connection open until the transport's idle
# timeout closed it. So the gate runs first, as its own command, and its last step
# mints a receipt the hook checks in milliseconds. A receipt vouches for HEAD only
# when the tree matched HEAD — nothing staged, unstaged or untracked — both when
# the run began and when it ended, which is what makes the gates' reading of the
# working tree a reading of the commit CI will check out.
#
# The starting state is read while this Makefile is PARSED, which is before any
# prerequisite runs; a recipe line or a prerequisite would run after, or in parallel
# with, the gates. It is read only when `preflight` is named on the command line, so
# no other target pays for a git status. It is read before the load gate's wait, so
# a tree changed while the run is queued mints no receipt.
ifneq ($(filter preflight,$(MAKECMDGOALS)),)
PREFLIGHT_BEGAN := $(shell scripts/preflight-receipt.sh state)
endif

# The starting state reaches the stages' make, which the load gate starts and
# which reads this Makefile afresh, through the environment, so its race gate
# and its checks between stages compare the checkout with it
# (iss-2612050806308979). No waiter reads the variable itself: each is passed
# it as --preflight-state, so nothing else that inherits it is affected.
preflight: export ABCD_PREFLIGHT_BEGAN := $(PREFLIGHT_BEGAN)

# The marker tells a check started inside this preflight (the eval harness's own,
# under `smoke` and `evals-cold-reading`) that the preflight's check already
# warned on the terminal, so one preflight shows one warning. A target-specific
# exported variable reaches the target's prerequisites and recipe, and not a
# prerequisite run on its own; this one and the ones below reach preflight's
# stages through the environment of the make the load gate starts.
preflight: export ABCD_LOAD_CHECKED := preflight

# The run's clock, named above, reaches the gate's command and every stage
# through the environment, and no test (internal/testreuse strips it from every
# go test line it runs). The first make the load gate starts once it opens, the
# wall tests' and then the stages', notes the gate's wait as it reads this
# Makefile: the time from the run's start to then went on the gate's compile,
# its queue and its settling, not on checking. The wall tests run after the
# note, so their time counts as checking. The race gate's wait is marked and noted around
# it in preflight-stages, and each test stage notes its own (cmd/check-tests).
preflight: export ABCD_PREFLIGHT_CLOCK := $(PREFLIGHT_CLOCK)
ifneq ($(filter preflight-wall-tests preflight-stages,$(MAKECMDGOALS)),)
PREFLIGHT_GATE_OPENED := $(shell scripts/preflight-receipt.sh clock opened)
endif

# The three longest packages (internal/core/implement/loop, internal/core/claim
# and internal/surface/cli) run their tests as three processes each in the
# race stage, each process under the stage's package budget: as one process
# implement/loop took 60 minutes alone at a load of about 13 on a 10-core Mac
# (2026-10-25) and was killed at 40 with no test hung, and its tests cannot run
# in parallel, since nearly every one sets HOME through t.Setenv. Each opts in
# from its TestMain through internal/testshard, which shards the package's tests,
# or those a -run names, so a profile or -json runs as one process, and go test's
# cache still reads every shard's inputs. CI's race passes set the same shard count as
# preflight; on Linux the loop package races in a job of its own. A sharded package counts as one of the stage's -p packages
# and runs three processes, so the stage can run up to six more test processes
# than its -p while all three are running at once; none of the three uses
# t.Parallel, so each process keeps to about one core.
preflight: export ABCD_TEST_SHARDS := 3

# The macOS suite runs internal/core/implement/loop as parts, one on each of its
# last shards, through ABCD_TEST_PART=i/k (cmd/ci-shard), which narrows every
# package that opts in to internal/testshard to that part of its tests, dealt by
# the package's weights. A shell left holding one would make a preflight test a part of each and
# still pass and mint its receipt, so the two targets that stand for a whole run
# export it empty, which testshard reads as the whole package; a bad value would
# also refuse each of those packages, -run or not. It is cleared this way, not
# with a target-specific `unexport`, which GNU make 3.81, the make macOS ships,
# reads as a prerequisite named unexport. A variable exported for preflight
# reaches its stages through the environment of the make the load gate starts.
# TestPreflightAndPrecheckTestEveryPartOfAPackage holds it.
preflight precheck: export ABCD_TEST_PART :=

# Every Go step preflight makes — its own recipe lines and every go run and go
# test its prerequisites make — runs on the toolchain go.mod declares, the one
# CI's setup-go installs, never the go on PATH (iss-2609261850045839). A test
# that asserts standard-library wording passed preflight on a newer local go and
# failed CI (pull request 728). The go on PATH switches to the declared release
# and puts its bin first on PATH for anything it runs, so a `go` a test execs is
# the declared one too. On the full rule the first Go step is the
# `go run ./cmd/precheck-audits` on the preflight line, which starts the load
# gate's own, before any stage, so a machine that lacks the declared release and cannot fetch it
# (offline) sees that go run fail with go's own toolchain download error, before
# anything is waited for or gated. The records-only rule waits at no whole-run
# gate (its tests wait at the narrow gate, after its gates): its first Go step
# is the load check's, whose failure is ignored, so offline its
# `fmt-check` refuses first. Once the release is cached, `fmt-check` runs first
# of the gates among the stages, after the load check and the write proof, and its
# resolver
# (scripts/pinned-toolchain.sh) refuses, naming the skew, whenever the release
# cannot be resolved, before any other gate runs on it.
preflight: export GOTOOLCHAIN := go$(GO_TOOLCHAIN_VERSION)

# The test binaries these targets run skip the flush to stable storage
# (internal/fsutil/flush.go): on macOS every synced write is an F_FULLFSYNC of
# about 8.8 ms, and no test asserts what a flush makes true. The skip needs a
# test binary as well as this opt-in, so a binary built or run here, the lint
# gates' `go run` tools included, still flushes. CI's test steps set the same.
test preflight precheck: export ABCD_TEST_SKIP_FLUSH := 1

# The load check (itd-2609231434459890): reads the machine's load and process
# table once and warns about programs left running and extreme load. It exits 0
# on every status, and the leading `-` ignores even a failure to build it: a
# broken build is the `go build` step's to fail, never the load check's.
load-check:
	-go run ./cmd/abcd implement load --site preflight

clean:
	rm -rf $(BINDIR)
