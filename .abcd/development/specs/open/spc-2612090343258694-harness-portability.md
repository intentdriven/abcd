---
id: spc-2612090343258694
slug: harness-portability
intent: itd-22
origin: researcher-authored
production_mode: hand-written
---
# harness-portability

## Summary

Builds the shared machinery every host adoption stands on (adr-39, adr-2612090323109607): a parity manifest derived from the reference host's plugin files, down to each hook matcher token, with the reference hook shim's controls and the guard-health check as entries of their own and every entry classed a control or a convenience; a hook corpus and a host profile seam that moves the reference host's hook payload, exit-code and tool-name assumptions out of the hook entrypoints with no change in behaviour; the interfaces a host implements (profile, emitter) on adr-39's ladder, with host state and degradation policy read from explicitly marked decision records; the parity check behind `abcd lint parity` and an audit test that fails the change that opens a gap on a supported host; the conformance tests that run the corpus and the shim-failure cases through each host's emitted wiring; the session-start notice of a host's accepted differences; the host-neutral docs skeleton; and, last, the refusal of a hook command that names no host. No host but the reference host is declared here; the gate is proven on a fixture host that exists only in tests. Each real host arrives with its adoption intent (itd-2612090324119649 for Antigravity, itd-2612090324124914 for opencode, and the Codex and DeepSeek drafts), which writes its profile, its emitter (its hook shims included), its own guard-health check, its ahoy install check and the change that declares it supported.

## Approach

### What is on the default branch today

- The plugin surface has one resolver: `internal/core/launch/installsurface.go` reads what a harness would register from the convention roots (`commands/**/*.md`, `agents/*.md`, `skills/*/SKILL.md`, `hooks/hooks.json`) and the manifest's keys. It yields one entry per command page (43 today) and agent page (18), none for skills (there are none), and one entry for `hooks/hooks.json` as a whole: `collectCommandStrings` walks that file generically and never reads an event name, and `hookCommandEntries` adds the scripts and the binary the commands invoke, as entries of origin `hook-command`. `hooks/hooks.json` wires 12 events.
- `internal/core/surface` is the compatibility surface (cobra commands, flags and manifest key paths, snapshotted per release). It answers a different question and is not reused, for the reason `installsurface.go`'s comment gives.
- The hook entrypoints decode the reference host's payload in the CLI front door: `hookInput` in `internal/surface/cli/cli.go` (session id, cwd, prompt, `hook_event_name`, tool name and input, under the 1 MiB stdin cap), and the guard's own reads in `guard.go`, which refuses a tool input carrying a duplicate key by reading the raw bytes (`toolInputCollision`). `guard_approve.go` is not a hook path: it is the permission-prompt server the claude runner starts, and stays out of this spec.
- The shims carry host knowledge of their own: `hooks/pre-tool-use.sh` matches the reference host's tool names, maps exit codes above 2, adds a `systemMessage` to stdout and reads the plugin-root variable. It also holds four controls the binary does not: a guard killed by a signal holds the call (exit 2); a guard that exits outside its contract, or a binary that is missing, prints a loud line saying the guard did not run; an `abcd` found on PATH is refused unless it lies outside the working tree, is owned by the person, is writable by no group, other account or access-control entry, and is the one the person's path-entry record names; and the old home folder stops the hook (exit 2). Its own test files pin each: `internal/surface/cli/guard_shim_test.go`, `hooks_pathrung_walk_test.go`, `hooks_pathrung_acl_test.go`, `hooks_pathrung_review_test.go`, `hooks_homestop_test.go` and the other tests that drive the shipped shim. A host's emitter generates that host's shims.
- ahoy reads the reference host's files to judge install and guard health (`internal/core/ahoy/guard_health.go` reads the `PreToolUse` wiring, `setup_basics.go` the plugin-root variable).
- The decision writer (`internal/core/decisions/fields.go`) writes `on_auto` only when it is true, and a reader takes a missing key as false.
- docs-lint's `harness/*` rules in `.abcd/docs-lint.json` refuse a harness name anywhere under `docs/` and in `README.md` unless a line carries the allow comment.

