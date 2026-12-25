---
id: itd-2612241549284040
slug: one-screen-in-the-terminal-shows-every
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611011230226453, itd-2611040344170206]
refines: [itd-2610030821294016]
related_intents: [itd-2612241549300419, itd-2612100728152309, itd-2612161516090811, itd-2612141858405723, itd-2612081252093459, itd-2612090324132384, itd-2612161234177016]
related_adrs: [adr-2612100728170293, adr-38]
related_issues: [iss-2612241614173264, iss-2612241400117198, iss-2612241400216504, iss-2612241452503456, iss-2612241550446637, iss-2612241550456363]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
held: "Waits for the spending ledger and the Codex reviewer on the default branch; its writing steps also for the new plan of the Antigravity route, for the person's acceptance of dcn-2612241412591208 and dcn-2612241549285141, and, where a switch has to reach a drive, for iss-2612241614173264; the steps that write or use a class's fallback also for the person's acceptance of dcn-2612241550434830"
---

# One terminal screen shows and sets up the services and tools abcd can use

## Press Release

> **One screen in the terminal shows every service and tool abcd can use, and sets them up.** A person types `abcd ahoy connect` and sees their servers, their API keys and their subscriptions: which are ready, which need something, and what abcd has seen each use. A second view lists the command line tools those services rest on, with the version that is installed and the latest one known, and the command that installs or updates each. From there they connect another service, replace a key, set a weekly limit, turn a service on or off, or switch to another subscription. Changes wait on the screen until the person says yes, and a key is never shown.

> Nia, a technical facilitator (they/them), has two Claude subscriptions, a Vertex key and a server on their own network. One is used up on a Thursday. They open the screen, see which drive waits and until when, switch to the other subscription, and start the next piece of work there.

## Why This Matters

A person who runs abcd on more than one service has no place that shows them all. `abcd ahoy connect` sets up one API provider at a time (itd-2610030821294016), and `abcd ahoy --providers` lists those providers alone. A subscription's sign-in lives in a tool of its own, a weekly limit in a settings file, a profile in a folder, and whether a needed tool is installed is found out when a run fails.

Only the person may switch subscription, name a key to fall back on, or raise what a key may spend (adr-2612100728170293, dcn-2612241412591208). A rule that leaves an act to the person needs a place where the person can do it in a minute, or work stands still for no good reason.

The person tried a working mock of this screen in the terminal over several rounds on 24 December 2026, with sample settings, and corrected it each time (lab `lab-261224113850-f91144f`). What follows is what that mock settled.

## Mechanism

We expect a person to sort out a service that stops their work without opening a settings file, because everything that can stand in the way (a sign-in, a refused key, a missing tool, a used-up limit) is already known to abcd or to the tool, and one screen can name it beside the act that ends it. This would be shown wrong if people still edit the settings file by hand for an act the screen offers, or if a run is found waiting for something the screen did not name.

## Scope Conditions

- At a terminal, on macOS and Linux. In a host session, or where the output is not a terminal, the same facts come as plain text or JSON and the screen changes nothing; what `abcd ahoy connect` does today with a provider's name, its flags and a piped key stays as it is.
- Services a person holds on this computer account. The screen reads what this account can see and never another account's.
- The kinds of service abcd has a runner or an adapter for. One that abcd cannot use yet is listed only when it is set up, and says what it cannot do.
- The parts of the vendors' terms read so far do not settle whether a person may go on with another subscription at a limit (dcn-2612241412591208). abcd does not judge that; the switch is the person's act, and so is knowing the terms.
- Subscriptions whose tool can be given a separate sign-in for each, as the profiles of itd-2611040344170206 need. To abcd a subscription is such a profile: it reads no account identity, so it cannot tell two profiles signed in to one subscription apart, and the person tells profiles apart by a label they type, shown on their own screen alone: no JSON form, host session or run record holds it.
- How much of a subscription is used is known only for one that a run or a session has used, from what its tool last reported. For any other the screen says that it does not know.

## Acceptance Criteria

The first step, which only reads:

