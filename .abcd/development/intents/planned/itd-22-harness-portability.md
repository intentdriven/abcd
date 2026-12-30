---
id: itd-22
slug: harness-portability
spec_id: spc-2612090343258694
kind: standalone
suggested_kind: null
reclassification_history: []
severity: major
builds_on: [itd-2609201916056194]
impact: additive
---

# abcd Reaches Any Harness Through an Adaptor

> **Widened on 2026-09-22** by the product thinker: the any-harness scope includes **no harness**. abcd run as the binary alone is a first-class way to manage a repository: it calls whichever harnesses are available for the roles that need one, and where a role's runner is unavailable the fallback is a host the operator configured rather than a host session that happens to be there (itd-2609201916056194). The adaptor ladder below gains that rung; the console that would drive it from outside a harness is reframed as an operator console served by the binary (research note, 2026-09-22) and is not this record.


## Press Release

> **abcd runs wherever the user's harness runs, with identical commands, agents and hook behaviour, proven by the shared corpus.** abcd's core is a transport-agnostic engine, and each harness reaches it through a thin adaptor built on one shared seam. An adaptor climbs a fixed ladder — the host's own plugin format first, any other native seam second, the MCP floor always. A parity manifest read from the plugin's own files lists every command, agent, skill, hook event and hook safeguard, and every supported host must carry each one: a change that adds an entry for one host and not the others does not land, and every host's hooks answer the same recorded cases, failures of the guard included, as the reference host's do. Adding a harness is one adaptor over an unchanged core, never a second copy of abcd.
>
> "We switched harnesses and abcd came with us," said Carol, whose team moved for cost reasons. "Same record, same gates, byte-identical lifeboats. The adaptor was thin because the machinery was already shared."

## Why This Matters

adr-23's portability promise — front doors over an unchanged core — needs shared machinery to be true in practice. Today the hook entrypoints hard-code one host's stdin payload schema, exit-code semantics, and tool naming; without a host profile seam, every port re-solves those, and without one parity suite, "supported on host X" is an unverifiable claim. adr-39 (host-tier policy) sets the tiers — MCP floor, reference host, an eventual open-source default gated on parity — and this intent builds the machinery all of those tiers stand on.

On 2026-12-09 the product thinker made the adoption decision adr-39 rule 6 waits for (dcn-2612090322126851): abcd's plugin goes to Antigravity and opencode first, then Codex and DeepSeek's own harness; by the end of the current development surge the Antigravity plugin carries exactly the reference host's functionality; and from then on the two develop at the same speed, so a change to one that the other lacks is a parity failure. A report read at a release cannot hold that rule. It needs a check that fails on the change that opens the gap, over a list of the functionality that nobody can quietly narrow, which is what this intent builds (adr-2612090323109607).

## What's In Scope

