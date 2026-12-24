---
id: itd-2612241549284040
slug: one-screen-in-the-terminal-shows-every
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2610030821294016, itd-2611011230226453, itd-2611040344170206]
related_intents: [itd-2612241549300419, itd-2612161516090811, itd-2612141858405723, itd-2612081252093459, itd-2612090324132384, itd-2612161234177016]
related_adrs: [adr-2612100728170293, adr-38]
related_issues: [iss-2612241550446637, iss-2612241550456363]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# One terminal screen shows and sets up the services and tools abcd can use

## Press Release

> **One screen in the terminal shows every service and tool abcd can use, and sets them up.** A person types `abcd ahoy connect` and sees their servers, their API keys and their subscriptions: which are ready, which need something, and what each has used. A second view lists the command line tools those services rest on, with the version that is installed and the latest one known, and the command that installs or updates each. From there they connect another service, replace a key, set a weekly limit, or switch to another subscription. Changes wait on the screen until the person says yes, and a key is never shown.

> Nia, a technical facilitator (they/them), has two Claude subscriptions, a Vertex key and a server on their own network. One is used up on a Thursday. They open the screen, see which run waits and until when, switch to the other subscription, and go back to work.

## Why This Matters

A person who runs abcd on more than one service has no place that shows them all. `abcd ahoy connect` sets up one API provider at a time (itd-2610030821294016) and lists nothing. A subscription's sign-in lives in a tool of its own, a weekly limit in a settings file, a profile in a folder, and whether a needed tool is installed is found out when a run fails.

Only the person may switch subscription, name a key to fall back on, or raise what a key may spend (adr-2612100728170293, dcn-2612241412591208). A rule that leaves an act to the person needs a place where the person can do it in a minute, or work stands still for no good reason.

The person tried a working mock of this screen in the terminal over eleven rounds on 24 December 2026, with sample settings, and corrected it each time (lab `lab-261224113850-f91144f`). What follows is what that mock settled.

## Mechanism

We expect a person to sort out a service that stops their work without opening a settings file, because everything that can stand in the way (a sign-in, a refused key, a missing tool, a used-up limit) is already known to abcd or to the tool, and one screen can name it beside the act that ends it. This would be shown wrong if people still edit the settings file by hand for an act the screen offers, or if a run is found waiting for something the screen did not name.

## Scope Conditions

- At a terminal, on macOS and Linux. In a host session, or where the output is not a terminal, the same facts come as plain text or JSON and nothing can be changed.
- Services a person holds on this computer account. The screen reads what this account can see and never another account's.
- The kinds of service abcd has a runner or an adapter for. One that abcd cannot use yet is listed only when it is set up, and says what it cannot do.
- Subscriptions whose tool can be given a separate sign-in for each, as the profiles of itd-2611040344170206 need.

## Acceptance Criteria

The first step, which only reads:

- **Given** services and tools set up on this computer, **when** a person types `abcd ahoy connect` at a terminal, **then** the screen lists servers, API keys and subscriptions under those three headings, each with its state and at most one fact, and a second view lists the tools with the version installed.
- **Given** a service whose key is stored, **when** any view, the JSON form or an error shows it, **then** it says that a key is there and where it is kept, and never any part of the key, a project's id, or who a sign-in belongs to.
- **Given** a service that rests on a tool that is missing, too old or newer than abcd has tested, **when** it is listed, **then** it is not called ready, and the line names the tool and what cannot run until that is sorted.
- **Given** at least one service or tool that needs the person, **when** the screen opens, **then** its first row counts them, and choosing it lists each with the act that sorts it; **given** none, **then** the row is not there.
- **Given** a drive that is running, **when** the screen or its JSON form is read, **then** it names the subscription or key each role is on, and what happens at its limit: it waits, it waits for the person's yes, or it moves to the key they named.
- **Given** a run that waits at a limit, **when** the screen is open, **then** it says which run waits, for what, and until when where the service reports a time.
- **Given** the screen is opened, **when** nothing else is pressed, **then** no network connection is made; the latest version of a tool and the models of a service show when they were last read, and one key reads them again.
- **Given** a host session, **when** `/abcd:ahoy` is asked about services, **then** the page relays the same facts from the JSON form and names the command to type in a terminal; it changes nothing.

