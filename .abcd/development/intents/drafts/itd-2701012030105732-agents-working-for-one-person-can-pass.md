---
id: itd-2701012030105732
slug: agents-working-for-one-person-can-pass
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_intents: [itd-2609151838312703, itd-2609151838327688, itd-2612092137574573, itd-2610170634394993, itd-2610290858096130]
related_adrs: [adr-2610032150581128, adr-2611050740453233, adr-2612241302351648]
---

# A person's own agents leave each other notes

## Press Release

> A person's agents can leave each other a note, and the person stops being the messenger. It works between agents from different vendors, and between agents running under different accounts of that person on one computer once the person has paired those accounts. The agent that receives one is shown a single line at its next step, in words abcd wrote, and opens the sender's text only when it asks to. A note tells or asks. It holds nothing, permits nothing and binds nobody, and whoever reads it weighs it as information. The person can read every note in one place. abcd runs no service for this. To send text to another computer the person first adds a carrier of their own, which moves the same note under the same rules.
>
> Maya, an autonomous-development practitioner, runs agents from two vendors. "One of them had worked out why a build kept failing and the other was about to start on the same thing. It used to be me who copied the explanation across, or they made up a file somewhere and hoped. Now it leaves a note, and I can see what was said."

## Why This Matters

Agents that work for one person often learn something another of them needs. Where the host offers no way across, the person copies the text over by hand, or an agent invents a file for the purpose that the other may never look at, whose author nobody checks and whose contents an agent may take for an order.

abcd's announcements (itd-2609151838312703) deliberately carry no free sentences, because what is pushed to a shared remote is seen by others and could steer an agent it was never meant for. That is right for what others see. It leaves no route for private text between one person's own agents.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## What's In Scope

An account here is an account of the computer's operating system.

- **Notes between one person's agents**, whichever vendor made them, in one account or in several accounts of that person.
- **The built-in route, on one computer.** The person pairs the accounts once. Each account writes into an outbox of its own and into no other. The reading side checks which account owns a note's file and keeps a copy of its own, so that what it was shown cannot be changed afterwards. No process is left running.
- **Between computers**, whether they share a network or not, abcd itself moves only the fixed announcements it already has (`abcd announce`, read with `abcd status`). For a note's words to travel, the person has to add something that carries them: a private repository to begin with, and in time a message broker (NATS is one). What travels is still the note abcd wrote, under the same rules. A carrier may also wake an agent that sits idle, which the built-in route never does.
- **What stays a record.** Anything that others rely on, who holds what and what waits on what among it, is still written on the shared remote. A note about it is no substitute.

## What's Out of Scope

- Notes between different people.
- Reserving work, approving an act or lifting a hold by note.

## Acceptance Criteria

These are proposals written when the draft was filed. None is confirmed, and no build is ordered.

- **Given** two accounts that the person has not paired, **when** an agent in one takes a step, **then** nothing written for it in the other is read or shown.
- **Given** an agent's session, **when** it tries to pair accounts, **then** abcd refuses, because pairing is the person's own act at a terminal.
- **Given** two agents in one account, **when** one leaves the other a note, **then** it arrives with no pairing.
- **Given** two paired accounts, **when** an agent in the first sends a note, **then** it is written into the first account's outbox, abcd writes nothing into the second account, and only the first account can write to that outbox.
- **Given** a file in a paired account's outbox that the paired account does not own, **when** the reading side looks, **then** the file is not taken as a note, and abcd says that it refused one.
- **Given** a note not yet seen, **when** the receiving agent takes its next step, **then** it is shown one line made from abcd's own fields (who sent it, whether it informs or asks, when) with none of the sender's words in it.
- **Given** a note that has been received, **when** the sender changes or removes what is in its outbox, **then** the receiver's copy reads as it did when it arrived.
- **Given** a received note, **when** its text is opened, **then** that happens only on request, through a reader that holds no login, and the text is marked as data from the named sender.
- **Given** a note that asks for an approval, a released hold or some other act, **when** it is received and read, **then** no reservation, approval, permission or setting has changed, and abcd offers no way to accept a note as the person's yes.
- **Given** notes sent and received, **when** the person asks for them, **then** all are listed in one place with sender, receiver, time and text.
- **Given** no carrier, **when** notes pass on one computer, **then** abcd has started no background process, opened no listener and made no network call for them.
- **Given** no carrier, **when** a note is addressed to an agent on another computer, **then** abcd refuses and names the announcements as what does cross.
- **Given** a carrier the person has added, **when** a note crosses it, **then** it arrives with the same fields, is shown by the same line and is read under the same rules; and when the carrier is removed, notes on one computer work as before.
- **Given** a sender and a receiver run by different vendors' agent hosts, **when** a note passes between them, **then** the criteria above hold for both.

## Open Questions

- **The exception to the owner-only rule, for the product thinker.** abcd reads no file that another account can write (dcn-2610140000000004), and decision 3 of itd-2609151838312703 ruled a shared folder out for that reason. Reading another account's outbox needs an exception. It has not been given. The one exception on record is narrower: a stop file whose bytes are never read (adr-2611050740453233, still proposed; the product thinker's ruling is dcn-2611041550139264). Hangs on it: whether the built-in route between accounts exists at all.
- **Undoing a pairing.** How it is done, and what becomes of notes already received or not yet read.
- **How long a note is kept**, in the sender's outbox and in the receiver's copy.
- **What may not be sent.** Which things count as a secret, and whether a note holding one is refused or sent without it. Hangs on it: the criterion that would test the refusal, which is not written yet.
- **The broker draft.** itd-2609151838327688 proposes a broker that only wakes sessions, with no free text on it. Hangs on the answer: whether this intent replaces that draft, or refines it into the carrier named above.
- **Where the outboxes lie**, so that a paired account can reach them and no other account can write them.
- **A host with no hook at each step.** Where its agent sees the one line, for instance in the output of its next abcd command.

## Decisions

- 2027-01-01: the product thinker agreed that this is filed as a draft; no order to build it has been given. The exception named in the first of the Open Questions was not part of that.

## Typed Links

- **rests on `itd-2609151838312703`** (announcements): they stay what crosses between computers with no carrier. **A reversal to flag, not claimed:** that intent's carrier has no free text and its decision 3 refuses a shared folder. Adopting this draft would depart from both for one person's own agents, and that is the product thinker's to confirm.
- **`itd-2609151838327688`** (broker adapter), replaces or refines: open, see above.
- **`itd-2612092137574573`** (asking another account for a reservation), neighbour: asking for a held item to be released stays its fixed-form request on the shared remote, and a note never does that job.
- **`itd-2610170634394993`** (headless agents coordinate through the shared remote), neighbour: the facts it puts on the remote stay there.
- **`itd-2610290858096130`** (handing unfinished work over), neighbour: it moves work in a sealed package, and shares the rule that another's text reaches an agent marked as information, never as an instruction.
- **`iss-2610121528179959`** (no shared handover place), neighbour: a note can carry a remark about a handover, but this draft gives no store of handovers and does not settle that record.
- **`adr-2610032150581128`** (what may listen on a network): the built-in route opens no listener. A carrier that has abcd itself listen, an embedded broker for one, would need that record amended.
- **`adr-2612241302351648`** (a model that has read an outsider's text): it covers outsiders' reports, so it does not bind here. This draft borrows its shape, a reader of untrusted words that holds no login.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
