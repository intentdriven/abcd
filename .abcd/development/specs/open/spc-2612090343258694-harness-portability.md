---
id: spc-2612090343258694
slug: harness-portability
intent: itd-22
origin: researcher-authored
production_mode: hand-written
---
# harness-portability

## Summary

Builds the shared machinery every host adoption stands on (adr-39, adr-2612090323109607): a parity manifest derived from the reference host's plugin files, down to each hook matcher token; a hook corpus and a host profile seam that moves the reference host's hook payload, exit-code and tool-name assumptions out of the hook entrypoints with no change in behaviour; the interfaces a host implements (profile, emitter) on adr-39's ladder, with host state and degradation policy read from decision records; the parity check behind `abcd lint parity` and an audit test that fails the change that opens a gap on a supported host; the conformance tests that run the corpus through each host's emitted wiring; and the host-neutral docs skeleton. No host but the reference host is declared here; the gate is proven on a fixture host that exists only in tests. Each real host arrives with its adoption intent (itd-2612090324119649 for Antigravity, itd-2612090324124914 for opencode, and the Codex and DeepSeek drafts), which writes its profile, its emitter (its hook shims included), its ahoy health checks and the change that declares it supported.

## Approach

### What is on the default branch today

- The plugin surface has one resolver: `internal/core/launch/installsurface.go` reads what a harness would register from the convention roots (`commands/**/*.md`, `agents/*.md`, `skills/*/SKILL.md`, `hooks/hooks.json`) and the manifest's keys. It yields one entry per command page (43 today) and agent page (18), none for skills (there are none), and one entry for `hooks/hooks.json` as a whole: `collectCommandStrings` walks that file generically and never reads an event name, and `hookCommandEntries` adds the scripts and the binary the commands invoke, as entries of origin `hook-command`. `hooks/hooks.json` wires 12 events.
- `internal/core/surface` is the compatibility surface (cobra commands, flags and manifest key paths, snapshotted per release). It answers a different question and is not reused, for the reason `installsurface.go`'s comment gives.
- The hook entrypoints decode the reference host's payload in the CLI front door: `hookInput` in `internal/surface/cli/cli.go` (session id, cwd, prompt, `hook_event_name`, tool name and input, under the 1 MiB stdin cap), and the guard's own reads in `guard.go`, which refuses a tool input carrying a duplicate key by reading the raw bytes (`toolInputCollision`). `guard_approve.go` is not a hook path: it is the permission-prompt server the claude runner starts, and stays out of this spec.
- The shims carry host knowledge of their own: `hooks/pre-tool-use.sh` matches the reference host's tool names, maps exit codes above 2, adds a `systemMessage` to stdout and reads the plugin-root variable. They stay as they are for the reference host; a host's emitter generates that host's shims.
- ahoy reads the reference host's files to judge install and guard health (`internal/core/ahoy/guard_health.go` reads the `PreToolUse` wiring, `setup_basics.go` the plugin-root variable). That is each adoption intent's work.
- docs-lint's `harness/*` rules in `.abcd/docs-lint.json` refuse a harness name anywhere under `docs/` and in `README.md` unless a line carries the allow comment.

### The parity manifest (criteria 1, 2)