- **Given** services and tools set up on this computer, **when** a person types `abcd ahoy connect` at a terminal, **then** the screen lists servers, API keys and subscriptions in that order, a heading only where it has an entry, each row with its name, its vendor or place, its status (ready, in use, standby, used up, or what is missing) and one short fact, a subscription with the label the person gave it, and a second view lists the tools with the version installed and the latest known.
- **Given** a service whose key is stored, **when** any view, the JSON form or an error shows it, **then** it says that a key is there and where it is kept, and never any part of the key or who a sign-in belongs to; the JSON form and a host session leave out a project's id too.
- **Given** a service that rests on a tool that is missing or too old, **when** it is listed, **then** it is not called ready, and the line names the tool and what cannot run until that is sorted; **given** a tool at a version abcd has not tested, **then** the line says exactly that and does not call it newer.
- **Given** a subscription's page, **when** it is opened, **then** it names the models it serves and says what happens at its limit: work waits, and only the person chooses another subscription; **given** a tool's page, **then** it lists the services that use it, each with its kind (server, API key or subscription); **given** a tool that is missing, **then** its page says what still works without it only once every service that uses it has answered a check.
- **Given** at least one service or tool that cannot be used until the person signs in, replaces a key, or installs or updates a tool, **when** the screen opens, **then** its first row counts them, and choosing it lists each with the act that sorts it; **given** none, **then** the row is not there.
- **Given** a drive that is running, **when** the screen or its JSON form is read, **then** it names the subscription or key each role is on, and says what the drive does at its limit, which today is to wait.
- **Given** a drive that waits at a limit, **when** the screen is open, **then** it says which drive waits, for what, and until when where the service reports a time.
- **Given** the screen is opened, **when** nothing else is pressed, **then** abcd makes no network connection and starts no vendor's tool; sign-ins, versions, models and use are shown as last read, with when that was, and one key in the screen, or a flag without it, reads them again.
- **Given** a host session, **when** `/abcd:ahoy` is asked about services, **then** the page relays the same facts from the JSON form and names the command to type in a terminal; it changes nothing.

The later steps, which write:

- **Given** an agent's session, or a process a run of abcd started, **when** it tries to save from the screen, **then** the checks that guard the person's review mark (`abcd decide --reviewed`) refuse it, nothing is written, and the refusal says that the person does this, whatever the technical facilitator's mode; like those checks it stops a mistake and is no wall (adr-42). The call with a provider's name and a piped key stays open to a script, as today, and sets none of the choices about when work moves.
- **Given** `abcd ahoy connect` called with a provider's name or one of today's setup flags, **when** it runs, **then** it behaves as it does today; called bare at a terminal it opens this screen, and the questions it asks today are the screen's step for connecting a service, within reach from the first step on.
- **Given** the screen, **when** a person connects a service, **then** the first step asks which kind it is and the next ask only what that kind needs, check it once before it is saved, and when the check fails or they go back, take back what they wrote and name anything that stays.
- **Given** a change to an existing service, **when** the person makes it, **then** it is marked as changed, the screen says what it was before, and nothing is written until they press the save key, see every change in one list and say yes, except a key, which is stored at a yes of its own and never waits among the changes; saving goes one step up and does not end the program; leaving asks first, and leaving with changes says that they will be lost.
- **Given** a service that is connected, **when** the person disconnects it, **then** the screen first says which agents use it and what they do afterwards, and names what saving removes for good: for a key, the stored key, unless another service uses the same one; for a subscription, abcd's profile with the sign-in and the saved sessions in it, never the person's own sign-in of that tool.
- **Given** a service with several models, **when** the person opens its models, **then** they can turn each on or off for abcd.
- **Given** the person's yes, **when** abcd saves, **then** it writes only `~/.abcd.noindex/config.json` and the stores `abcd ahoy credential` and `abcd start` already own, keeps the file as it was beside it, and refuses to write over a file that changed since the screen read it.
- **Given** the list of services, **when** the person presses SPACE on one, **then** a service that is on is marked to be turned off, one that is off is marked to be turned on, and a subscription on standby is marked as the one in use; this is the one place where they do that, a service's own page has no line for it, and nothing moves until they save.
- **Given** the subscription in use, **when** the person turns it off and another of the same vendor works, **then** that one is marked as the one in use, which is the person's own switch and not a move by abcd; **given** a service that a class, a class's fallback or an agent needs and that nothing can take over from, or the last service that works, **then** it stays on and the screen says why.
- **Given** a service that is off, **when** abcd starts work or counts what needs the person, **then** it starts nothing on that service and does not count it, the list says that it is off, and work already begun there is handled as at a switch.
- **Given** more than one subscription, **when** the person switches, **then** new work uses the one they chose and work already begun stays where it is, unless their setting to move all work along is on; abcd itself never moves work between subscriptions; an issue let go under a long limit is free for a run on another computer account, which is no move.
- **Given** a subscription that is used up and a class with a fallback, the key and the model the person named for it in itd-2612241549300419, **when** their setting to move by itself is off, which it is unless they turn it on, **then** the run waits and the screen offers the move for their yes; **when** it is on, **then** the run goes on with that key within its limit, the run record names the move, and the run goes back to the subscription once that is back, with no new yes.
- **Given** an agent whose run broke for a reason other than a limit, **when** something else could take over, **then** with the technical facilitator on auto a configured API key does so by itself only where abcd can tell that the failure is no limit; otherwise the run waits, and the screen offers the key or another subscription for the person's yes; a host session that may be on the same subscription is the case of iss-2612241452503456.
- **Given** a drive that is running and changes whose saving ends it before its next stage, as `commands/drain.md` has it for most settings, **when** the list of changes is shown, **then** it names that drive before the yes, and after the save the screen gives the command that starts it again; a switch by hand must not end a drive, and how it reaches one is iss-2612241614173264.
- **Given** a setting that a repository's file sets as well, **when** the person changes it here, **then** the screen names that file and says that the change does not apply in that repository.
- **Given** a tool that is missing or too old, **when** the person opens it, **then** the screen shows the command that installs or updates it and runs nothing.

