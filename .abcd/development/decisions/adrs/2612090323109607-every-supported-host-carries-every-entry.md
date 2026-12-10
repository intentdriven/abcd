---
id: adr-2612090323109607
slug: every-supported-host-carries-every-entry
status: proposed
date: 2026-12-09
supersedes: null
superseded_by: null
related_intents: [itd-22, itd-113]
related_rfcs: []
related_adrs: [adr-23, adr-39]
---

# ADR-2612090323109607: Every supported host carries every entry of abcd's plugin surface, checked on every change

## Context

[adr-39](0039-host-tier-policy.md) sets the host tiers: the MCP front door as
the floor, the current plugin host as the reference implementation, an
adaptor ladder per host, and one parity conformance suite whose passing is the
only ground for writing "supports host X" in the present tense. It says what
the suite proves and leaves open when it runs and what it fails on.

On 2026-12-09 the product thinker's direction, relayed to the planning of
itd-22, made that question binding (dcn-2612090322126851): abcd's plugin goes to
Antigravity and opencode first, then Codex and DeepSeek's own harness; by the
end of the current development surge an Antigravity plugin carries exactly the
reference host's functionality; and from then on the two develop at the same
speed, so a change to one that the other lacks is a parity failure.

A suite run at a release, or a report written by hand, cannot hold that rule:
a command added on a Tuesday would merge with no counterpart and be found, at
best, at the next cut. The rule needs a failure on the change that opens the
gap, and a definition of "the functionality" that no one can quietly narrow.

The plugin surface already has one resolver: the launch bundler's
install-surface resolver (`internal/core/launch/installsurface.go`) reads what
a harness would register from the reference host's files (`commands/**/*.md`,
`agents/*.md`, `skills/*/SKILL.md`, `hooks/hooks.json` and the manifest's keys).

## Decision

We will hold every supported host to the reference host's plugin surface
mechanically, on every change.

1. **The parity manifest is derived, never written.** It is the list of
   entries the install-surface resolver declares: every command, every agent,
   every skill, every hook event and every token of a hook event's matcher,
   each with a stable id. It is computed when a check runs and is stored
   nowhere, so an entry cannot be added to the reference host, nor a matcher
   widened, without the change appearing in it. Beside those it holds the
   reference hook shim's controls, one `hook-control` entry each (a killed
   guard holds the call, a guard that failed to run says so, an `abcd` on PATH
   inside the tree or writable by others is refused, the old-home stop), and
   the guard-health check, `health:guard`; a shim's behaviour cannot be read
   from the plugin files, so these are a fixed list, each naming the reference
   shim test that is its oracle (dcn-2612090405569118). Every entry is classed
   a control (the guard and question-rule hook entries, the prompt hook that
   carries the secret and name rules, the shim controls and guard health) or a
   convenience (dcn-2612090406136594).
2. **Every declared host maps every entry, from what it generates.** A host's
   emitter, in the front-door tier beside its hook profile, generates its
   plugin's artefacts from this tree on every check, so an edited page reaches
   every host in the same change, and gives each manifest entry a counterpart at a rung of adr-39's ladder (the host's own
   plugin format, another native seam, or the MCP floor), or names it missing.
   A counterpart names the artefact that carries it, which must be among the
   artefacts the emitter generated (dcn-2612090406138300). A counterpart that
   cannot do all the entry does is a degradation: it states what the host
   cannot do and names an issue in the open ledger (dcn-2612090323004088). A
   control is never a degradation on a supported host in what makes it a
   control. The control class of the prompt and pre-tool hook entries
   (`hook:UserPromptSubmit`, `hook:PreToolUse`) covers the outcome of their
   answers and the context they add, and nothing beside them: a system
   message or a session title a host's profile cannot carry is a degradation
   the host's emitter declares on each entry whose reference answers carry
   it, held to every rule of a degradation, and on those two entries it is
   judged as a convenience's is (dcn-2612092113345013). Each accepted
   degradation is named in that host's session at start and on its guard's
   first call (dcn-2612090406136594, dcn-2612090440305340). An artefact a host's plugin carries that maps to no
   manifest entry is host-only functionality, and is refused the same way, so
   parity binds in both directions. A host declares whether it accepts any
   degradation; one that accepts none fails on the first
   (dcn-2612090333469548).
