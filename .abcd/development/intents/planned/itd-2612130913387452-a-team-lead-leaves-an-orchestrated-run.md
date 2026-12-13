---
id: itd-2612130913387452
slug: a-team-lead-leaves-an-orchestrated-run
spec_id: spc-2612130914390446
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2610170638184486, itd-2609201916151817]
severity: minor
origin: researcher-authored
production_mode: hand-written
impact: additive
---

# A run keeps one local state that any session picks up from

## Press Release

> A team lead leaves an orchestrated run overnight with three lanes building, two reviews owed and a release waiting on a tag. Next morning a fresh session, or the same one after compaction, runs abcd handover and sees the whole run on one screen: each lane's branch, head and next gate read live from git and the forge, what the run is waiting on, and the newest handover. No one wrote a NEXT.md or a plan file by hand. The run's manifest was declared by a command at the start, each session appended one handover entry through a command before it ended, and every entry points at the record, commit or local file it rests on, by id or store-relative handle with a digest, so the session-start check names any pointer that has moved, changed or gone. Nothing of it is committed or published; others still see progress only through the fixed-form announcements.

## Why This Matters

Long runs already lose state across compaction and session changes, and every repository abcd manages ends up with its own hand-kept NEXT.md, plan and state files that drift, get overwritten unread, and are never checked (iss-2610090747102654, iss-2610090643232149). The run manifest and handover block two open issues ask for (iss-2609211105021406, iss-2609240648533996) and the handover store a third asks for (iss-2610121528179959) are one need: a run's state written by commands, kept where a removed worktree cannot take it, and read back whole by whichever session comes next. The ideate verdict on this idea (dcn-2612130913221167) reframed it into this shape: one schema with three parts and a derived view, local only.

## Mechanism

We expect sessions to stop forgetting because every part is written by a command at a moment abcd already sees (the run's start, a session's end) and read back by the session-start hook, which also fires on the session that follows a compaction, while everything that changes on its own (worktrees, heads, PRs, reservations) is read live rather than copied, so there is nothing hand-kept to go stale; a digest on each pointer turns a moved or changed file into a named finding instead of a silent gap.

## Scope Conditions

- Runs orchestrated from one account on one machine; a run handed to another account goes through the lifeboat. <!-- cond: cond-2612130914390217 -->
- Any repository abcd manages, not abcd alone: nothing in the schema names abcd's own paths or verbs. <!-- cond: cond-2612130914395153 -->
- Hosts that fire a session-start hook, including after a compaction; a host without one reads the view only when asked. <!-- cond: cond-2612130914390583 -->

## Acceptance Criteria

- Given a repository abcd manages with no active run, when a session runs `abcd handover start "<goal>"` with lanes declared, then a manifest is written under `~/.abcd.noindex/runs/<root-sha>/<run-id>/` holding the goal, lanes (branch, base, records), roles and models, the gate ladder, waits, person-only acts and the stop list, and no worktree path, head or PR number.
- Given an active run for the checkout, when a session runs `abcd handover start` again, then it is refused naming the active run; and when it runs `abcd handover end`, then the run is marked ended and no later view or session start shows it.
- Given an active run, when its lanes or waits change through `abcd handover lane add|retire` or `abcd handover wait add|clear`, then the manifest changes and one line naming the change is appended to the run's change log.
- Given an active run, when a session runs `abcd handover` (bare), then it prints each lane's branch, head, PR and next gate (the first gate in the ladder whose declared receipt kind or record the lane's head does not yet hold, each ladder entry naming that kind), read live from git, the forge and the receipts, the run's waits, the newest handover entry and a pointer summary, and writes nothing.
- Given a session ending, when it runs `abcd handover write` with what it did, what is next and its references, then one line is appended to `handover.jsonl`, never rewriting an earlier line, and each reference is stored as `rec:`, `commit:`, `scratch:` or `store:` with a sha256 where it names a file.
- Given a reference or a free-text field that holds an absolute path, a home path, an embargoed record id, or a pointer whose resolved path (after symlinks) is outside the run's own roots or inside an embargo store, when `abcd handover write`, `start`, `lane add` or `wait add` is given it, then the write is refused naming the field and nothing is written; in free text a field is refused when it contains the caller's resolved home directory, `.abcd.noindex` or `worktrees/` followed by forty hex digits and `/embargo`, anywhere; otherwise it is split into tokens at whitespace, quotes, backticks, brackets, parentheses, commas and `=`, and a token is refused when it starts with `~` or `$` not followed by a digit, when it starts with a scheme (letters, digits, `+`, `-` and `.`) followed by `:/` other than `http` or `https` compared without case, when it starts with a drive letter followed by `:\` or `:/`, when it starts with `/` and is not a slash-command name (`/name` or `/name:verb`, one segment, no dot), or when it holds a `..` segment; an `http:` or `https:` URL, a slash-command name such as `/abcd:launch`, a repository-relative path, `~10` and `$5` pass.
- Given a pointer whose file has moved, changed or gone since it was noted, when a session starts (including the session after a compaction), then the session-start context names that pointer and what changed, and presents manifest and handover text as quoted data, each field cut at its length bound, within the context budget.
- Given a checklist item or implement run state changed after `handover start`, when the view is printed, then it shows the change and the run store holds no copy of it.
- Given a run store path inside a working tree, when any `abcd handover` writer is called, then it is refused and nothing is written.

## Open Questions

_None recorded yet._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the person asked to build it after the ideate verdict reframed it; we expect a session that starts or compacts mid-run to resume from abcd handover alone without reading any hand-kept file, and a run that still needs a NEXT.md or state file by hand to resume would show it wrong
