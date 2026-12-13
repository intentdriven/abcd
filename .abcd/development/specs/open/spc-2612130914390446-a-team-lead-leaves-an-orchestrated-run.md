---
id: spc-2612130914390446
slug: a-team-lead-leaves-an-orchestrated-run
intent: itd-2612130913387452
origin: researcher-authored
production_mode: hand-written
---
# a-team-lead-leaves-an-orchestrated-run

## Summary

Delivers one run-state schema in three parts and a derived view, for any repository abcd manages (itd-2612130913387452), settling planning ruling H as a run-manifest intent that implement reads (dcn recorded with this spec's branch).

- **Store.** `~/.abcd.noindex/runs/<root-sha>/<run-id>/`, owner-only, the run id minted by the adr-45 allocator. Refused inside any working tree, never committed, never published.
- **Manifest** (`manifest.json`, schema-versioned): goal, lanes (branch, base, records), roles and models, the gate ladder, waits, person-only acts, stop list. Written by `abcd run start`; changed only by `abcd run lane add|retire` and `abcd run wait add|clear`, each appending to a change log in the same folder. Holds no worktree path, head, PR number or reservation, which are read live.
- **Handover** (`handover.jsonl`): one JSON line per session, append-only, written by `abcd run handover` with what was done, what is next and references.
- **Pointers**: `rec:<id>`, `commit:<sha>`, `scratch:<path under the main checkout's local tier>`, `store:<path under ~/.abcd.noindex>`, each file pointer with its sha256. An absolute path, a home path, a path outside those roots, or an embargoed record id is refused, naming the reference.
- **View**: bare `abcd run` joins the manifest, the newest handover, each lane's live branch/head/PR/next gate (git, forge, reservations, the checklist, implement and drive state read in place) and a pointer summary; writes nothing. `--json` carries the same.
- **Session-start and pre-compaction**: when a run is active for the checkout, the hook adds the view's summary and names each pointer moved, changed or gone, within the existing context budget.
- **Folding**: the brief's internals page gains a table naming which store owns each field (checklist: per-copy items and waits; implement: lane execution; drive: drain lanes; run store: manifest and handover). The two ruling-H issues resolve with this spec; the handover-store issues resolve or narrow to what remains.

Out of scope: any public or committed copy, salted commitments (a separate question per the ideate verdict), and handing a run to another account (the lifeboat's).

## Footprint

- internal/core/runstate/
- internal/surface/cli/run.go
- internal/core/surface/
- internal/core/runner/
- commands/run.md
- .abcd/development/brief/05-internals/
- .abcd/work/issues/open/iss-2609211105021406-what-abcd-implement-would-have-to-carry.md
- .abcd/work/issues/open/iss-2609240648533996-what-abcd-implement-would-carry-to.md

## Steps

1. Store, schema and pointer type
   - packages: internal/core/runstate
   - tests: allocator run id, owner-only store refused inside a working tree, schema round-trip, pointer refusals (absolute, home, outside roots, embargoed id), digest on file pointers
2. Writers: run start, lane and wait changes, handover append
   - needs: 1
   - packages: internal/core/runstate, internal/surface/cli
   - tests: append-only handover never rewrites a line, manifest change log, concurrent appends from two sessions keep both lines
3. View: bare run and --json
   - needs: 1
   - packages: internal/core/runstate, internal/surface/cli, internal/core/surface
   - tests: live join from a fixture repo with two worktrees and a fake forge, no write, pointer summary names moved/changed/gone
4. Hook integration: session start and pre-compaction
   - needs: 3
   - packages: internal/core/runner, internal/core/runstate
   - tests: active run adds its summary within the context budget, no run adds nothing, a gone pointer is named
5. Surface and record: command page, brief ownership table, ruling-H issues resolved
   - needs: 2, 3, 4
   - packages: commands, .abcd/development/brief
   - tests: command-facts sync, docs-lint, record-lint