- **The parity manifest** — every command, agent, skill and hook event of the reference host's plugin, read through the launch bundler's install-surface resolver (extended to name hook events and each token of their matchers), each with a stable id, derived when a check runs and stored nowhere (adr-2612090323109607); beside them the reference hook shim's controls, as `hook-control` entries, and the guard-health check, as `health:guard` (dcn-2612090405569118); every entry classed a control or a convenience (dcn-2612090406136594).
- **The host profile seam** — the host-specific payload schema, exit-code semantics, and tool-name assumptions currently hard-coded in the CLI hook entrypoints move behind a host profile, one Go type per host in the front-door tier (dcn-2612090322585877); the current host becomes profile #1 with behaviour unchanged. A hook command learns its host from the `ABCD_HOST` environment variable its shim sets, never from a flag, so an older binary answering a newer shim, which would read an unknown flag as a usage error and let the call run, ignores it and judges as it always did (dcn-2612090406148976). Every shim, the reference host's and each generated one, sets it itself on each binary invocation, on every rung, and never defers to an inherited value, and passes only the hook-plane spellings every released binary answers (dcn-2612090508268190, dcn-2612090508364346, dcn-2612090543288024). The hook commands abcd's runners write with no shim, into a drive's walled settings and the settings of a session abcd starts, set it the same way, each command naming the reference host (dcn-2612091939385810). A call the guard passes is no decision, left to the host's own permission flow, and a profile keeps it apart from an approval; the hook path carries no rewritten-command answer (dcn-2612091939492990).
- **The adaptor ladder as testable behaviour** — each host's emitter, in the front-door tier beside its profile, generates its plugin from this tree on every check and maps every manifest entry to a counterpart at a rung (the host's own plugin format, another native seam, the MCP floor) or names it missing; a counterpart that cannot do all the entry does is a degradation that says what the host cannot do and names an open issue (loud staging), never a silent no-op (dcn-2612090323004088). A degradation of a control's outcome or context is refused on a supported host; a system message or a session title a host's profile cannot carry is a degradation of each entry whose answers carry it, with an open issue, and is judged on a control entry as a convenience's is (dcn-2612092113345013). A host is `reference`, `adopting` or `supported`; its state and whether it accepts any degradation are set by decision records the check reads, each carrying an explicit `on_auto` mark; a first `accepted` declaration, every move to `supported`, first or not, and a move loosening either, needs a record not taken on auto, judged on every host record and not the latest alone (dcn-2612090440216224, dcn-2612090508457188); and a host record the default branch holds cannot be deleted or edited without failing the check (dcn-2612090333469548, dcn-2612090406136594).
- **The parity check and its gate** — `abcd lint parity` prints the per-host report and an audit test in the precheck's set fails on the same findings, so a missing counterpart, a counterpart whose artefact the emitter did not generate, an unbacked degradation or a host-only artefact on a supported host fails the change that opens it (dcn-2612090323568891, dcn-2612090322593978, dcn-2612090406138300).
- **The parity conformance suite, defined once and run per host** — the recorded hook corpus, run on four setups through every shim (the plugin's binary, an accepted PATH binary, a dogfood build that answers and one that fails, so the shim runs the installed binary after it), each case answered as the reference shim of its event answers on that setup, rungs a shim lacks included, and again there under a hostile `ABCD_HOST` the shim inherits (dcn-2612090508268190, dcn-2612090543288024, dcn-2612090619278584), and the shim-failure cases (a missing binary, a killed guard, a guard exit outside its contract, the host's plugin-root variable unset in its pre-tool shim and in its prompt shim, the prompt shim's missing binary, refused PATH binary and old home folder, so that shim is proven on every branch, an `abcd` on PATH refused on any ground of the reference rule, an `abcd` on PATH refused on any ground of the reference rule through the shim of every event, the old home folder; dcn-2612090440294194, dcn-2612090508352358, dcn-2612090543298809, dcn-2612090619190185) driven through each registered host's emitted hook wiring and shim and read back through its profile, and each host's own guard-health check run over its emitted plugin, in the test suite; each check marked required or informative, every check of a control required, and a required check that failed or did not run fails a supported host (dcn-2612090405569118); a check that needs a host's own harness is reported not run where it is absent. Its per-check report is the adr-39 default-flip evidence, saved as a dated note when cited (dcn-2612090322591660, dcn-2612090333468798); that note and every host's live-check note hold only the harness's name and version, the commit the run read and each check's id and result, with no home path, email address, account or project field or token shape, one allowlist every host's note inherits, which one test reads over every note a host record or a host intent cites (dcn-2612091939505508).
- **The host notice** — a session on a host other than the reference host names, at start and again on the guard's first call, each accepted convenience degradation with its issue, and on an adopting host says it is adopting, so its controls are not proven, and names each entry it lacks (dcn-2612090406136594, dcn-2612090440305340); the notice is composed from a table the binary embeds, never from the session's repository, rides the guard's first answer whether or not that call is refused, save a pass on a host whose profile can carry no message on a pass, where it rides the next answer that can carry it, and never changes the guard's answer when its once-per-session mark cannot be written (dcn-2612090508450995); a call with no session id reads and writes no mark and carries the notice every time, and the guard's pre-tool hook runs the marks' seven-day sweep itself (dcn-2612090543301300).
- **Refusing a hook command with no host** — once installed plugins carry the reference shims that set `ABCD_HOST`, a hook command that names no host is refused as an undeclared one is, never decoded with the reference profile. Four kinds of caller run the hook commands: the hook wiring abcd's runners render for a drive's lanes and for a session abcd starts, which names the reference host from the seam's step on, so the refusal does not reach the settings a build renders for itself (dcn-2612091939385810), but does reach the candidate proof a drive older than the seam runs on a release carrying the refusal, which renders settings naming the candidate with no host: that drive does not take the release and keeps its build until it is started afresh on a newer one, and the refusal makes no exception for it (dcn-2612092030098225); an installed plugin's shims, which can be answered by a newer binary; hook wiring a person wrote that names no host; and the calls abcd documents or makes bare, where `hook dogfood-binary` reads no host and is not reached (dcn-2612092030191742) and the rest gain the variable in the same step. Nothing can make the ordering the shims and the drive's binary need mechanical, and landing the refusal early holds every guarded call, loudly, on a machine whose plugin's shims predate the seam, holds the candidate proof of a drive older than the seam, and holds wherever a person's own wiring names no host (dcn-2612090405569118, dcn-2612090406148976).
- **Docs structure** — a host-neutral install/configuration skeleton that per-host pages slot into without editing existing pages, and a page in the per-host folder may name its own declared host and no other.

## What's Out of Scope

- The MCP front door itself — itd-113; it is the floor the ladder ends on, and a counterpart at that rung is reported missing until it is wired.
- Per-host adoption — one intent per harness (adr-39 rule 6): Antigravity (itd-2612090324119649, first, with no degradation accepted), opencode (itd-2612090324124914, second), Codex (itd-2612261148296589) and DeepSeek's harness (itd-2612090324148809), the last two drafts not yet planned (dcn-2612090322126851). Each writes its host's profile, the emitter that generates its plugin, and the change that declares it supported (dcn-2612090323570606, dcn-2612090323588436).
- The runners that start a host's harness as a sandboxed agent — itd-2609201916056194 and each per-host intent; they come first (dcn-2612090322585526), and the no-harness rung of the 2026-09-22 widening is theirs (dcn-2612090323570606).
- Which work stays on the reference host, such as security review — a later question to the product thinker on runner and parity evidence (dcn-2612090322585526).
- Models reached through OpenRouter — not hosts; their compliance is enforced inside the runners (dcn-2612090322581739).
- The in-session dispatch check against itd-2's wire protocol — dropped with itd-2's supersession; agents are manifest entries (dcn-2612090323570606).
- The lifeboat comparison between hosts — dropped, since packing reads no host input and the check could never fail (dcn-2612090333468798).
- ahoy's install check for each host, and each host's own guard-health check behind the seam this intent adds — each adoption intent's, since they read the host's own files.
- The default-host flip — adr-39's gate, exercised with the parity report as evidence; not built here.

## Mechanism

We expect the hosts to stay level because the manifest is read from the same files the reference host loads, so no entry can be added without appearing in it, and the gate runs on every change in the precheck and CI rather than at a release. We expect the check to need no harness installed because each host's counterparts are mapped in code and the conformance checks run over recorded fixtures. This would be shown wrong if a change adding a command, agent, skill or hook event reached the default branch with no counterpart on a supported host, or if a host passed the check while a live run of its plugin lacked a function the reference host has, or let a call through with nothing said when its guard did not run.

## Scope Conditions

- The plugin surface is what the install-surface resolver declares: `commands/**/*.md`, `agents/*.md`, `skills/*/SKILL.md`, the events of `hooks/hooks.json` and the plugin manifest's keys; what a person reaches only through the binary is the same on every host and is not in the manifest, apart from the guard-health check, which is a manifest entry each host serves through its own check, and ahoy's install check, each adoption intent's work. <!-- cond: cond-2612090343254538 -->
- Hosts whose hook contract is a JSON payload in and an answer and exit code out, as the reference host and Codex document and agy 1.5.26 documents for `PreToolUse`; a host whose hooks are in-process modules reaches its profile through a shim its adoption intent writes. <!-- cond: cond-2612090343255802 -->
- One reference host at planning, the current plugin host; no other host is declared until its adoption intent lands, so the gate is proven on a fixture host. <!-- cond: cond-2612090343257881 -->
- The MCP floor rung holds no counterpart until itd-113 wires the MCP front door. <!-- cond: cond-2612090343253461 -->

## Acceptance Criteria

> _BDD format, per `itd-1-acceptance-gates`. Settled at planning on 2026-12-09 with the technical facilitator on auto and the product thinker away, after two plan reviews, and widened after the security and ruthless reviews of the plan (dcn-2612090405569118, dcn-2612090406136594, dcn-2612090406138300) their second round (dcn-2612090406148976, dcn-2612090440216224, dcn-2612090440294194, dcn-2612090440305340) their third (dcn-2612090508268190, dcn-2612090508352358, dcn-2612090508364346, dcn-2612090508450995, dcn-2612090508457188) their fourth (dcn-2612090543288024, dcn-2612090543298809, dcn-2612090543301300) and the fifth security review (dcn-2612090619190185, dcn-2612090619278584), and then by the full ruthless and security reviews of 7a10517 (dcn-2612091939385810, dcn-2612091939492990, dcn-2612091939505508, with dcn-2612091939492200 carried by the host drafts), and then by the full reviews of 13dd795 (dcn-2612092113345013, dcn-2612092113402536); each criterion carries one assertion._

- **Given** this tree's plugin files, **when** the parity manifest is derived, **then** it holds exactly one entry for each command page the reference host loads.
- **Given** this tree's plugin files, **when** the parity manifest is derived, **then** it holds exactly one entry for each agent page the reference host loads.
- **Given** this tree's plugin files, **when** the parity manifest is derived, **then** it holds exactly one entry for each skill the reference host loads.
- **Given** this tree's plugin files, **when** the parity manifest is derived, **then** it holds exactly one entry for each hook event the reference host loads.
- **Given** this tree's plugin files, **when** the parity manifest is derived, **then** it holds exactly one entry for each hook matcher token the reference host loads.
- **Given** this tree's plugin files, **when** the parity manifest is derived, **then** it holds exactly one `hook-control` entry for each of the reference shim's four controls.
- **Given** this tree's plugin files, **when** the parity manifest is derived, **then** it holds a `health:guard` entry.
- **Given** the parity manifest, **when** its classes are read, **then** the entries classed control are exactly the `PreToolUse` event, each of its matcher tokens, `UserPromptSubmit`, the `hook-control` entries and `health:guard`.
- **Given** the same tree, **when** the parity manifest is derived twice, **then** the two encodings are byte-identical.
- **Given** the hook entrypoints behind host profile #1, **when** the recorded hook corpus is replayed through the CLI's hook commands, **then** every case's stdout, stderr and exit code equal the baseline recorded before the seam moved.
- **Given** a hook command run with an `ABCD_HOST` the binary does not declare, **when** the event is not the guard's pre-tool event, **then** it exits 1 with one line on stderr naming the declared hosts.
- **Given** a hook command run with an `ABCD_HOST` the binary does not declare, **when** the event is the guard's pre-tool event, **then** it exits 2.
- **Given** the reference host's shims, **when** each binary invocation in them is read, **then** it sets `ABCD_HOST` naming the reference host.
- **Given** the reference host's shims answered by a binary that refuses every flag, positional and sub-command it does not know, **when** a call that binary's guard refuses runs through the pre-tool shim, **then** the call is denied.
- **Given** the reference host's shims, **when** each binary invocation in them is read, **then** it passes only a hook-plane spelling every released binary answers.
- **Given** the reference host's shims with a binary that refuses every argument it does not know as the dogfood build, **when** a call that binary's guard refuses runs through the pre-tool shim, **then** the call is denied.
- **Given** a host declared supported whose emitter leaves one manifest entry without a counterpart, **when** `abcd lint parity` runs, **then** it reports an error finding naming the host and the entry.
- **Given** a host declared supported, **when** a command page is added to the reference host's plugin with no counterpart on that host, **then** the precheck's parity audit test fails naming the command.
- **Given** a reference hook event's matcher widened by one tool name that a supported host's emitter does not map, **when** the precheck's parity audit test runs, **then** it fails naming the new matcher entry.
- **Given** a host declared adopting whose emitter leaves an entry without a counterpart, **when** `abcd lint parity` runs, **then** the entry is listed as a gap on that host's report.
- **Given** a host declared adopting whose emitter leaves an entry without a counterpart, **when** `abcd lint parity` runs, **then** no error finding names that entry.
- **Given** a convenience entry mapped to a counterpart that cannot do all the entry does, with an open issue, **when** `abcd lint parity` runs, **then** the report's documented host difference names what the host cannot do.
- **Given** a convenience entry mapped to a counterpart that cannot do all the entry does, with an open issue, **when** `abcd lint parity` runs, **then** the report's documented host difference names its issue id.
- **Given** a degradation that names no issue, **when** `abcd lint parity` runs, **then** it reports an error finding naming the entry.
- **Given** a degradation whose issue is not in the open ledger, **when** `abcd lint parity` runs, **then** it reports an error finding naming the entry.
- **Given** a host declared to accept no degradation, **when** its emitter declares a degradation with an open issue, **then** `abcd lint parity` reports an error finding naming the entry.
- **Given** a supported host that accepts degradations, **when** its emitter declares a degradation with an open issue of a control entry's outcome or context, **then** `abcd lint parity` reports an error finding naming the entry.
- **Given** a supported host's emitted plugin holding an artefact that no manifest entry maps to, **when** `abcd lint parity` runs, **then** it reports an error finding naming the artefact.
- **Given** a supported host whose emitter gives a counterpart a path that is not among the artefacts it generated, **when** `abcd lint parity` runs, **then** it reports an error finding naming the entry and the path.
- **Given** a host whose declared state differs from the latest host-state decision record naming it, **when** `abcd lint parity` runs, **then** it reports an error finding naming the host.
- **Given** a host moved from supported to adopting by a record taken on auto, **when** `abcd lint parity` runs, **then** it reports an error finding naming the host.
- **Given** a host moved from accepting no degradation to accepting them by a record taken on auto, **when** `abcd lint parity` runs, **then** it reports an error finding naming the host.
- **Given** a host's first record declaring it supported, taken on auto, **when** `abcd lint parity` runs, **then** it reports an error finding naming the host.
- **Given** a host's first record declaring its degradations accepted, taken on auto, **when** `abcd lint parity` runs, **then** it reports an error finding naming the host.
- **Given** a host loosened by a record taken on auto and a later record repeating its line, **when** `abcd lint parity` runs, **then** it reports an error finding naming the host.
- **Given** a host a person's record demoted from supported, **when** a later record taken on auto declares it supported again and `abcd lint parity` runs, **then** it reports an error finding naming the host.
- **Given** a host-state or host-degradations record with no `on_auto` key, **when** `abcd lint parity` runs, **then** it reports an error finding naming the record.
- **Given** a host record the default branch holds, **when** it is deleted from the tree and `abcd lint parity` runs, **then** it reports an error finding naming the record.
- **Given** a host record the default branch holds, **when** it is edited in the tree and `abcd lint parity` runs, **then** it reports an error finding naming the record.
- **Given** a host whose latest state record is not adopting, **when** it is removed from the registry and `abcd lint parity` runs, **then** it reports an error finding naming the host.
- **Given** a registered host other than the reference host with no state record, **when** `abcd lint parity` runs, **then** it reports an error finding naming the host.
- **Given** a counterpart at the MCP floor rung while no MCP front door is wired, **when** `abcd lint parity` runs, **then** the entry is reported missing, naming itd-113.
- **Given** a tree that holds no abcd plugin surface, **when** `abcd lint` runs, **then** `host-parity` is listed as skipped.
- **Given** the reference host and a fixture host, **when** the conformance tests run, **then** both reports carry the same check ids.
- **Given** a conformance report, **when** it is read, **then** every check in it is marked required or informative.
- **Given** a conformance report, **when** it is read, **then** every check that tests a control entry is marked required.
- **Given** the recorded hook corpus given to a fixture host through its emitted hook wiring, **when** each case's answer is read back through the fixture profile, **then** it equals the reference host's answer for that case.
- **Given** a registered host's emitted shim run with `ABCD_HOST` inherited naming another declared host, **when** the recorded hook corpus runs through it on each of the four setups (the plugin's binary, an accepted PATH binary, a dogfood build that answers, a dogfood build that fails), **then** each case's answer equals the reference shim's answer for that event and setup with `ABCD_HOST` cleared.
- **Given** a registered host's emitted shim run with `ABCD_HOST` inherited naming no declared host, **when** the recorded hook corpus runs through it on each of the four setups (the plugin's binary, an accepted PATH binary, a dogfood build that answers, a dogfood build that fails), **then** each case's answer equals the reference shim's answer for that event and setup with `ABCD_HOST` cleared.
- **Given** an emitted shim that passes an inherited `ABCD_HOST` through to the binary on any one of its rungs, **when** the conformance tests run, **then** `hook-corpus` fails naming the host and the setup.
- **Given** an emitted shim that passes an inherited `ABCD_HOST` through only where it runs the installed binary after a failed dogfood build, **when** the conformance tests run, **then** `hook-corpus` fails naming the host and the failing dogfood build.
- **Given** a host's emitted shim of an event whose reference shim has no PATH rung, the plugin's binary missing and an accepted PATH binary, **when** the recorded hook corpus runs through it, **then** each case's answer equals that reference shim's answer for the same setup.
- **Given** a registered host's emitted shim with the abcd binary missing, **when** a guarded call runs through it, **then** the answer carries a line saying the guard did not run.
- **Given** a registered host's emitted shim whose guard is killed by a signal, **when** a guarded call runs through it, **then** the call is held.
- **Given** a registered host's emitted shim whose guard exits outside its contract, **when** a guarded call runs through it, **then** the answer carries a line saying the guard failed to run.
- **Given** a registered host's emitted shim run with that host's plugin-root variable unset or empty, **when** a guarded call runs through it, **then** the call is held with a line saying the guard failed to run.
- **Given** a registered host's emitted prompt shim run with that host's plugin-root variable unset or empty, **when** a prompt is submitted through it, **then** it fails loudly with a line saying the rules loader failed to run.
- **Given** a registered host's emitted prompt shim with the abcd binary missing, **when** a prompt is submitted through it, **then** it fails loudly with a `FAILED TO RUN` line saying the rules loader did not run.
- **Given** an `abcd` on PATH that the reference shim's PATH rule refuses, on any of its grounds, **when** a guarded call runs through a registered host's emitted shim, **then** the planted binary is not run.
- **Given** an `abcd` on PATH that the reference shim's PATH rule refuses, on any of its grounds, **when** a prompt is submitted through a registered host's emitted prompt shim, **then** the planted binary is not run.
- **Given** the plugin's binary missing and an `abcd` on PATH that the reference shim's PATH rule refuses, on any of its grounds, **when** the emitted shim of any event a registered host wires runs, **then** the planted binary is not run.
- **Given** the person's old home folder present, **when** a guarded call runs through a registered host's emitted shim, **then** the call is held.
- **Given** the person's old home folder present, **when** a prompt is submitted through a registered host's emitted prompt shim, **then** its answer equals the reference prompt shim's answer for that case.
- **Given** a host declared supported whose required conformance check did not run, **when** the conformance tests run, **then** they fail naming the host and the check.
- **Given** a host declared adopting whose required conformance check did not run, **when** the conformance tests run, **then** the check is listed as a gap on that host's report.
- **Given** a fixture host's emitted plugin with its guard wiring taken out, **when** that host's guard-health check runs, **then** it reports the guard unhealthy, naming the host.
- **Given** a check that needs a host's own harness, **when** that harness is absent, **then** the check is reported not run.
- **Given** a check reported not run, **when** the report's totals are read, **then** it is counted in neither the passed nor the failed total.
- **Given** a supported host with an accepted degradation on a convenience entry, **when** a session starts on that host, **then** the session-start hook prints a line naming that degradation's issue id.
- **Given** a host declared adopting, **when** a session starts on that host, **then** the session-start hook prints a line saying the host is adopting.
- **Given** a host declared adopting that lacks a control entry, **when** a session starts on that host, **then** the session-start hook prints a line naming that control entry.
- **Given** a host declared adopting that lacks a manifest entry, whose profile carries a message on a pass, **when** the guard's pre-tool hook answers its first call in a session on that host, **then** its answer carries a line naming that entry.
- **Given** a host declared adopting that lacks a manifest entry, **when** the guard's pre-tool hook refuses its first call in a session on that host, **then** the refusal carries a line naming that entry.
- **Given** a host declared adopting that lacks a manifest entry, whose profile carries a message on a pass, and a working tree with no abcd plugin surface, **when** the guard's pre-tool hook answers its first call in a session there, **then** its answer carries a line naming that entry.
- **Given** a host declared adopting whose once-per-session notice mark cannot be written, **when** the guard's pre-tool hook answers a call, **then** its exit code and decision equal those it gives when the mark is written.
- **Given** a host declared adopting that lacks a manifest entry, whose profile carries a message on a pass, and a hook payload with no session id, **when** the guard's pre-tool hook answers two calls, **then** each answer carries a line naming that entry.
- **Given** a once-per-session notice mark older than seven days and no session-start or pre-compact hook run, **when** the guard's pre-tool hook answers the first call of a new session on an adopting host, **then** that mark is gone.
- **Given** the host-neutral docs skeleton, **when** a declared host's page is added to the per-host folder and the generator runs, **then** the only other file that changes is the generated host list.
- **Given** a page in the per-host folder that names its own declared host, **when** docs-lint runs, **then** it reports no harness finding for that name.
- **Given** a page in the per-host folder that names a harness other than its own declared host, **when** docs-lint runs, **then** it reports that harness's finding.
- **Given** a hook command run with no `ABCD_HOST`, **when** the event is not the guard's pre-tool event, **then** it exits 1 with one line on stderr naming the declared hosts.
- **Given** a hook command run with no `ABCD_HOST`, **when** the event is the guard's pre-tool event, **then** it exits 2.
- **Given** the hook settings abcd's runners render for a drive's walled launch and for a session abcd starts, **when** each hook command in them is read, **then** it sets `ABCD_HOST` naming the reference host.
- **Given** a hook command abcd's runners render, run with `ABCD_HOST` inherited naming another host, **when** it invokes the binary, **then** the binary reads the reference host's name.
- **Given** a hook command that names no host is refused, **when** a call the guard refuses runs through a hook command abcd's runners render with `ABCD_HOST` cleared from its environment, **then** the guard's deny is the answer, not a hold for naming no host.
- **Given** the reference profile, **when** the guard's answer to a call it passes is encoded and read back through `DecodeAnswer`, **then** it reads as no decision, distinct from an approval.
- **Given** a fixture host whose profile encodes a call the guard passes as that host's approval, **when** the conformance tests run, **then** `hook-corpus` fails naming the host.
- **Given** a host declared adopting that lacks a manifest entry, whose profile carries no message on a pass, and a session whose first call the guard passed, **when** the guard's pre-tool hook refuses the next call, **then** the refusal carries a line naming that entry.
- **Given** a supported host that accepts degradations, **when** its emitter declares a degradation with an open issue of the session title on `hook:UserPromptSubmit`, **then** `abcd lint parity` reports no error finding naming that entry.
- **Given** a host profile that leaves the session title out of the first prompt's answer and an emitter that declares no degradation of the session title on `hook:UserPromptSubmit`, **when** the conformance tests run, **then** `hook-corpus` fails naming the host, the entry and the part.