The later steps, which write:

- **Given** the screen, **when** a person connects a service, **then** the steps ask only what that kind of service needs, check it once before it is saved, and leave nothing behind when the check fails or they go back.
- **Given** a change to an existing service, **when** the person makes it, **then** it is marked as changed, the screen says what it was before, and nothing is written until they press the save key and then yes; leaving with changes says that they will be lost.
- **Given** the person's yes, **when** abcd saves, **then** it writes only `~/.abcd.noindex/config.json` and the stores the credential and profile commands already own, keeps the file as it was beside it, and refuses to write over a file that changed since the screen read it.
- **Given** two subscriptions of one vendor, **when** the person switches, **then** new work uses the one they chose and work already begun stays where it is, unless their setting to move all work along is on; no other act of abcd's moves work between subscriptions.
- **Given** a subscription that is used up and a key the person named for it, **when** their setting to move by itself is off, which it is unless they turn it on, **then** the run waits and the screen offers the move for their yes; **when** it is on, **then** the run goes on with that key within its limit and the run record names the move.
- **Given** a helper that broke for a reason other than a limit, **when** another subscription could take over, **then** it does so only where the person has approved that subscription on its page, and the page shows and withdraws that approval.
- **Given** a raised limit or a new key saved while a run is going, **when** the save is done, **then** the screen says that this run keeps the settings it started with and gives the command that restarts it.
- **Given** a tool that is missing or too old, **when** the person opens it, **then** the screen shows the command that installs or updates it and runs nothing.

## Decomposition

Hand-run table, 2026-12-24, for this intent and itd-2612241549300419 together. The routing was made by the technical facilitator on auto and waits for the person's confirmation.

| Part | Type | Home |
| --- | --- | --- |
| See and set up services and tools on one terminal screen | capability | this intent |
| See and set which model each agent runs on, on one terminal screen | capability | itd-2612241549300419 |
| A class for each role and each kind of run, and the read view of the effective table | capability | itd-2612100728152309, which owns the settings both screens draw |
| Several sign-ins of one vendor, each a profile | capability | itd-2611040344170206 |
| What a key may spend, and the ledger that holds it | capability | itd-2611011230226453 |
| Only the person moves work between subscriptions | trust rule | dcn-2612241412591208 and dcn-2612241549285141; the ADR and the invariant are owed (iss-2612241550456363) |
| Only the person's own file makes a route spend money | trust rule | adr-2612100728170293, in force |
| One look for every abcd screen | stance | itd-2612141858405723, with the conflict of iss-2612241550446637 |
| Where each setting is kept | plumbing | the brief's configuration chapter, at planning |

Verdict: SPLIT. Typed links: refines itd-2610030821294016, whose wizard becomes one path through this screen; builds on itd-2611011230226453 and itd-2611040344170206. No reversal flagged against an invariant. Advisory: dcn-2612161515497836 ruled that the command line gives basic information for now and the full guidance comes in a later web interface or native app; the person has since asked for this fuller terminal screen themselves.

## Decisions

- Every choice the person made on the mock is carried by the criteria above; the mock's own files stay in the lab.
- How work recovers after a limit follows dcn-2612241549285141. Its answers bind the writing steps once the person has marked it reviewed.
- The order, the split in two and the command's name are the technical facilitator's (dcn-2612241550434830).
- A page in the browser with the same content is not part of this intent. The person set it aside.

## What's Out of Scope

- Making a service usable. The runner for each comes from its own intent: Codex from itd-2612090324132384, Gemini through Antigravity from itd-2612081252093459.
- Installing or updating a tool. The screen shows the command.
- Choosing a model, a class or an agent: itd-2612241549300419.
- Any switch, fallback or restart that the person did not set or do themselves.

## Open Questions

_All resolved on 2026-12-24, by dcn-2612241549285141 and dcn-2612241550434830._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