3. **A host is in one of three states.** `reference` (the host whose files the
   manifest is read from), `adopting` (its gaps are reported and fail
   nothing), and `supported`. A host's state, and whether it accepts any
   degradation, are each set by a decision record opening with a fixed line
   and carrying an explicit `on_auto` mark, and its declaration must equal the
   latest such record. A host's first accepted declaration, every move to
   supported, first or not, and a move from supported to adopting or from no
   degradation to accepting them, needs a record not taken on auto, judged on
   every host record and not the latest alone (dcn-2612090440216224,
   dcn-2612090508457188); a host record the default branch holds
   cannot be deleted or edited without failing the check
   (dcn-2612090333469548, dcn-2612090406136594). That a record not taken on
   auto was typed by a person is left to the review of the change, which no
   check reads. A host is declared supported only by the change that makes its
   check pass, and only then may a page or a release note say abcd supports it.
4. **A gap on a supported host fails the gate.** A missing counterpart, a
   degradation with no open issue or on a control's outcome or context, or a
   host-only artefact on a supported host fails the precheck's audit tests
   and CI, on the change that opens it. So does a required conformance check that failed or did not run:
   the hook corpus, run through every shim on each rung and on a dogfood build
   that fails, and again there under a hostile inherited `ABCD_HOST`, and the
   shim-failure cases (a missing binary, a killed guard, a guard exit outside
   its contract, the host's plugin-root variable unset in its pre-tool and its
   prompt shim, the prompt shim's missing binary, refused PATH binary and old
   home folder, an `abcd` on PATH refused on any ground of the reference rule,
   an `abcd` on PATH refused on any ground of that rule through every event's
   shim, the old home folder), run through every registered host's emitted
   shims, and the host's own guard-health check (dcn-2612090405569118,
   dcn-2612090440294194, dcn-2612090508268190, dcn-2612090508352358,
   dcn-2612090543288024, dcn-2612090543298809, dcn-2612090619190185,
   dcn-2612090619278584). No baseline admits a missing function on a supported
   host.

These terms bind the build of itd-22 and of every per-host adoption intent now,
and are enforced from the moment itd-22's spec lands its gate; nothing enforces
them yet, and no host other than the reference host is declared.

## Alternatives Considered

- **A parity report at each release cut, read by a person.** Rejected: a gap
  merges and ships unseen until the cut, and the product thinker's same-speed
  rule is about the change, not the release.
- **A hand-maintained list of what each host supports.** Rejected: the list
  and the surface drift apart the first time a command is added, which is
  exactly the failure the rule exists to catch (adr-5, derive don't store).
- **A baseline of accepted gaps, as the MCP conformance framework keeps.**
  Kept only for degradations, each naming an open issue; refused for a missing
  function on a supported host, since a baseline entry there would be the quiet
  pass loud staging forbids.
- **Chosen: a derived manifest, a per-host map, and a gate on every change.**
  The check is cheap because it needs no harness installed; live runs on a
  host's own harness stay evidence beside it (dcn-2612090322593978).

## Consequences

- Adding or changing a command, an agent, a skill or a hook event on the
  reference host means its counterpart on every supported host is generated
  again in the same change, or the change does not pass the gate. Development on a supported host is slower
  per change and never falls behind.
- The reverse holds too: a host cannot grow a function the reference host
  lacks; a function wanted on one host first is added to the surface for all.
- Each per-host adoption intent (adr-39 rule 6) ends by declaring its host
  supported, which is the only way the present-tense claim becomes true.
- A host difference that is real (a host with no counterpart for an event)
  stays visible as a degradation with an open issue for as long as it exists,
  on the report and in that host's session, and only on a convenience or on a
  part of a control's answer beside its outcome and context (dcn-2612092113345013).
- A hook command names its host, in the `ABCD_HOST` environment variable its
  shim sets on each call, never deferring to an inherited value at any site
  (dcn-2612090508268190, dcn-2612090543288024, dcn-2612090619278584), which a binary older than the change ignores rather
  than reading as an unknown flag. The hook commands abcd's runners render with
  no shim, in a drive's walled settings and the settings of a session abcd
  starts, name the reference host the same way, on each command, in the same
  change as the shims (dcn-2612091939385810). Once installed plugins carry the
  reference shims that set it, a command that names none is refused, never
  decoded as the reference host's. That refusal does not reach the settings a
  build renders for itself, which name their host and are answered by that
  build. It does reach the one render answered by another build: a drive
  proving a candidate release writes walled settings naming the candidate, so a
  drive whose build predates the change holds that proof, does not take the
  release and keeps its build until it is started afresh on a newer one; the
  refusal makes no exception for it, and its ordering covers the drive's binary
  as well as the shims (dcn-2612092030098225). Landed early, it holds every
  guarded call, loudly, on a machine whose plugin's shims predate the change,
  and holds hook wiring a person wrote that names no host until it does
  (dcn-2612090406148976).
- The MCP floor rung is declared now and holds no counterpart until itd-113
  wires the MCP front door; a counterpart at that rung before then is reported
  missing.