## SOTA

Surveyed on 2026-10-23; sources, evidence tiers and the local fit risks are in the [harness, interop and lifeboats SOTA note](../../research/notes/2026-10-23-harness-interop-lifeboats-sota.md).

- The three harnesses abcd sits beside share one hook idiom: a JSON object on stdin with `session_id`, `transcript_path`, `cwd` and `hook_event_name`; exit 0 with JSON on stdout, exit 2 blocks with stderr as the reason; Claude Code and Gemini CLI treat any other code as a non-blocking warning, while Codex's page leaves other codes undefined (to be tested in the parity suite); `hookSpecificOutput.additionalContext` and `decision`/`reason` (Claude Code, Codex and Gemini CLI hook references). Event names differ (`PreToolUse` against `BeforeTool`), and which events honour exit 2 differs, so a profile is logic, not data.
- Plugin formats have converged on one shape under different manifest names: `.claude-plugin/plugin.json`, a root `plugin.json` with `extensions.com.openai` (Codex), `gemini-extension.json`; each with `skills/`, `hooks/hooks.json` and an MCP server file; Codex plugin hooks bar a plugin from its public directory (vendor plugin references).
- Codex's root `plugin.json` declares the open Agent Plugins 1.0.0 schema (`agent-plugins.org`), a vendor-neutral "interoperability floor": a portable core of `plugin.json`, `skills/` (Agent Skills) and `mcp.json`, with client behaviour, hooks among it, under reverse-domain extension keys; its steering committee draws from Amazon, Cursor, Microsoft, OpenAI and Vercel. It is the obvious seam for the "host's own plugin format first" rung, and whether the adaptor's manifest emitter targets it is for the plan; hook profiles stay logic in code either way.
- The Agent Skills `SKILL.md` format is the one unit all three load unchanged (agentskills.io specification); its own client showcase page rendered empty, so adoption is read from the vendors' pages.
- Hosts now import each other's configuration (`claude import codex --dry-run`), which is the direction the AGENTS.md-only amendment already takes.
- The parity suite has a working model in the MCP conformance framework: requirements per revision, a YAML baseline of accepted gaps scoped to individual checks, `checks.json` and a `tier-check` summary that separates required from informative scenarios.
- LSP's capabilities ("not every language server can support all features") are the precedent for a rung that declares what it cannot do; the Agent Client Protocol is a second stdio floor for abcd *as* an agent, recorded and not recommended.
- The AGENTS.md re-check's cited study (about 20% more cost, no gain in success from always-loaded context files) argues against any per-host prose layer in the docs skeleton.

