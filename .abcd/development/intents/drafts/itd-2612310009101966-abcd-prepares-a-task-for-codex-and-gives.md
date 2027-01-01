---
id: itd-2612310009101966
slug: abcd-prepares-a-task-for-codex-and-gives
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
refines: [itd-2612261148287517]
origin: researcher-authored
production_mode: hand-written
---

# Start Codex on a task in its own window with one line

## Press Release

> **abcd prepares a task for Codex and gives the person one line that starts it in a window of its own.** abcd writes the task down, makes a separate worktree for it, reserves its issue or intent, and prints the line to paste, of the shape `cd <worktree> && codex <limits> "Read <task file> and do that task."` The person watches Codex work in that window, and Codex's own sandbox limits what it may write. The session that wrote the task reviews and tests the result and lands it as it would any other change. Before the line is run, abcd says plainly that its guard does not judge what Codex runs there, and that whatever Codex reads while it works goes to its provider without abcd's screening, which may include files outside the worktree.
>
> "I wanted Codex to take a task while I watched," said Bob, a staff engineer. "One line to paste, my checkout untouched, and nothing landed until it had been read and tested."

## Why This Matters

A person who has Codex can put it to work today, without waiting for abcd to launch it inside a build. This shape has been used by hand: a task file, a separate worktree, one line, Codex writing, and the session that wrote the task checking the work and making the commit. By hand it also leaves gaps. No record of the run is kept, nothing reserves the work, abcd's guard does not judge what Codex runs, and an instruction such as read only, given in words, is a request and limits nothing.

## Mechanism

We expect this to be safe enough to use because the person is present in the window, Codex's own sandbox limits its writes, and nothing lands before another session has reviewed and tested it. It would be shown wrong if work started this way changed a file outside what the sandbox was set to allow, or if faults reached the default branch that the check before landing missed.

## Scope Conditions

- A person at their own computer, with Codex installed and signed in, who starts the line themselves.
- abcd launches nothing: a Codex builder that abcd starts is itd-2612261148287517.
- dcn-2612241155236475 excludes building by Codex in abcd's own public repository, and this draft does not lift that: until open question 3 is answered, it promises no line there.

## What's In Scope

- The task file, the worktree, the reservation and the one line.
- Saying before the line is run what holds Codex and what does not.
- A record of the hand-over and of what came back.
- The check, the commit and the landing by the session that wrote the task.

## What's Out of Scope

- abcd starting Codex, inside a build or a drain.
- abcd's guard judging Codex's calls.

## Acceptance Criteria

- **Given** an issue or intent to hand to Codex, and the files it will change, **when** the person asks abcd to prepare it, **then** abcd writes the task file, makes a worktree in its own store, reserves the work and prints one line that starts Codex in that worktree.
- **Given** work that someone else holds a reservation on, **when** abcd is asked to prepare it for Codex, **then** it prints no line and names the holder's id.
- **Given** a prepared line, **when** it is read, **then** it limits what Codex may write to the workspace and carries no flag that removes the sandbox or approves every request.
- **Given** a prepared line, **when** abcd shows it, **then** abcd says beside it that its guard will not judge what Codex runs there, and that limits written only in the task are requests.
- **Given** a prepared line, **when** abcd shows it, **then** abcd says before the person runs it that whatever Codex reads while it works goes to its provider without abcd's screening, and that this may include files outside the worktree.
- **Given** work that Codex has left, committed or not, **when** the session that wrote the task takes it up, **then** it reviews and tests the work before it lands, and can make the commit itself where Codex made none.
- **Given** a commit of work Codex wrote, **when** it is read, **then** it discloses that Codex assisted.
- **Given** a hand-over that has finished or been abandoned, **when** the person asks what became of it, **then** abcd shows the task, the worktree, the reservation's end and the commit, or that there is none.

## Prior Art

- [itd-2612261148287517](itd-2612261148287517-a-team-can-have-codex-build-a-change.md): abcd launching Codex as a builder, once a live run shows abcd's guard holding every call. This intent promises no such hold, launches nothing and does not wait for that proof.
- [itd-2612261148296589](itd-2612261148296589-a-team-that-works-in-codex-installs-abcd.md): abcd's plugin inside Codex, which would bring abcd into the window itself.
- [adr-2612100728177286](../../decisions/adrs/2612100728177286-every-runner-abcd-starts-meets-a.md): the fail-closed guard rule binds runners abcd starts, and a line the person runs is not one.
- `commands/build.md`: what a build hands a runner, a brief and a lane whose receipt comes back to the loop. This intent hands over a task file and takes back work in a worktree.

## Open Questions

1. Can Codex commit from a linked worktree under a workspace-write sandbox, given that the repository's git folder lies outside the worktree? In the use seen it left its work uncommitted; whether the sandbox forced that or it was only agreed is not known.
2. Can Codex read a task file that lies outside the worktree, or must the file be inside it?
3. May a person use such a line to have Codex build in a public repository? Settled: the route on which abcd runs Codex is for private repositories (dcn-2612241155236475), with one exception for review, not building: the product thinker may have Codex review changes to abcd's public repository on their own sign-in and computer (dcn-2612261148211457), and a public repository is reviewed only where the person's own settings name it (dcn-2612261148221704). Building in abcd's public repository was not put to the product thinker, so the earlier ruling still holds for that route. Open: whether that ruling reaches a line the person runs themselves.
4. Should abcd pass messages to an open Codex window (`codex queue --thread <id> --message <text>`) and read the answers? Codex keeps the conversation in a file of its own form, which may change.
5. Which way of limiting Codex should the line use, so that reading is limited as well as writing? See dcn-2612161513364218.
6. Who renews the reservation while Codex works in its window? It lapses after two hours unless renewed.
7. May a task with no issue or intent behind it be handed over? Only an issue or an intent can be reserved for it.
8. A worktree can hold Codex settings of its own, under `.codex/` or `.agents/`, and this draft looks only at the options on the printed line. Brief invariant 30 already lists the launch tree among the levels Codex reads, and itd-2612261148287517 says that an untrusted tree loads no project configuration. Trust decides whether the project configuration under `.codex/` loads, but no trust check was found for skills under `.agents/` (dcn-2612161513494061). Two things are therefore open: whether the worktree counts as trusted when a person starts the line there, and, whatever the answer on trust, whether skills under `.agents/` in it load. Neither is known.

## Decomposition

| Part | Type | Home |
|---|---|---|
| preparing the task, the worktree, the reservation and the line; saying what holds Codex; the record; the check before landing | capability | this intent |
| abcd launching Codex as a builder under its guard | capability | itd-2612261148287517, unchanged |
| the fail-closed guard for runners abcd starts | trust rule | adr-2612100728177286, unchanged |
| (none) | stance | none |
| the task file's shape and the record of the hand-over | plumbing | the brief, at planning |

Verdict: FILE-AS-IS, a capability of its own and not a step of itd-2612261148287517, whose promise is a builder that abcd's guard holds; folding this in would let Codex build under that intent without the proof it requires. Typed links: `refines` itd-2612261148287517.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
