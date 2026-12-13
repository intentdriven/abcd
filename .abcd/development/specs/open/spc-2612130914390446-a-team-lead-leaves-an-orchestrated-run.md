---
id: spc-2612130914390446
slug: a-team-lead-leaves-an-orchestrated-run
intent: itd-2612130913387452
origin: researcher-authored
production_mode: hand-written
---
# a-team-lead-leaves-an-orchestrated-run

## Summary

Delivers one run-state schema in three parts and a derived view, for any repository abcd manages (itd-2612130913387452), settling planning ruling H as this intent (dcn-2612130915222456). The verb is `abcd handover`, the name iss-2610121528179959 proposed; `abcd run` stays with the sequence draft itd-2611011813162141.

- **Store.** `~/.abcd.noindex/runs/<root-sha>/<run-id>/`, owner-only, the run id minted by the adr-45 allocator; each `<run-id>/` folder sits beside implement's run logs in the directory implement already keys on the root sha, which its readers skip. Refused inside any working tree; outside every repository, so no repository gate stages it.
- **One active run per checkout.** `handover start` refuses while one is active; `handover end` marks it ended; the view and the hook read the active run only, and nothing when there is none.
- **Manifest** (`manifest.json`, schema-versioned): goal, lanes (branch, base, records), roles and models, the gate ladder, waits, person-only acts, stop list. Changed only by `handover lane add|retire` and `handover wait add|clear`, each appending to `changes.jsonl`. Holds no worktree path, head, PR number or reservation, which are read live.
- **Handover** (`handover.jsonl`): one JSON line per session, append-only, written by `handover write` with what was done, what is next and references; every free-text field of the manifest and the handover bounded in length.
- **Pointers**: `rec:<id>`, `commit:<sha>`, `scratch:<path under the main checkout's local tier>`, `store:<path>` confined to sub-roots keyed on this repository's root sha (its runs, ideas and lab folders), each file pointer with its sha256. The root check runs on the resolved path after symlinks. Refused, naming the field: an absolute or home path, a path outside those roots, any path inside an embargo store, an embargoed record id. The same path and embargo check runs over every free-text field of the manifest and the handover, where in free text a field is refused when it contains the caller's resolved home directory, `.abcd.noindex` or `worktrees/` followed by forty hex digits and `/embargo`, anywhere; otherwise it is split into tokens at whitespace, quotes, backticks, brackets, parentheses, commas and `=`, and a token is refused when it starts with `~` or `$` not followed by a digit, when it starts with a scheme (letters, digits, `+`, `-` and `.`) followed by `:/` other than `http` or `https` compared without case, when it starts with a drive letter followed by `:\` or `:/`, when it starts with `/` and is not a slash-command name (`/name` or `/name:verb`, one segment, no dot), or when it holds a `..` segment; an `http:` or `https:` URL, a slash-command name such as `/abcd:launch`, a repository-relative path, `~10` and `$5` pass.
- **View**: bare `abcd handover` joins the manifest, the newest handover entry, each lane's live branch, head, PR and next gate (the first gate in the ladder whose declared receipt kind or record the head does not yet hold; each ladder entry names that kind), the waits and a pointer summary, reading the checklist, implement and drive state in place; writes nothing. `--json` carries the same.
- **Session start**: when a run is active for the checkout, the hook adds the view's summary and names each pointer moved, changed or gone, presenting every manifest and handover text as quoted data, within the existing context budget as a part that yields like the checklist. It also fires on the session after a compaction; the host's PreCompact hook adds no context.
- **Ownership**: the brief's internals page gains a table naming which store owns each field (checklist: per-copy items and waits; implement: lane execution; drive: drain lanes; run store: manifest and handover). iss-2609211105021406 and iss-2609240648533996 narrow to what remains (implement reading the manifest and the fields this spec leaves out) and stay open; iss-2610121528179959 (no shared handover place) resolves with this spec; iss-2610130501353955 (abcd writes the cross-session index) narrows to naming a session that closed without a handover, which this spec does not deliver, and stays open.

Out of scope: any public or committed copy, salted commitments (a separate question per the ideate verdict), handing a run to another account (the lifeboat's), and implement reading the manifest.

## Footprint

- internal/core/runstate/
- internal/surface/cli/
- internal/core/surface/
- commands/handover.md
- docs/reference/cli/
- internal/README.md
- .abcd/development/release/surface.json
- .abcd/development/release-gate/manifest.json
- .abcd/rules.json
- .abcd/development/brief/04-surfaces/
- .abcd/development/brief/05-internals/
- .abcd/work/issues/open/iss-2609211105021406-what-abcd-implement-would-have-to-carry.md
- .abcd/work/issues/open/iss-2609240648533996-what-abcd-implement-would-carry-to.md
- .abcd/work/issues/open/iss-2610121528179959-abcd-has-no-shared-handover-place-for.md
- .abcd/work/issues/open/iss-2610130501353955-the-cross-session-handover-index-was.md
- .abcd/work/issues/resolved/

## Steps

1. Store, schema and pointer type
   - packages: internal/core/runstate
   - tests: allocator run id, owner-only store refused inside a working tree, schema round-trip, pointer and free-text refusals (absolute, home, outside the repository's sub-roots, inside any embargo store under the home, embargoed id, a symlink resolving outside; must refuse: `~/x`, a backticked absolute path, `path=/Users/n/a/b`, ``path=`/Users/n/a/b` ``, `path="/Users/n/a/b"`, `[x](/Users/n/a/b)`, `$HOME/x`, `${HOME:?}/x`, `FILE:///x/y`, `vscode://file/x/y`, `../../x`, `.abcd.noindex/worktrees/k/embargo/f`, `worktrees/<40 hex>/embargo/f`, `see(/Volumes/k/x)` under a home that is not its prefix, `"C:\x\y"`, text holding the home directory mid-token; must pass: an `https:` URL, `/abcd:launch`, `internal/core/embargo/x.go`, `took ~10 min`, `costs $5`, `TODO:fix`; a field over its length bound refused), digest on file pointers
2. Writers: start, end, lane and wait changes, handover append
   - needs: 1
   - packages: internal/core/runstate, internal/surface/cli
   - tests: one active run per checkout (second start refused, end hides it), append-only handover never rewrites a line, change log line per lane or wait change, `lane add` and `wait add` refuse a path or embargoed id in their text, concurrent appends from two sessions keep both lines
3. View: bare handover and --json
   - needs: 1
   - packages: internal/core/runstate, internal/surface/cli, internal/core/surface
   - tests: live join from a fixture repo with two worktrees and a fake forge, next gate from the ladder and receipts, a checklist item and implement state changed after start shown with no copy in the store, no write, pointer summary names moved/changed/gone
4. Hook integration: session start, including after a compaction
   - needs: 3
   - packages: internal/surface/cli, internal/core/runstate
   - tests: active run adds its summary within the context budget and yields like the checklist, no or ended run adds nothing, a gone pointer is named, manifest and handover text arrive quoted and cut at their bounds
5. Surface and record: command page, verb wiring (help groups, surface manifest, rules recall, CLI reference), brief ownership table, ruling-H issues narrowed, iss-2610121528179959 resolved, iss-2610130501353955 narrowed
   - needs: 2, 3, 4
   - packages: commands, .abcd/development/brief
   - tests: command-facts sync, docs-lint, record-lint