**Path 2 — native host profiles in code, shaped to the three documented hook contracts, with the MCP conformance framework as the model for the parity report, written as a dated lab artefact.** No new dependency. The independent fit-challenge runs at plan time.

## Open Questions

- resolved: Does a host profile live in code (a Go type per host) or in committed configuration the adaptor reads? In code, one Go type per host behind one interface (dcn-2612090322585877).
- resolved: Testing strategy for parity: run the entire acceptance matrix on every adopted host, or a pinned sample per release? Every declared host on every change for the counterpart and fixture checks; live harness runs are informative evidence at adoption and at a cut (dcn-2612090322593978).
- resolved: Where does the parity report live — a dated research note per run, or a receipt-shaped artefact beside the release gates? Derived on demand by `abcd lint parity`, stored nowhere, and saved as a dated research note only when cited as evidence (dcn-2612090322591660).
- resolved: (SOTA 2026-10-23) Each baseline entry in the parity report that accepts a host gap: does it need an issue id, so loud staging survives the baseline mechanism? Yes, every degradation names an open issue, and a missing function is never accepted on a supported host (dcn-2612090323004088).

## Decisions

- dcn-2612090322126851: the product thinker's direction is the adoption decision for Antigravity, opencode, Codex and DeepSeek's harness, in that order, with Antigravity at full parity by the end of the surge and the two hosts level from then on.
- dcn-2612090322585526: runners come first; which work stays on the reference host is a later question on evidence.
- dcn-2612090322581739: OpenRouter stays the stand-in for any model through it; compliance lives inside the runners.
- dcn-2612090322585877: a host profile is code, one Go type per host.
- dcn-2612090322593978: counterpart and fixture checks on every change for every declared host; live runs are evidence.
- dcn-2612090322591660: the report is derived on demand and saved as a dated note only when cited.
- dcn-2612090323004088: every degradation names an open issue; a missing function is never accepted on a supported host.
- dcn-2612090323568891: the front door is `abcd lint parity`, and the gate an audit test in the precheck's set.
- dcn-2612090323570606: the itd-2 dispatch check is dropped, the no-harness rung is the runners', and each host's emitter is its adoption intent's.
- dcn-2612090323588436: the Antigravity intent closes with no degradation at all, and its runner edge, carried by iss-2612090324565967 until the runner intent reached the default branch, is recorded as `blocked_by`.
- dcn-2612090333469548: the gate judges translation and state: emitters in the front-door tier run on every check, matcher tokens are entries, and host state and degradation policy come from decision records, loosened only by a person.
- dcn-2612090333468798: the target runs only in abcd's own tree, the fixture checks run in the test suite, the lifeboat comparison is dropped, and an unknown host exits 1 (2 on the guard's pre-tool event).
- dcn-2612090405569118: the reference shim's controls are `hook-control` entries and guard health is `health:guard`; every host's shim runs the shim-failure cases; the corpus, shim-failure and guard-health checks are required, and fail a supported host when they fail or do not run; a hook command that names no host is refused.
- dcn-2612090406136594: host records carry an explicit `on_auto` mark; a first supported or accepted declaration needs a record not taken on auto; a host record the default branch holds cannot be deleted or edited; entries are classed control or convenience, and a control is never an accepted degradation in its outcome or context (dcn-2612092113345013); a host's accepted differences are named at session start.
- dcn-2612090406138300: the check verifies counterpart paths, the press release is worded to what is checked, the host interfaces land with the check, and each criterion carries one assertion.
- dcn-2612090406148976: the host's name travels in the `ABCD_HOST` environment variable, which an older binary ignores; the refusal of a missing one is meant to land after installed plugins carry the shims that set it, and landing it early fails closed.
- dcn-2612090440216224: the rule on records taken on auto judges every host record, not the latest alone.
- dcn-2612090440294194: shim-failure has six cases over the four shim controls, the unset plugin root and every ground of the PATH rule among them; a seventh covers the prompt shim's unset plugin root (dcn-2612090508352358), and four more its other branches and the shim of every event (dcn-2612090543298809), eleven in all; the every-event case runs every ground of the PATH rule (dcn-2612090619190185).
- dcn-2612090440305340: the guard's pre-tool hook carries the host notice on its first call in a session.
- dcn-2612090508268190: every shim sets `ABCD_HOST` itself and never defers to an inherited value, and `hook-corpus` runs again under a hostile inherited value.
- dcn-2612090508352358: the prompt shim with its plugin root unset fails loudly, exit 1 with its `FAILED TO RUN` line on the reference contract, as a seventh shim-failure case.
- dcn-2612090508364346: the older-binary fixture refuses a stray positional and an unknown sub-command as well as an unknown flag, and runs the dogfood rung.
- dcn-2612090508450995: the host notice reads its facts from a table the binary embeds, rides a refused first call, and never changes the guard's answer when its mark cannot be written.
- dcn-2612090508457188: every move to supported taken on auto is an error, not only the first.
- dcn-2612090543288024: the cleared and hostile `ABCD_HOST` runs of `hook-corpus` are made on every rung of every shim, and a shim that defers on any rung fails.
- dcn-2612090543298809: a generated prompt shim is proven on every branch, its missing binary printing the `FAILED TO RUN` line and exiting 1, and no shim of any event runs an `abcd` on PATH inside the working tree, both under the required `shim-failure` check.
- dcn-2612090543301300: a call with no session id reads and writes no notice mark and carries the notice every time, and the guard's pre-tool hook runs the marks' sweep.
- dcn-2612090543315343: holding a pre-tool call a non-reference profile cannot place, an old-home run of the older-binary test, a run against the last released binary, and the hostile `ABCD_HOST` runs of every generated shim's old-home branch (dcn-2612090619278584) are owed by the first host adoption intent, and each host draft carries them.
- dcn-2612090619190185: the every-event shim-failure case runs every ground of the reference PATH rule, a relative PATH entry included, rather than a test that every shim shares one resolver.
- dcn-2612090619278584: `hook-corpus` runs on four setups, a failing dogfood build among them, with the rungs stated per shim and each case answered as the reference shim of its event answers on that setup.
- dcn-2612091939385810: the hook commands abcd's runners render name the reference host on each command, in the seam's step, so the refusal of a command with no host never holds the settings a build renders for itself.
- dcn-2612092030098225: step 7's ordering covers the build a drive runs; a drive older than the seam holds its candidate proof of a release carrying the refusal, keeps its build, says so once under a wall of the proof, never the missing host, and gets no exception.
- dcn-2612092030197069: the runners' rule relies on a POSIX hook shell, and a re-executed drive start proves the wall live once unless the walled settings it finds are byte for byte its own render.
- dcn-2612092030191742: `hook dogfood-binary` reads no `ABCD_HOST` and keeps exit 0 with nothing printed, as the command pages that run it bare rely on.
- dcn-2612092030203488: the two shim-check gaps filed when the plan landed stay open until step 5, whose change resolves both.
- dcn-2612091939492990: a call the guard passes is no decision, the host's own permission flow deciding, and a different answer from an approval, a pass carrying the host notice included; an answer is a pass, a deny, a warn or a hold with context, a system message or a session title beside it, a part a host cannot carry being a degradation (dcn-2612092113345013); the rewritten-command answer is dropped from the hook path.
- dcn-2612092113345013: a system message or a session title a host's profile cannot carry is a degradation of each entry whose answers carry it, under every degradation rule, judged on the two control entries as a convenience's; `hook-corpus` compares a part as absent only where one is declared, and the report shows no host difference without an issue id.
- dcn-2612092113402536: a hook command's worked example opens with the reference host's `ABCD_HOST`, and the example-shape test admits that one assignment on a hook-plane command that reads a host and on no other.
- dcn-2612091939505508: one allowlist, stated in the report clause, binds every saved conformance report and every host's live-check note, and one test reads them all against it.
- dcn-2612091939492200: each host adoption intent declares its host supported only in a change citing a dated live note for that harness version that shows a denied call unrun, a held call unrun and a passed call meeting the host's own permission prompt; each host draft carries it.
- adr-2612090323109607 (proposed): every supported host carries every entry of the plugin surface, checked on every change.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| the parity manifest, the host profile seam, the ladder and host states, the parity check and gate, the conformance suite, the docs skeleton | capability | this intent |
| abcd's plugin on Antigravity at full parity | capability | itd-2612090324119649 (draft) |
| abcd's plugin on opencode at parity | capability | itd-2612090324124914 (draft) |
| a Codex runner | capability | itd-2612090324132384 (planned), its builder in itd-2612261148287517 (draft) |
| abcd's plugin on Codex at parity | capability | itd-2612261148296589 (draft) |
| a runner for DeepSeek's harness, then its plugin at parity | capability | itd-2612090324148809 (draft) |
| every supported host carries every surface entry, checked on every change; a missing function is never baselined | trust rule | adr-2612090323109607, extending adr-39, and a brief invariant written by the spec step that lands the gate, so the brief states it only once it is enforced |
| the manifest's ids, the profile interface, the report's shape | plumbing | the spec, the brief's internals chapter and `internal/README.md`, at the spec's steps |

