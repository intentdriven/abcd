---
schema_version: 1
id: "iss-2612111802085221"
slug: "under-facilitator-mode-auto-an-agent"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/ahoy.md"
remedy: "Let abcd decide what each change to the repository's GitHub settings does, by setting the full live state against the full proposed state and checking every difference against a fixed list. Four differences are stricter: a new required check that is known to report; a higher review count that those with access can still meet; a new restriction rule; and a protection from a named set switched on, secret scanning for one. Every other difference loosens or belongs to the person: whatever grants or adds (access, permission, actor, key, bypass, exclusion, allowed item), whatever is swapped or dropped (bypasses and access too), a field abcd does not know, and whatever might block the owner, a landing, a security repair, a scan or the reporting of a vulnerability. With the facilitator on auto abcd applies a change only when all of it is stricter, and otherwise names the other differences and exits 3. It takes the mode from the default branch as fetched, keeps the former state in a lasting place on this computer, reads again just before writing and once after, and changes the mirror together with the setting; a write made through `gh api` is held to the same rules. Tests, failing first, expect exit 3 for a new bypass, a new exclusion, letting Actions approve pull requests, a required check that does not report, and a dropped bypass. The texts named in the note below are rewritten with it, and matrix.spend_cap becomes a run limit that the matrix cap resolver reads as a ceiling."
deferred_after: v0.19.2
deferral_reason: "Put off for v0.19.3 under dcn-2612271228313835. abcd still cannot tell whether a change to GitHub settings tightens or loosens them, nor apply a tightening one itself, and the spending cap has no run limit."
---

Under facilitator.mode auto, an agent still cannot apply a ruleset change in the stricter direction, and the spending cap has no run-time effective value: abcd ahoy remote apply stays the person's in every mode, and abcd implement load limit refuses matrix.spend_cap as not movable yet (the remaining part of dcn-2612111730178396).

## A ruling now covers GitHub's own settings, 25 December 2026

dcn-2612251256027518 lets a session on auto tighten this repository's GitHub settings without asking; loosening them is still for a human. Several texts have not caught up: each reserves such a change to the person, or lets it through only once a person confirms a command. Whoever builds the check rewrites them.

| Text | What in it |
|---|---|
| internal/core/autonomy/question.go | GitHub settings; the apply verb |
| commands/mode.md, commands/guard.md | GitHub settings |
| commands/ahoy.md | `remote apply` |
| .abcd/work/rulesets/README.md | who applies a ruleset |
| internal/surface/cli/guard_settings.go, internal/core/settingsdir/settingsdir.go | GitHub settings |
| .abcd/development/brief/02-constraints/03-invariants.md | invariant 10 |
| .abcd/development/brief/04-surfaces/17-guard.md | GitHub settings; the confirmed apply verb |
| .abcd/development/brief/04-surfaces/01-ahoy.md | confirmation of the remote apply |
| adr-44 | remote settings written only by a verb the user invokes and confirms |

Severity went up to major on this ground: a session that trusts one of these texts still puts on the person's list an act they have said does not belong there.

## Note, 26 December 2026: the texts in the table are rewritten

The change that joins the advisory work to the question check rewrites the texts in the table above: each now states the ruling's one opening, a hand-made change that only tightens, under a grant in the repository's own rules. The row for .abcd/development/brief/04-surfaces/01-ahoy.md needed no change: it speaks of confirming the apply verb, which stays the person's. So the ground on which this record went up to major is met for those texts. What stands is the remedy itself: abcd still cannot tell which way a change goes or apply one, and the spending cap has no run limit.

## Deferral 2026-12-27

Deferred past v0.19.2: Put off for v0.19.3 under dcn-2612271228313835. abcd still cannot tell whether a change to GitHub settings tightens or loosens them, nor apply a tightening one itself, and the spending cap has no run limit.
