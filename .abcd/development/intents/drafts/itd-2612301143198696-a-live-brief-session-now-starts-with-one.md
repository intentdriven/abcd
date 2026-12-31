---
id: itd-2612301143198696
slug: a-live-brief-session-now-starts-with-one
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
refines: [itd-2610091016262335]
origin: researcher-authored
production_mode: hand-written
related_intents: [itd-2610091016262335, itd-2612141858405723]
related_adrs: [adr-2610161400542916, adr-2610032150581128, adr-2612301145285541]
---

# A live brief session starts with one command

## Press Release

> A live brief session now starts with one command. abcd checks what is still missing, explains each step in plain words, says how many are left, does what it can itself, and gives you a link that already works.
>
> "I ran one command, did what each step asked, and the link I sent my team opened," said Iris, a product thinker hosting their first session.

## Why This Matters

_Written by the agent on 2026-12-30 from the report of the first use and the product thinker's criteria; the planning interview confirms or rewrites it._

A live session is for a team to edit its brief together during a call. The person who hosts it may never have set one up, and the first use of one, on v0.19.3, showed what that costs: the owner of the repository found setup complicated and confusing and needed an AI assistant to explain every step. Hosting a first local session took two abcd commands, a Tailscale command, a Tailscale approval, creating, installing and configuring a GitHub App, and then a sign-in by device code. abcd printed lists of steps, but nothing followed the person across the whole way and said how many steps there were or which one they were on.

The evidence is a closed test in a public repository: https://github.com/intentdriven/Testimony/pull/91. In that use GitHub sign-in, the invite link, read-only guests, suggesting, applying, declining, live edits and sending as a pull request with the right credit all worked. The problem is the way in, and some of the page.

## Requirements

- abcd switches on, changes and switches off only a share it made itself.
- abcd never publishes a session on the open internet.

adr-2612301145285541 (proposed) records the product thinker's ruling that abcd manages the share itself.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

- The claim comes from one first use: a local session on macOS, hosted by a repository owner, with setup answered both.
- Cloud sessions, the typed join code, the QR code, several members editing at once and sending as issues were not tested in that use.
- The start page and the Send to GitHub review screen were clear in that use; they are the standard the rest of the experience is held to.
- The share criteria apply to a session on the host's own computer, reached through Tailscale Serve on the tailnet.

## Acceptance Criteria

- **Given** a repository where nothing for sessions is set up, **when** the host runs `abcd session start`, **then** abcd first says what a live session is for, what it will need and how many steps are left, and takes the host through them one at a time.
- **Given** a team that answered both, **when** setup runs, **then** the host can hold a local session before any cloud step is shown.
- **Given** a step that is done on GitHub or in Tailscale, **when** the host has done it, **then** abcd detects it wherever it can, confirms it and shows the next step.
- **Given** abcd is about to ask for the team's GitHub App to be created, **when** it asks, **then** it has first said why the app needs write access, what the app can reach and how to remove it.
- **Given** a local session, **when** abcd says it is ready, **then** abcd has checked that its link loads.
- **Given** Serve is approved for the tailnet, **when** the host runs `abcd session start`, **then** abcd turns the share on itself and says in one line what it shared and who can reach it.
- **Given** Serve is not yet approved, **when** the host runs `abcd session start`, **then** abcd explains the approval that is needed once, shows the link to it, waits, and carries on by itself once it is given.
- **Given** a running session, **when** the host ends it or presses Ctrl-C, **then** abcd turns off the share it created, and no other, and says so.
- **Given** a session whose abcd crashed or whose terminal was closed, **when** it is gone, **then** no share is left behind, or the next `abcd session start` finds it and cleans it up.
- **Given** the host already shares something else through Tailscale, **when** a session starts, **then** abcd does not change it; where it is in the way, abcd says so and uses another port or stops.
- **Given** a host who would rather manage Tailscale themselves, **when** they take that option, **then** abcd names the step for them to run and changes nothing in Tailscale, as v0.19.3 does.
- **Given** any session, **when** abcd shares it, **then** it is not on the public internet: abcd never uses Funnel.
- **Given** a person who has never used abcd, **when** they host a session, **then** they can invite a guest and send the changes without outside help.

## Decomposition

Routed by the agent on 2026-12-30; a person confirms it at the planning interview.

| Part | Type | Home |
| --- | --- | --- |
| one command that takes a host from nothing set up to a link that works | capability | this intent |
| abcd changes only a share it made, and never publishes a session on the open internet | trust rule | adr-2612301145285541 (proposed), and the brief at planning |
| how abcd runs the share, waits for the approval and records what it made | plumbing | the brief's session chapter, at planning |
| what was wrong in setup and on the page in the first use | defects | the issues below |

Verdict: FILE-AS-IS. Typed links: refines itd-2610091016262335; adr-2612301145285541 reverses one choice of adr-2610161400542916.

## Typed Links

- Refines itd-2610091016262335, the live session itself. Its criterion for a local session, that `session start` prints the one Tailscale step and a link, changes with this intent, and so does the clause of decision 5 of adr-2610161400542916 that it rests on. Funnel stays out, as adr-2610032150581128 has it.
- The open spec spc-2610230609005313 takes the cloud setup down to two steps. This intent does not repeat that work; it adds the guidance, the local-first order and the share.
- The draft itd-2612141858405723 covers how the questions abcd puts in a terminal look and are answered. The steps abcd takes a host through here are drawn that way; this intent sets no look of its own for them. iss-2612301109114904 records that the setup questions do not yet look so.
- iss-2612240125252367, the share that stays on after a session, is answered by the share criteria.
- The guided cards confirmed as what gets built (dcn-2612041633544737) will change the page that several of the defects below describe.

## Defects found in the first use

These are fixed on their own or with this intent; the planning interview says which. None of them is this intent promoted.

- iss-2612301144060031: a session is called ready before its link can load.
- iss-2612301144089905: setup for both puts the cloud steps before the local start.
- iss-2612301144197913: setup never confirms the app's installation or Device Flow.
- iss-2612301144213102: setup names the GitHub App field Callback URL only.
- iss-2612301144225436: in the Guided design the only send button is at the foot of the page.
- iss-2612301144238957: the send-back choice sits in the invite card and reads as sending.
- iss-2612301144266801: the Documents list covers the Finished box.
- iss-2612301144280857: the Guided workspace is narrow and its banner cannot be dismissed.
- iss-2612301144296112: with no press release a session opens on the first file by name.
- iss-2612301144310989: the editor shows raw Markdown.
- iss-2612301144325962: the pull request's title cannot be edited.
- iss-2612301144348731: the Scope page has a no-entry icon.
- iss-2612301144353724: the empty code field looks filled in.
- iss-2612301144374822: the page shows the word null beside the signed-in name (found while checking, not reported).

## Open Questions

- **Its own share.** How abcd knows a share is one it made, and where it records that.
- **A crash.** Whether a share that lives as long as the serve command is enough, given that the command can outlive abcd, or the next start cleans up, or both.
- **Ending from the page.** Whether End session on the page ends the command and the share, as Ctrl-C does.
- **Another port.** When abcd moves to another port and when it stops, given that the invite link names the address.
- **By hand.** What the option is called, and whether it is given each time or set once.
- **What can be detected.** How the app's installation is checked with no app key, and what abcd says where it cannot check.
- **Both.** Where the cloud steps are shown for a team that chose both, and how this joins spc-2610230609005313.
- **Setup from start.** Whether `session start` runs the setup itself, and what it does where nobody can answer.
- **Impact.** Additive or breaking, since what `session start` does by default changes.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