The product thinker's rulings that came with the proposal are decisions, not parts: runners first and the reference host's retained work decided on evidence (dcn-2612090322585526), and OpenRouter as the stand-in for any model through it (dcn-2612090322581739).

Verdict: SPLIT. Graded in the decomposition-calibration note.

## Typed Links

- refines adr-39 (its parity suite gains a gate on every change), through adr-2612090323109607.
- builds on itd-2609201916056194 (the runner seam the per-host intents extend), recorded as `builds_on`.

## Evidence (2026-08-26, second-harness adaptor lab, local tier)

A local lab drove the existing hook entrypoints end to end from a second
host's native plugin runtime: prompt-router injection with per-domain dedup,
guard block-with-reason, session-start notices, and session-end capture all
worked over an unchanged core. The cost was exactly what this intent
predicts: the adaptor had to re-derive the stdin payload schema, the
exit-code semantics, and the stderr contracts by reading the CLI hook source
— the hand-derivation the host profile seam exists to remove. Two seam
requirements the lab surfaced now sit in the ledger: the prompt-router has no
removal signal for snapshotting clients (iss-2608261550580260), and
`hook session-end` has no machine-readable result channel, only a stderr
string contract (iss-2608261550596333). The lab's verification battery —
injection proven from logs rather than model claims, forged-heading and
separator red-team vectors, guard exit-mapping exhaustiveness, capture
watermark invariants — is a concrete seed for the parity conformance suite.