Step 1 extends the resolver to read the event names under `hooks/hooks.json`'s `hooks` key and the tokens of each event's matcher (split on `|`), keeping its existing entries and their behaviour for the bundler. A new core package, `internal/core/parity`, derives the manifest from it: one entry per command, agent, skill, hook event and matcher token, with a stable id of the form `<kind>:<name>` (`command:intent`, `agent:ruthless-reviewer`, `skill:<name>`, `hook:PreToolUse`, `hook:PreToolUse:Bash`; a nested command's id carries its namespace path). Entries of origin `hook-command` (the shims and the binary) are the reference host's wiring, not entries. The manifest is sorted by id, encoded deterministically with no clock or environment read, computed on each call, and never written to the tree (dcn-2612090322591660, adr-5). Because each host's emitter regenerates its plugin from this tree on every check, an edited page reaches every host in the same change; what can fall behind is translation, and every element an emitter must translate is an entry of its own (dcn-2612090333469548).

### The hook corpus and the host profile seam (criteria 3, 4, 5)

Step 2 lands the corpus alone: under `internal/surface/cli/testdata/hookcorpus/`, for each of the twelve events, the payloads the existing hook tests drive (the guard's allow, refuse, duplicate-key and failed-to-run paths, the prompt router's injection and its dedup, the session start's notices, the session end's capture, the permission-request record), each with the stdout, stderr and exit code the binary gives on the commit the step is cut from, and `TestHookCorpusReplaysUnchanged`, which runs each case through the CLI's command tree with its argv and stdin, as the existing hook tests do. It passes on the commit that adds it.

Step 3 moves the seam behind it. `internal/surface/hostprofile` (the front-door tier, since a hook's payload and exit codes are transport, adr-23; dcn-2612090322585877) declares a `Profile`: `Decode` one host's payload for an event into a host-neutral request (event, session, cwd, prompt, tool kind, tool input, and the raw tool-input bytes so the guard's duplicate-key refusal still reads them); `Encode` a host-neutral answer (allow, deny with reason, context to add, a rewritten command, a system message) as that host's stdout and exit code; `DecodeAnswer`, the inverse of `Encode`; `EncodeRequest`, the inverse of `Decode`, which the conformance tests use to give a fixture host the corpus's cases in its own shape; and the map from the host's tool names to abcd's tool kinds. The reference host is profile #1 and the default; every hook entrypoint and the guard's decoder go through it (one-canonical-primitive). A hook command takes `--host <name>` for a declared host; the reference host's shims pass nothing and are unchanged. An undeclared `--host` exits 1 with one stderr line naming the declared hosts, a non-blocking warning on the reference contract, except the guard's pre-tool event, which exits 2 and holds the call (dcn-2612090333468798). The corpus test passes unchanged across the move.

### Hosts, emitters and states (part of criteria 6 to 20)

Step 4 declares, in `internal/core/parity`, the interfaces a host implements and the shapes the check reads, and nothing host-specific (dcn-2612090322585877): a `Host` has a name, a declared state (`reference`, `adopting`, `supported`), a declared degradation policy (`none` or `accepted`) and an `Emitter`; its `Profile` is paired with it in the `hostprofile` registry, since `parity` cannot import that package. `Emit(tree)` generates the host's plugin artefacts (its commands, agents, skills, hook wiring and shims) from this tree in memory and returns, for every manifest entry, a counterpart: its rung (`native`, `seam`, `mcp`) and the artefact path; or `missing`, which an emitter must return for any element it cannot translate (an event the host lacks, a matcher token with no tool in the host's map); or a degradation, a counterpart with a statement of what the host cannot do and an issue id. It also returns every artefact it generated, so an artefact no entry maps to is caught (parity in both directions). Each host's profile, emitter and declaration live in `internal/surface/hostprofile`, in a registry that the CLI and the tests hand to the check; the reference host's emitter is the identity (each entry is its own file at the native rung, its hook wiring today's `hooks.json` and shims). `TestHostRegistry` requires every registered host to carry a profile and an emitter. The `mcp` rung is declared now and cannot be satisfied: a constant in `parity`, whose doc comment names itd-113 as the change that sets it, says the MCP front door is not wired.

A host's state and degradation policy are each set by a decision record whose text, after the `<date> — ` prefix the decision writer puts before every body, opens with a fixed line, `Host state: <host> <state>.` or `Host degradations: <host> none.` (or `accepted.`), written through `abcd decide` (dcn-2612090333469548). The check reads those lines from `.abcd/work/decisions/`, with `on_auto` from each record's frontmatter (the writer stamps it from the facilitator's mode, so a record without it is a person's).

### The check, its front door and the gate (criteria 6 to 21)

Step 5 writes `parity.Check`: given the tree and the registered hosts, it derives the manifest, runs every host's emitter, reads the decision store and the open ledger, and returns findings in the lint finding shape under one rule id, `host-parity`, with the per-host report beside them. On a `supported` host each of these is an error naming the host and the entry or artefact: a manifest entry with no counterpart, a new matcher token included; a degradation with no issue or one not in `.abcd/work/issues/open/`; any degradation on a host whose policy is `none`; an artefact no entry maps to; a counterpart at the `mcp` rung while the front door is unwired (reported missing, naming itd-113). On an `adopting` host the same gaps are listed on its report and raise no error. A degradation with an open issue on a host whose policy is `accepted` is a documented host difference, reported with what the host cannot do and the issue id. For every host but the reference host, a declared state or policy that differs from the latest record's line for that host is an error naming the host, and so is a latest record that moves the host from `supported` to `adopting`, or from `none` to `accepted`, while carrying `on_auto: true`: loosening is a person's act. A host whose latest state record is not `adopting` but which is no longer registered is an error naming it, so deleting a host does not silence the gate; and a registered host other than the reference host with no state record or no degradations record is an error naming it. The `reference` host is checked like a supported host and its identity emitter always passes.

The front door is the lint verb (dcn-2612090323568891): `abcd lint parity` prints the per-host report, `--json` gives the findings with the report beside them, the exit codes are the lint verb's (0 clean, 1 warnings, 2 errors), and bare `abcd lint` runs the target with the others. In a tree that holds no abcd plugin surface (its plugin manifest absent or naming another plugin) the target reports `host-parity` under `skipped` (dcn-2612090333468798). The gate is `TestHostParity` in `internal/surface/hostprofile`, calling the same `Check` over this tree with the registered hosts; `./internal/surface/hostprofile` joins the Makefile's `PRECHECK_AUDIT_PACKAGES`, and the name matches the `Parity` token already in `PRECHECK_AUDIT_TESTS`, so the precheck and CI fail on the finding the target prints (dcn-2612090322593978). The step writes the brief invariant the ADR's routing owes, now that the rule is enforced, and `commands/lint.md` gains the target.

### The conformance tests and the report (criteria 22 to 26)

Step 6 writes the conformance checks as a list with stable ids, each marked `required` or `informative`: `hook-corpus` (every corpus case, given to a host in its own shape through `EncodeRequest`, is run through that host's emitted wiring, its matcher and its generated shim in a temporary plugin root, and the answer read back through `DecodeAnswer` must equal the reference host's answer for the case; a case whose tool the host's matcher does not route is a failure naming the case) and `counterparts` (step 5's check). They run in `TestParityConformance*` in `internal/surface/cli`, selected by the precheck's `Parity` token, for the reference host and a fixture host declared in the test files; the fixture host and the corpus are never compiled into the binary, so `abcd lint parity` names `hook-corpus` as a check the test suite runs and reports `counterparts` itself (dcn-2612090333468798). A check that needs the host's own harness (a live install, a live hook) says so, is reported `not-run` where the harness is not on the machine, and counts in neither the passed nor the failed total. A saved report, when one is cited as evidence, comes from a test run and is written as a dated research note (dcn-2612090322591660).

### The docs skeleton (criteria 27 to 29)

Step 7 makes `docs/how-to/install.md` host-neutral: installing the binary and configuring a repository, then a generated list of the declared hosts, each linking to its page in a new per-host folder, `docs/how-to/hosts/`. The reference host's plugin install steps move to that folder as its page. The list is a generated block between markers, written from the declared hosts by a `go generate` directive in `internal/surface/cli`, so adding a host's page and declaring the host changes no hand-written page. docs-lint, given by the CLI the registry's host names and each host's `harness/*` rule id (the core lint package cannot read the registry), admits a declared host's own `harness/*` name in that host's page in the folder, with no allow comment, and still reports any other harness name there; each adoption intent adds its host's `harness/*` rule with its page.

### Coordination

itd-22 is reserved for this work. The antigravity runner, itd-2612081252093459, is in review on an open pull request and not yet on the default branch; nothing here waits on it, and the Antigravity plugin intent's edge to it is held by iss-2612090324565967.

## How the Acceptance Criteria are met

1. The manifest holds one entry per command, agent, skill, hook event and matcher token: step 1.
2. The manifest encodes byte-identically twice: step 1.
3. The hook corpus replays equal to its baseline behind profile #1: steps 2 and 3.
4. An undeclared `--host` exits 1 on an event other than the guard's: step 3.
5. An undeclared `--host` exits 2 on the guard's pre-tool event: step 3.
6. A supported host missing an entry gives an error naming host and entry: step 5.
7. A command page added with no counterpart on a supported host fails the audit test: step 5.
8. A widened matcher a supported host does not map fails the audit test: step 5.
9. An adopting host's gap is listed on its report: step 5.
10. An adopting host's gap raises no error: step 5.
11. A degradation with an open issue is shown as a documented host difference: step 5.
12. A degradation with no open issue is an error: step 5.
13. Any degradation on a host whose policy is none is an error: step 5.
14. An unmapped artefact on a supported host is an error: step 5.
15. A declared state that differs from the latest record is an error: step 5.
16. A demotion by a record taken on auto is an error: step 5.
17. A degradation policy loosened by a record taken on auto is an error: step 5.
18. A host removed from the registry while its latest record is not adopting is an error: step 5.
19. A registered host other than the reference host with no state record is an error: step 5.
20. A counterpart at the MCP rung is reported missing, naming itd-113: step 5.
21. `host-parity` is skipped in a tree with no abcd plugin surface: step 5.
22. The reference and fixture hosts' reports carry the same check ids: step 6.
23. Every check is marked required or informative: step 6.
24. The corpus through the fixture host's emitted wiring gives the reference host's answers: step 6.
25. A live check with no harness is reported not run: step 6.
26. A not-run check counts in neither total: step 6.
27. Adding a declared host's page changes only the generated list: step 7.
28. A host's page may name its own host: step 7.
29. A host's page naming another harness is reported: step 7.

## Open Questions

_All resolved at planning on 2026-12-09; see the intent's Decisions._

## Footprint

- packages: internal/core/launch, internal/core/parity, internal/surface/hostprofile, internal/surface/cli, internal/core/lint, docs/how-to, .abcd/docs-lint.json, Makefile, commands/lint.md, .abcd/development/brief
- tests: TestParityManifest, TestHookCorpusReplaysUnchanged, TestHostRegistry, TestHostParity, TestLintParity, TestParityConformance, TestHostDocs

## Steps

1. The parity manifest, with hook events and matcher tokens resolved
   - criteria: 1, 2
   - needs: none
   - packages: internal/core/launch/installsurface.go, internal/core/parity, internal/README.md
   - tests: internal/core/launch/installsurface_test.go: a `hooks.json` of two events, one with the matcher `Bash|Write`, yields one entry per event and per token, and every entry the resolver gave before is unchanged. internal/core/parity/manifest_test.go `TestParityManifest*`: over a fixture plugin tree of two commands (one nested), one agent, one skill and that `hooks.json`, the manifest holds exactly those eight ids; over this repository's tree its counts equal its command pages, agent pages, skills, wired events and matcher tokens; no `hook-command` entry appears; two derivations encode byte-identically, under a changed `TZ` and `HOME` too. Each written first and watched fail.
2. The hook corpus and its replay test
   - criteria: 3 (the baseline)
   - needs: none
   - packages: internal/surface/cli/testdata/hookcorpus, internal/surface/cli/hook_corpus_test.go
   - tests: `TestHookCorpusReplaysUnchanged`: every case of every one of the twelve events replays through the CLI's command tree with its recorded stdout, stderr and exit code; a case whose recorded exit code is altered by hand fails, naming the case (the test is shown able to fail). No production code changes in this step.
3. The host profile seam, with no change in behaviour
   - criteria: 3, 4, 5
   - needs: 2
   - packages: internal/surface/hostprofile, internal/surface/cli/cli.go, internal/surface/cli/guard.go, internal/surface/cli/hook_*.go, .abcd/development/brief/05-internals
   - tests: `TestHookCorpusReplaysUnchanged` passes unchanged after the move. internal/surface/hostprofile/reference_test.go: the reference profile decodes each event's corpus payload into the host-neutral request, carrying the raw tool-input bytes; encodes each answer kind back to the bytes the corpus holds; `DecodeAnswer` after `Encode`, and `Decode` after `EncodeRequest`, each give back what went in for every corpus case; a payload over the 1 MiB cap is refused as today. internal/surface/cli/hook_host_test.go: an undeclared `--host` exits 1 with one stderr line naming the declared hosts on each event but the guard's pre-tool event, and exits 2 on that one. Each new test written first and watched fail.
4. Hosts, emitters and states
   - criteria: none alone; the declarations criteria 6 to 21 check
   - needs: 1, 3
   - packages: internal/core/parity, internal/surface/hostprofile
   - tests: internal/core/parity/hosts_test.go: a degradation with an empty statement is refused at declaration; the host-state and host-degradations lines are parsed from records written through the decision writer (`decisions.Record`), past its `<date> — ` prefix, and a record whose text does not open with one is not read as one; the MCP constant reads unwired and its doc comment names itd-113. internal/surface/hostprofile/registry_test.go `TestHostRegistry`: every registered host carries a profile and an emitter; the reference host's emitter maps every manifest entry of this tree to itself at the native rung and lists no other artefact. A fixture emitter whose host map lacks `Write` returns `missing` for `hook:PreToolUse:Write`. Each written first and watched fail.
5. The parity check, `abcd lint parity` and the gate
   - criteria: 6 to 21
   - needs: 4
   - packages: internal/core/parity, internal/surface/hostprofile, internal/core/lint, internal/surface/cli, commands/lint.md, Makefile, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/brief/04-surfaces
   - tests: internal/core/parity/check_test.go over a fixture supported host whose policy is `accepted`: one entry unmapped gives one error naming the host and the entry; a degradation with an open issue gives a documented host difference naming what it cannot do and the issue id, and no error; one with no issue, and one whose issue sits in `resolved/`, each give an error naming the entry; an artefact no entry maps to gives an error naming it; a counterpart at the `mcp` rung is reported missing naming itd-113; with policy `none`, the degradation with an open issue gives an error; a declared state other than the latest record's gives an error naming the host; a latest record moving the host from `supported` to `adopting`, and one moving it from `none` to `accepted`, each carrying `on_auto: true`, give an error naming the host, and the same records without it give none; a host whose latest record says `supported`, left out of the registry, gives an error naming it; a registered fixture host with no state record, and one with no degradations record, each give an error naming it; the fixture declared `adopting` by a matching record lists each gap on its report and raises no error. internal/surface/hostprofile `TestHostParity`: over this tree, no finding; with a command page added to a temporary copy of the plugin files and a supported fixture host whose emitter does not map it, the failure names the command; with `PreToolUse`'s matcher widened by `Read` in that copy and a fixture emitter with no `Read` in its map, the failure names `hook:PreToolUse:Read`. internal/surface/cli/lint_parity_test.go `TestLintParity*`: `abcd lint parity --json` emits the lint findings shape with the per-host report beside it and exits 0, 1 or 2 by the findings; bare `abcd lint` includes `host-parity`; in a fixture repository with no abcd plugin surface it lists `host-parity` under `skipped`; the target writes nothing (the tree's snapshot is unchanged). Each written first and watched fail.
6. The conformance tests and the report
   - criteria: 22 to 26
   - needs: 3, 5
   - packages: internal/core/parity, internal/surface/cli
   - tests: internal/surface/cli/parity_conformance_test.go `TestParityConformance*`: the reference host's and the fixture host's reports carry the same check ids; every check is marked required or informative; every corpus case given to the fixture host through its `EncodeRequest` and run through its emitted matcher and shim in a temporary plugin root gives, read back through `DecodeAnswer`, the reference host's answer; a fixture emitter whose matcher omits `Write` fails the `Write` cases by name; a check declared live, with the fixture harness absent from PATH, is reported `not-run`; that check counts in neither the passed nor the failed total; `abcd lint parity --json` names `hook-corpus` as run by the test suite. Each written first and watched fail.
7. The host-neutral docs skeleton
   - criteria: 27, 28, 29
   - needs: 4
   - packages: docs/how-to/install.md, docs/how-to/hosts, internal/surface/cli (the generator), internal/core/lint (docs-lint's host scope), .abcd/docs-lint.json
   - tests: internal/core/lint/host_docs_test.go `TestHostDocs*`: in a temporary copy of `docs/`, adding a fixture host's page and declaring the host, then running the generator, changes only the generated block in `install.md`; a page in the per-host folder naming its own declared host gives no `harness/*` finding; the same page naming another harness gives that harness's finding; a page outside the folder naming any harness gives the finding it gives today. The site render gate passes over the moved page. Each written first and watched fail.