## Decomposition

Hand-run table, 2026-12-24, for this intent and itd-2612241549300419 together. The routing was made by the technical facilitator on auto and waits for the person's confirmation.

| Part | Type | Home |
| --- | --- | --- |
| See and set up services and tools on one terminal screen | capability | this intent |
| See and set which model each agent runs on, on one terminal screen | capability | itd-2612241549300419 |
| A class for each role and each kind of run, and the read view of the effective table | capability | itd-2612100728152309, which owns the settings both screens draw |
| Several sign-ins of one vendor, each a profile | capability | itd-2611040344170206 |
| What a key may spend, the ledger that holds it, and the second key for a key at its cap | capability | itd-2611011230226453; until it lands, the weekly limit `abcd ahoy connect` sets today |
| Only the person moves work between subscriptions | trust rule | dcn-2612241412591208 and dcn-2612241549285141; the ADR and the invariant are owed (iss-2612241550456363), and so is a home for the two settings that say when work moves (dcn-2612241550434830) |
| Only the person's own file makes a route spend money | trust rule | brief invariant 33, and adr-2612100728170293, proposed |
| One look for every abcd screen | stance | itd-2612141858405723, with the conflict of iss-2612241550446637 |
| Where each setting is kept | plumbing | the brief's configuration chapter, at planning |

Verdict: SPLIT. Typed links: refines itd-2610030821294016, whose questions become one path through this screen; builds on itd-2611011230226453 and itd-2611040344170206. No reversal flagged against an invariant. Advisory: dcn-2612161515497836 ruled that the command line gives basic information for now and that the full guidance most likely belongs in a later web interface or native app; the person has since asked for this fuller terminal screen themselves.

## Decisions

- The criteria carry what the person settled on the mock about what the screen does. How it looks (the lit name, the blank lines, the columns) is in the lab's notes and goes into the spec, under the one look of itd-2612141858405723.
- Turning services on and off in the list, and no longer switching on a subscription's own page, is what the person asked for in the last round of the mock on 24 December. Whether a service is off has no key yet: for a subscription it goes into itd-2611040344170206, for a key or a server into itd-2612100728152309, each by an amendment before the step that writes it (dcn-2612241550434830).
- How work recovers after a limit follows dcn-2612241549285141. Its answers bind the writing steps once the person has marked it accepted. The screen shows and sets what they need; how a run waits, goes on after a new sign-in, takes what is back first, or starts again after a restart of the computer (answers 1, 3, 4 and 7) belongs to the runs, in itd-2611040344170206, and for a new sign-in in iss-2612241400093252.
- The first real version holds this screen and that of itd-2612241549300419, both able to write (dcn-2612241550434830); the steps that only read land before it.
- The order, the split in two and the command's name are the technical facilitator's (dcn-2612241550434830).
- A page in the browser with the same content is not part of this intent. The person set it aside for now.

## What's Out of Scope

- Making a service usable. The runner for each comes from its own intent: Codex from itd-2612090324132384, Gemini through Antigravity from itd-2612081252093459.
- Installing or updating a tool. The screen shows the command.
- Choosing a model, a class or an agent: itd-2612241549300419.
- Any switch, fallback or restart that the person did not set or do themselves.
- The order in which abcd uses several subscriptions of one vendor: until the person says more, it uses the one they switched to.

## Open Questions

_All resolved on 2026-12-24, by dcn-2612241549285141 and dcn-2612241550434830. The shape of the fallback is a proposal there and waits for the person. How a switch reaches work that waits is not settled here: it has its own record, iss-2612241614173264, and the steps that need it wait for that._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