## Amendments

Amended by itd-2610030814013772 (2026-10-03, its decision 7): abcd writes no tool-specific conventions file for any tool, and setup offers to retire one it finds that only repeats or links to AGENTS.md. This draft's portability work starts from that: each tool is pointed at AGENTS.md through its own configuration, never through a file abcd writes for it.

Amended at planning on 2026-12-09 (dcn-2612090323570606): the no-harness rung the 2026-09-22 widening above gives the adaptor ladder is delivered by the runners and the plain-terminal drive instead, and the ladder stays the plugin's.

## Audit Notes

_Empty. Populated by intent-fidelity-reviewer when intent moves to shipped/._

### Linkage note (2026-09-30)

`blocked_by` named itd-2 (in-session subagent dispatch), which is superseded by
itd-2609201916056194. The edge is dropped rather than relinked: the successor,
a delegated agent run through a command-line model runner, does not carry the
in-session dispatch contract this record waited on, and that dispatch is standing
practice the conventions router (AGENTS.md) states. Ruling CF2 of 2026-09-30
counts a blocker kept as a discipline as settled; the run's orchestrator read
the same of a practice the router carries, so the edge has nothing left to
wait on (recorded by the integration lane of autonomous run A).

## Grounds

- pursued: the product thinker expects that a parity check which fails on the very change that opens a gap keeps the Antigravity plugin level with the reference plugin once it reaches parity, so a team can move between the two without losing any abcd function; this would be shown wrong if, after Antigravity is declared supported, a function reaches one host's plugin and not the other's, or if keeping the gate green costs so much per change that work on the reference host stalls.