### The parity manifest (criteria 1 to 9)

Step 1 extends the resolver to read the event names under `hooks/hooks.json`'s `hooks` key and the tokens of each event's matcher (split on `|`), keeping its existing entries and their behaviour for the bundler. A new core package, `internal/core/parity`, derives the manifest from it: one entry per command, agent, skill, hook event and matcher token, with a stable id of the form `<kind>:<name>` (`command:intent`, `agent:ruthless-reviewer`, `skill:<name>`, `hook:PreToolUse`, `hook:PreToolUse:Bash`; a nested command's id carries its namespace path). Entries of origin `hook-command` (the shims and the binary) are the reference host's wiring, not entries.

The reference shim's four controls are entries of their own kind, `hook-control`, one each: `hook-control:killed-guard-holds`, `hook-control:failed-guard-loud`, `hook-control:path-binary-refused` and `hook-control:old-home-stop`. A shim's behaviour cannot be read from the plugin files, so they are a fixed list in `parity`, each naming the reference shim test that is its oracle (`TestGuardShimHoldsWhenTheGuardIsKilled`, `TestGuardShimFailsOpenLoud`, `TestGuardShimRefusesAnUnrecordedPathBinary`, `TestHookWrapperStopsBeforeProvisioning`), and a test fails when a named oracle is no longer in the source tree. The guard-health check is an entry too, `health:guard`, whose counterpart on each host is that host's own check (dcn-2612090405569118).

Every entry carries a class. The controls are the `PreToolUse` event and each of its matcher tokens (the guard and the question rules), `UserPromptSubmit` (where the secret, private-name and question rules are injected), every `hook-control` entry and `health:guard`; every other entry is a convenience. A token added to `PreToolUse`'s matcher is a control the moment it appears (dcn-2612090406136594).

The manifest is sorted by id, encoded deterministically with no clock or environment read, computed on each call, and never written to the tree (dcn-2612090322591660, adr-5). Because each host's emitter regenerates its plugin from this tree on every check, an edited page reaches every host in the same change; what can fall behind is translation, and every element an emitter must translate is an entry of its own (dcn-2612090333469548).

### The hook corpus and the host profile seam (criteria 10 to 13)

Step 2 lands the corpus alone: under `internal/surface/cli/testdata/hookcorpus/`, for each of the twelve events, the payloads the existing hook tests drive (the guard's allow, refuse, duplicate-key and failed-to-run paths, the prompt router's injection and its dedup, the session start's notices, the session end's capture, the permission-request record), each with the stdout, stderr and exit code the binary gives on the commit the step is cut from, and `TestHookCorpusReplaysUnchanged`, which runs each case through the CLI's command tree with its argv and stdin, as the existing hook tests do. It passes on the commit that adds it.

Step 3 moves the seam behind it. `internal/surface/hostprofile` (the front-door tier, since a hook's payload and exit codes are transport, adr-23; dcn-2612090322585877) declares a `Profile`: `Decode` one host's payload for an event into a host-neutral request (event, session, cwd, prompt, tool kind, tool input, and the raw tool-input bytes so the guard's duplicate-key refusal still reads them); `Encode` a host-neutral answer (allow, deny with reason, context to add, a rewritten command, a system message) as that host's stdout and exit code; `DecodeAnswer`, the inverse of `Encode`; `EncodeRequest`, the inverse of `Decode`, which the conformance tests use to give a fixture host the corpus's cases in its own shape; and the map from the host's tool names to abcd's tool kinds. The reference host is profile #1; every hook entrypoint and the guard's decoder go through it (one-canonical-primitive). A hook command takes `--host <name>` for a declared host, and from this step the reference host's `hooks/hooks.json` commands and shims pass `--host` with the reference host's registered name. An undeclared `--host` exits 1 with one stderr line naming the declared hosts, a non-blocking warning on the reference contract, except the guard's pre-tool event, which exits 2 and holds the call (dcn-2612090333468798). A command with no `--host` still takes the reference profile in this step; step 7 refuses it (dcn-2612090406148976). The corpus test passes unchanged across the move.

### Hosts, emitters, states and the check, its front door and the gate (criteria 14 to 38)

Step 4 lands the host interfaces together with the check that calls them (dcn-2612090406138300). It declares, in `internal/core/parity`, the interfaces a host implements and the shapes the check reads, and nothing host-specific (dcn-2612090322585877): a `Host` has a name, a declared state (`reference`, `adopting`, `supported`), a declared degradation policy (`none` or `accepted`) and an `Emitter`; its `Profile` is paired with it in the `hostprofile` registry, since `parity` cannot import that package. `Emit(tree)` generates the host's plugin artefacts (its commands, agents, skills, hook wiring and shims) from this tree in memory and returns, for every manifest entry, a counterpart: its rung (`native`, `seam`, `mcp`) and the path of the artefact that carries it (a `hook-control` entry's is the shim that holds the control, `health:guard`'s the hook wiring its host's check reads); or `missing`, which an emitter must return for any element it cannot translate (an event the host lacks, a matcher token with no tool in the host's map); or a degradation, a counterpart with a statement of what the host cannot do and an issue id. It also returns every artefact it generated, so an artefact no entry maps to is caught, and a counterpart naming a path that is not among them is caught too (parity in both directions). Each host's profile, emitter, guard-health check and declaration live in `internal/surface/hostprofile`, in a registry that the CLI and the tests hand to the check and to ahoy; the reference host's emitter is the identity (each entry is its own file at the native rung, its hook wiring today's `hooks.json` and shims), and its guard-health check is today's. `TestHostRegistry` requires every registered host to carry a profile, an emitter and a guard-health check. The `mcp` rung is declared now and cannot be satisfied: a constant in `parity`, whose doc comment names itd-113 as the change that sets it, says the MCP front door is not wired.

A host's state and degradation policy are each set by a decision record whose text, after the `<date> — ` prefix the decision writer puts before every body, opens with a fixed line, `Host state: <host> <state>.` or `Host degradations: <host> none.` (or `accepted.`), written through `abcd decide` (dcn-2612090333469548). The step changes the decision writer to write `on_auto` on every record, `false` included, and the check reads those lines from `.abcd/work/decisions/` with each record's `on_auto`; a host record with no `on_auto` key is an error naming it, never read as a person's (dcn-2612090406136594).

`parity.Check`, given the tree and the registered hosts, derives the manifest, runs every host's emitter, reads the decision store, the open ledger and the host records at the merge base with the default branch, and returns findings in the lint finding shape under one rule id, `host-parity`, with the per-host report beside them. On a `supported` host each of these is an error naming the host and the entry or artefact: a manifest entry with no counterpart, a new matcher token included; a counterpart whose artefact path is not among the artefacts the emitter generated; a degradation with no issue or one not in `.abcd/work/issues/open/`; any degradation on a host whose policy is `none`; a degradation on a control entry, whatever the policy; an artefact no entry maps to; a counterpart at the `mcp` rung while the front door is unwired (reported missing, naming itd-113). On an `adopting` host the same gaps are listed on its report and raise no error. A degradation with an open issue on a convenience entry of a host whose policy is `accepted` is a documented host difference, reported with what the host cannot do and the issue id.

For every host but the reference host, a declared state or policy that differs from the latest record's line for that host is an error naming the host. A latest record marked `on_auto: true` is an error naming the host when it moves the host from `supported` to `adopting`, moves its policy from `none` to `accepted`, is the host's first record declaring it `supported`, or is its first declaring degradations `accepted`: those records must be taken by a person, which the check reads as a record not taken on auto. A host record the merge base holds that the tree no longer holds, or holds changed, is an error naming the record, so deleting or editing a record does not move the latest one; where no merge base can be read while a host other than the reference host is registered, that is an error too. A host whose latest state record is not `adopting` but which is no longer registered is an error naming it, so deleting a host does not silence the gate; and a registered host other than the reference host with no state record or no degradations record is an error naming it. The `reference` host is checked like a supported host and its identity emitter always passes. What the check cannot prove is that a new record marked `on_auto: false` was typed by a person rather than written by hand; that rests with the review of the change (dcn-2612090406136594).

The front door is the lint verb (dcn-2612090323568891): `abcd lint parity` prints the per-host report, `--json` gives the findings with the report beside them, the exit codes are the lint verb's (0 clean, 1 warnings, 2 errors), and bare `abcd lint` runs the target with the others. In a tree that holds no abcd plugin surface (its plugin manifest absent or naming another plugin) the target reports `host-parity` under `skipped` (dcn-2612090333468798). The gate is `TestHostParity` in `internal/surface/hostprofile`, calling the same `Check` over this tree with the registered hosts; `./internal/surface/hostprofile` joins the Makefile's `PRECHECK_AUDIT_PACKAGES`, and the name matches the `Parity` token already in `PRECHECK_AUDIT_TESTS`, so the precheck and CI fail on the finding the target prints (dcn-2612090322593978). The step writes the brief invariant the ADR's routing owes, now that the rule is enforced, and `commands/lint.md` gains the target.

### The conformance tests, the session notice and the report (criteria 39 to 55)

Step 5 writes the conformance checks as a list with stable ids, each marked `required` or `informative`, and every check that tests a control entry `required` (dcn-2612090405569118):

- `hook-corpus`: every corpus case, given to a host in its own shape through `EncodeRequest`, is run through that host's emitted wiring, its matcher and its generated shim in a temporary plugin root, and the answer read back through `DecodeAnswer` must equal the reference host's answer for the case; a case whose tool the host's matcher does not route is a failure naming the case.
- `shim-failure`: the host's generated shim is run in a temporary plugin root and working tree through five cases, each holding one `hook-control` entry: the binary missing (the answer carries a line saying the guard did not run, never a silent allow); the guard killed by a signal (the call is held); the guard exiting outside its contract (the answer carries a line saying the guard failed to run); an `abcd` planted on a PATH entry inside the working tree, which writes a marker when run (the marker is absent and the refusal line printed); and the old home folder present (the call is held). Each case's expected answer is the reference shim's, as its own test files pin it, so the reference host runs the same cases as the oracle's check. A generated shim resolves the binary by the reference shim's rule, and these cases are the proof.
- `guard-health`: the host's guard-health check, run over its emitted plugin installed in a temporary home, reports healthy; with the guard wiring taken out of that plugin it reports unhealthy, naming the host.
- `counterparts`: step 4's check.

They run in `TestParityConformance*` in `internal/surface/cli`, selected by the precheck's `Parity` token, for every registered host and a fixture host declared in the test files. On a host declared `supported`, a required check that failed or did not run fails the test naming the host and the check; on an `adopting` host it is listed as a gap on its report. The fixture host and the corpus are never compiled into the binary, so `abcd lint parity` names `hook-corpus`, `shim-failure` and `guard-health` as checks the test suite runs and reports `counterparts` itself (dcn-2612090333468798). A check that needs the host's own harness (a live install, a live hook) says so, is reported `not-run` where the harness is not on the machine, and counts in neither the passed nor the failed total; such a check is informative, so it never stands in for a required one. A saved report, when one is cited as evidence, comes from a test run and is written as a dated research note (dcn-2612090322591660).

The same step makes the session-start hook, run with `--host` for a host other than the reference host, tell the person what that host's plugin does not hold: one line for each accepted degradation on a convenience entry, naming the entry, what the host cannot do and the issue id; and, on an `adopting` host, a line saying the host is adopting and one naming each control entry it lacks or degrades. An adopting host's plugin may be installed, since its live checks need it, and this notice is what its session says (dcn-2612090406136594).

### The docs skeleton (criteria 56 to 58)

Step 6 makes `docs/how-to/install.md` host-neutral: installing the binary and configuring a repository, then a generated list of the declared hosts, each linking to its page in a new per-host folder, `docs/how-to/hosts/`. The reference host's plugin install steps move to that folder as its page. The list is a generated block between markers, written from the declared hosts by a `go generate` directive in `internal/surface/cli`, so adding a host's page and declaring the host changes no hand-written page. docs-lint, given by the CLI the registry's host names and each host's `harness/*` rule id (the core lint package cannot read the registry), admits a declared host's own `harness/*` name in that host's page in the folder, with no allow comment, and still reports any other harness name there; each adoption intent adds its host's `harness/*` rule with its page.

### Refusing a hook command with no host (criteria 59, 60)

Step 7 refuses a hook command that names no `--host` as an undeclared one is: exit 1 with one stderr line naming the declared hosts, and exit 2 on the guard's pre-tool event, so a host's shim that leaves `--host` out is held rather than decoded with the reference profile (dcn-2612090405569118). The corpus cases' argv gain the reference host's `--host`, with their stdout, stderr and exit codes unchanged. The step lands only after a release cut carries step 3's shims: an installed plugin's shims run a dogfood build of the default branch, or an `abcd` on PATH, that can be newer than themselves, and a binary refusing their missing `--host` would hold every guarded call on that machine. No host but the reference host is declared before itd-22 ships, so the reference default does no harm meanwhile (dcn-2612090406148976).

### Coordination

itd-22 is reserved for this work. The antigravity runner, itd-2612081252093459, is in review on an open pull request and not yet on the default branch; nothing here waits on it, and the Antigravity plugin intent's edge to it is held by iss-2612090324565967.

## How the Acceptance Criteria are met

1. The manifest holds one entry per command page: step 1.
2. The manifest holds one entry per agent page: step 1.
3. The manifest holds one entry per skill: step 1.
4. The manifest holds one entry per hook event: step 1.
5. The manifest holds one entry per hook matcher token: step 1.
6. The manifest holds one `hook-control` entry per reference shim control: step 1.
7. The manifest holds the `health:guard` entry: step 1.
8. The entries classed control are exactly the guard, question, prompt and shim-control entries and `health:guard`: step 1.
9. The manifest encodes byte-identically twice: step 1.
10. The hook corpus replays equal to its baseline behind profile #1: steps 2 and 3.
11. An undeclared `--host` exits 1 on an event other than the guard's: step 3.
12. An undeclared `--host` exits 2 on the guard's pre-tool event: step 3.
13. The reference host's hook commands pass `--host` naming it: step 3.
14. A supported host missing an entry gives an error naming host and entry: step 4.
15. A command page added with no counterpart on a supported host fails the audit test: step 4.
16. A widened matcher a supported host does not map fails the audit test: step 4.
17. An adopting host's gap is listed on its report: step 4.
18. An adopting host's gap raises no error: step 4.
19. A documented host difference names what the host cannot do: step 4.
20. A documented host difference names its issue id: step 4.
21. A degradation naming no issue is an error: step 4.
22. A degradation whose issue is not in the open ledger is an error: step 4.
23. Any degradation on a host whose policy is none is an error: step 4.
24. A degradation on a control entry of a supported host is an error: step 4.
25. An unmapped artefact on a supported host is an error: step 4.
26. A counterpart whose path is not among the emitted artefacts is an error: step 4.
27. A declared state that differs from the latest record is an error: step 4.
28. A demotion by a record taken on auto is an error: step 4.
29. A degradation policy loosened by a record taken on auto is an error: step 4.
30. A first supported declaration taken on auto is an error: step 4.
31. A first accepted declaration taken on auto is an error: step 4.
32. A host record with no `on_auto` key is an error: step 4.
33. A host record deleted since the default branch is an error: step 4.
34. A host record edited since the default branch is an error: step 4.
35. A host removed from the registry while its latest record is not adopting is an error: step 4.
36. A registered host other than the reference host with no state record is an error: step 4.
37. A counterpart at the MCP rung is reported missing, naming itd-113: step 4.
38. `host-parity` is skipped in a tree with no abcd plugin surface: step 4.
39. The reference and fixture hosts' reports carry the same check ids: step 5.
40. Every check is marked required or informative: step 5.
41. Every check that tests a control entry is marked required: step 5.
42. The corpus through the fixture host's emitted wiring gives the reference host's answers: step 5.
43. A missing binary through a host's shim gives a line saying the guard did not run: step 5.
44. A killed guard through a host's shim holds the call: step 5.
45. A guard exit outside the contract through a host's shim gives a line saying it failed to run: step 5.
46. An `abcd` planted on PATH inside the working tree is not run by a host's shim: step 5.
47. The old home folder through a host's shim holds the call: step 5.
48. A supported host whose required check did not run fails the conformance test: step 5.
49. An adopting host whose required check did not run has it listed as a gap: step 5.
50. A host's guard-health check reports its guard wiring missing: step 5.
51. A live check with no harness is reported not run: step 5.
52. A not-run check counts in neither total: step 5.
53. A session on a host names each accepted convenience degradation's issue: step 5.
54. A session on an adopting host says the host is adopting: step 5.
55. A session on an adopting host names each control it lacks: step 5.
56. Adding a declared host's page changes only the generated list: step 6.
57. A host's page may name its own host: step 6.
58. A host's page naming another harness is reported: step 6.
59. A hook command with no `--host` exits 1 on an event other than the guard's: step 7.
60. A hook command with no `--host` exits 2 on the guard's pre-tool event: step 7.

## Open Questions

_All resolved at planning on 2026-12-09; see the intent's Decisions._

## Footprint

- packages: internal/core/launch, internal/core/parity, internal/core/decisions, internal/core/ahoy, internal/surface/hostprofile, internal/surface/cli, internal/core/lint, hooks, docs/how-to, .abcd/docs-lint.json, Makefile, commands/lint.md, .abcd/development/brief
- tests: TestParityManifest, TestHookCorpusReplaysUnchanged, TestHostRegistry, TestHostParity, TestLintParity, TestParityConformance, TestSessionStartHostNotice, TestHostDocs, TestHookNoHost

## Steps

1. The parity manifest, with hook events, matcher tokens, shim controls and classes
   - criteria: 1 to 9
   - needs: none
   - packages: internal/core/launch/installsurface.go, internal/core/parity, internal/README.md
   - tests: internal/core/launch/installsurface_test.go: a `hooks.json` of two events, one with the matcher `Bash|Write`, yields one entry per event and per token, and every entry the resolver gave before is unchanged. internal/core/parity/manifest_test.go `TestParityManifest*`: over a fixture plugin tree of two commands (one nested), one agent, one skill and that `hooks.json`, the manifest holds exactly those eight ids beside the four `hook-control` ids and `health:guard`; over this repository's tree its counts equal its command pages, agent pages, skills, wired events and matcher tokens, plus the four controls and the health entry; no `hook-command` entry appears; each `hook-control` entry's named oracle test is found in the source tree, and a fixture list naming a test that does not exist fails naming it; the entries classed control are exactly `hook:PreToolUse`, its tokens, `hook:UserPromptSubmit`, the `hook-control` entries and `health:guard`, and a token added to `PreToolUse`'s matcher in the fixture is classed control; two derivations encode byte-identically, under a changed `TZ` and `HOME` too. Each written first and watched fail.
2. The hook corpus and its replay test
   - criteria: 10 (the baseline)
   - needs: none
   - packages: internal/surface/cli/testdata/hookcorpus, internal/surface/cli/hook_corpus_test.go
   - tests: `TestHookCorpusReplaysUnchanged`: every case of every one of the twelve events replays through the CLI's command tree with its recorded stdout, stderr and exit code; a case whose recorded exit code is altered by hand fails, naming the case (the test is shown able to fail). No production code changes in this step.
3. The host profile seam, with no change in behaviour
   - criteria: 10, 11, 12, 13
   - needs: 2
   - packages: internal/surface/hostprofile, internal/surface/cli/cli.go, internal/surface/cli/guard.go, internal/surface/cli/hook_*.go, hooks/hooks.json, hooks/*.sh, .abcd/development/brief/05-internals
   - tests: `TestHookCorpusReplaysUnchanged` passes unchanged after the move. internal/surface/hostprofile/reference_test.go: the reference profile decodes each event's corpus payload into the host-neutral request, carrying the raw tool-input bytes; encodes each answer kind back to the bytes the corpus holds; `DecodeAnswer` after `Encode`, and `Decode` after `EncodeRequest`, each give back what went in for every corpus case; a payload over the 1 MiB cap is refused as today. internal/surface/cli/hook_host_test.go: an undeclared `--host` exits 1 with one stderr line naming the declared hosts on each event but the guard's pre-tool event, and exits 2 on that one; every binary invocation in `hooks/hooks.json` and the shims passes `--host` naming the reference host. The reference shim's existing test files pass unchanged. Each new test written first and watched fail.
4. Hosts, emitters, states, the parity check, `abcd lint parity` and the gate
   - criteria: 14 to 38
   - needs: 1, 3
   - packages: internal/core/parity, internal/core/decisions, internal/surface/hostprofile, internal/core/lint, internal/surface/cli, commands/lint.md, Makefile, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/brief/04-surfaces
   - tests: internal/core/decisions: a record written through `decisions.Record` off auto carries `on_auto: false`, and one on auto `on_auto: true`. internal/core/parity/hosts_test.go: a degradation with an empty statement is refused at declaration; the host-state and host-degradations lines are parsed from records written through the decision writer, past its `<date> — ` prefix, and a record whose text does not open with one is not read as one; the MCP constant reads unwired and its doc comment names itd-113. internal/surface/hostprofile/registry_test.go `TestHostRegistry`: every registered host carries a profile, an emitter and a guard-health check; the reference host's emitter maps every manifest entry of this tree to itself at the native rung and lists no other artefact; a fixture emitter whose host map lacks `Write` returns `missing` for `hook:PreToolUse:Write`. internal/core/parity/check_test.go over a fixture supported host whose policy is `accepted`: one entry unmapped gives one error naming the host and the entry; a counterpart naming a path its emitter did not generate gives an error naming the entry and the path; a degradation on a convenience entry with an open issue gives a documented host difference naming what it cannot do, and one naming the issue id, and no error; one with no issue, and one whose issue sits in `resolved/`, each give an error naming the entry; a degradation with an open issue on `hook:PreToolUse:Bash`, and one on a `hook-control` entry, each give an error naming the entry; an artefact no entry maps to gives an error naming it; a counterpart at the `mcp` rung is reported missing naming itd-113; with policy `none`, the degradation with an open issue gives an error; a declared state other than the latest record's gives an error naming the host; a latest record moving the host from `supported` to `adopting`, one moving it from `none` to `accepted`, a first record declaring it `supported` and a first declaring degradations `accepted`, each marked `on_auto: true`, give an error naming the host, and the same records marked `on_auto: false` give none; a host record with no `on_auto` key gives an error naming the record; over a fixture repository whose default branch holds a host's `supported` record, deleting that record in the working tree, and editing its `on_auto` line, each give an error naming the record, and a fixture repository with no readable merge base and a registered fixture host gives an error saying so; a host whose latest record says `supported`, left out of the registry, gives an error naming it; a registered fixture host with no state record, and one with no degradations record, each give an error naming it; the fixture declared `adopting` by a matching record lists each gap on its report and raises no error. internal/surface/hostprofile `TestHostParity`: over this tree, no finding; with a command page added to a temporary copy of the plugin files and a supported fixture host whose emitter does not map it, the failure names the command; with `PreToolUse`'s matcher widened by `Read` in that copy and a fixture emitter with no `Read` in its map, the failure names `hook:PreToolUse:Read`. internal/surface/cli/lint_parity_test.go `TestLintParity*`: `abcd lint parity --json` emits the lint findings shape with the per-host report beside it and exits 0, 1 or 2 by the findings; bare `abcd lint` includes `host-parity`; in a fixture repository with no abcd plugin surface it lists `host-parity` under `skipped`; the target writes nothing (the tree's snapshot is unchanged). Each written first and watched fail.
5. The conformance tests, the session notice and the report
   - criteria: 39 to 55
   - needs: 3, 4
   - packages: internal/core/parity, internal/core/ahoy, internal/surface/hostprofile, internal/surface/cli
   - tests: internal/surface/cli/parity_conformance_test.go `TestParityConformance*`: the reference host's and the fixture host's reports carry the same check ids; every check is marked required or informative, and `hook-corpus`, `shim-failure`, `guard-health` and `counterparts` are marked required; every corpus case given to the fixture host through its `EncodeRequest` and run through its emitted matcher and shim in a temporary plugin root gives, read back through `DecodeAnswer`, the reference host's answer; a fixture emitter whose matcher omits `Write` fails the `Write` cases by name; the five `shim-failure` cases pass through the reference shim and the fixture host's shim alike, and a fixture shim that maps a missing binary to a silent allow fails the missing-binary case by name, one that maps a killed guard to an allow fails the killed-guard case, and one that resolves `abcd` by plain PATH lookup runs the planted binary and fails that case; the fixture host's guard-health check reports healthy over its emitted plugin and unhealthy, naming the host, with the guard wiring taken out; a fixture host declared `supported` whose `hook-corpus` check is made not to run fails the test naming the host and the check, and the same host declared `adopting` lists it as a gap and passes; a check declared live, with the fixture harness absent from PATH, is reported `not-run`; that check counts in neither the passed nor the failed total; `abcd lint parity --json` names `hook-corpus`, `shim-failure` and `guard-health` as run by the test suite. internal/surface/cli/hook_session_host_test.go `TestSessionStartHostNotice*`: the session-start hook run with `--host` for a fixture supported host with an accepted convenience degradation prints one line naming the entry, what the host cannot do and the issue id; for the fixture declared `adopting`, it prints a line saying the host is adopting and one naming each control entry the host lacks; for the reference host it prints neither. Each written first and watched fail.
6. The host-neutral docs skeleton
   - criteria: 56, 57, 58
   - needs: 4
   - packages: docs/how-to/install.md, docs/how-to/hosts, internal/surface/cli (the generator), internal/core/lint (docs-lint's host scope), .abcd/docs-lint.json
   - tests: internal/core/lint/host_docs_test.go `TestHostDocs*`: in a temporary copy of `docs/`, adding a fixture host's page and declaring the host, then running the generator, changes only the generated block in `install.md`; a page in the per-host folder naming its own declared host gives no `harness/*` finding; the same page naming another harness gives that harness's finding; a page outside the folder naming any harness gives the finding it gives today. The site render gate passes over the moved page. Each written first and watched fail.
7. Refuse a hook command with no host, after a release cut carries step 3's shims
   - criteria: 59, 60
   - needs: 3, 5
   - packages: internal/surface/hostprofile, internal/surface/cli, internal/surface/cli/testdata/hookcorpus
   - tests: internal/surface/cli/hook_host_test.go `TestHookNoHost*`: a hook command with no `--host` exits 1 with one stderr line naming the declared hosts on each event but the guard's pre-tool event, and exits 2 on that one. `TestHookCorpusReplaysUnchanged` passes with each case's argv carrying the reference host's `--host` and its recorded stdout, stderr and exit code unchanged. `TestParityConformance*`: a fixture shim that leaves `--host` out fails `hook-corpus`, naming each guard case it now holds. Each written first and watched fail.
