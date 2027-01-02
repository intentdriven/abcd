---
id: itd-2701011948288767
slug: a-project-that-was-under-way-before-abcd
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_intents: [itd-142, itd-90, itd-178]
related_adrs: [adr-25, adr-45, adr-50, adr-2609021016270132]
---

# An existing project brings its history into abcd

## Press Release

> A project that was under way before abcd, built by hand or with some other agent, can bring its past with it. Point abcd at the code, at the saved sessions in which the code was written, or at both, and your agent comes back with proposed records: the problems already known, the choices that were made, the principles being followed, what has been delivered, what is still wanted, and a first brief. Each proposal shows what it rests on, says whether that was read off the source or worked out from it, and says who chose and on what day, or admits that nobody can tell. Nothing joins the project's record until you accept it, and what you accept stays marked as recovered afterwards. "I had a year of work behind me before I met abcd," said Alice, a solo founder. "Now I can see why it is built this way, and which of those reasons are only somebody's guess."

## Why This Matters

_Written by the agent on 2027-01-01 from a checked set of findings: a lab had tried this by hand on abcd 0.19.3. The product thinker asked that day for whatever makes sense of those findings to be recorded, and ordered no build._

abcd's record is written as the work happens. A project that started elsewhere has its problems, choices and aims spread through its code, its git history and perhaps its saved sessions. An agent can read those and file records by hand, but the record has nowhere to keep what sets a recovered entry apart from one made on the spot, so a guess made today reads like a decision taken then.

What abcd lacks today, as checked on 2027-01-01:

- **A way in.** No verb files a record from code or from a session. `abcd disembark probe` reports which brief sections a repository could ground and files nothing, `abcd history ingest` fills the transcript store and not the record, and `abcd disembark principles` works only on a packed lifeboat.
- **Evidence.** An issue's `found_at` holds one place and `reported_in` an address, a decision's `files` holds paths, and a principle's `evidence` holds record ids. None holds a line or a turn together with the words found there.
- **Seen or worked out.** No issue, intent, decision or ADR has a place to say which of the two it is.
- **Who decided.** Only two cases leave a trace on a decision: a live run stamps its `run`, `intent` and `agent`, and auto adds `on_auto`. Otherwise it does not say. An accepted ADR is stamped `accepted_by: "the person"` whoever ran the verb, which is about who accepted it and not who decided.
- **When.** A decision's date comes from its id and no flag sets it, so an earlier day can only be written into the text.
- **Delivered already.** There is a route, read from the brief and not run: plan the draft, then close its spec. It mints a spec that never existed, leaves an audit owed, and puts the feature into the next release cut as new work. A `shipped_in:` field keeps a record out of a cut, but only `abcd capture resolve --shipped-in` writes it, and it has to name a release tag.

Four smaller gaps bear on it:

- No verb writes a new principle, although the family is a declared store (adr-2609021016270132). `abcd embark from` only copies across the ones a packed lifeboat carries.
- No verb drafts the brief. itd-142 and itd-90 are drafts, and both get their answers from a person.
- `abcd decide --adr` and `abcd intent` leave their sections for someone to fill, one record at a time.
- `abcd capture` refuses a text that quotes code with an unpaired code mark, and writes nothing. That refusal was chosen (iss-2610261616580903), but anything filing in bulk has to notice it or lose the finding.

Two faults found on the way are filed on their own: a stored session in a form abcd cannot read comes back empty (iss-2701011948574005), and text an agent composed is stamped as written by hand (iss-2701011949004845).

## What's In Scope

- Three starting points: the code with its history, the saved sessions, or both. The lab tried all three, but the check of its findings confirms no comparison between them, so this draft does not rank them.
- Proposed records for issues, decisions, principles, intents (delivered ones included) and the brief.
- For each proposal: the places or turns it rests on with their text, a mark for observed or inferred, who decided, and the day.
- A lasting sign on every accepted entry that it was recovered.

The work is shared out this way, and no judging is done by abcd itself (adr-25):

| Who | What stays with them |
| --- | --- |
| abcd | gathers the material, sets the shape a proposal must have, checks each one that comes back, and writes the accepted ones through its own record writers |
| the host's agents | read, judge what counts as a problem, a choice, a principle or a feature, and own up to what they inferred |
| a person | accepts, corrects or refuses, and supplies what only they know |

## What's Out of Scope

- Reading another tool's session format, which iss-217 holds.
- Changing or restamping records a project already has (itd-178 stamps forward only).
- What travels in a lifeboat, and what redaction replaces.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

All of these are proposals by the agent, written when the draft was filed. Nobody has confirmed any of them, and several hang on an open question below.

- **Given** a repository with code, history and saved sessions and no abcd records, **when** recovery is run from the code, from the sessions or from both, **then** each run returns proposals that name which source they rest on, and the committed record is as it was.
- **Given** a proposal that cites a file and lines, or a session and a turn, with a passage, **when** abcd checks it and the passage is not at that place, **then** the proposal is refused, naming the citation.
- **Given** a proposal with no mark of observed or inferred, **when** abcd checks it, **then** it is refused.
- **Given** a recovered decision, **when** it is accepted, **then** it says a person decided, an agent decided, or that this is not known, and abcd fills in none of the three by itself.
- **Given** a source that shows the day of a choice, **when** the decision is accepted, **then** that day is kept apart from the day of filing; **given** a source that shows none, **then** no day is made up.
- **Given** a feature delivered before abcd, **when** it is accepted, **then** it reads as shipped before abcd, no spec is made for it, no audit is owed, and the next release cut does not list it.
- **Given** an accepted recovered record, **when** it is read as a file, by its id or on a built site, **then** it says it was recovered, and its filing date is not offered as the day the thing happened.
- **Given** a proposal the person refuses, **when** recovery ends, **then** nothing of it is committed.
- **Given** a passage from a session that would be committed, **when** the person is asked about it, **then** they see the exact text, after redaction.
- **Given** a proposal a record writer refuses, **when** recovery ends, **then** it is listed with the reason.
- **Given** a saved session abcd cannot read, **when** recovery runs, **then** the session is reported as unread and not as holding nothing.

## Earlier choices this meets

- **The date comes from the id** (adr-45). A day of decision would sit beside that date.
- **Origin is derived from the verb that ran and has no flag** (itd-178). A recovered record needs its mark from the verb that accepts it, and none of the three origin values means recovered.
- **No field for who.** In iss-2609120505141653 the product thinker refused one for `origin`. A field for who decided asks a different question in the same neighbourhood.
- **Principles** (adr-2609021016270132) carry typed keys declared by whoever writes the principle, and existing entries are never backfilled, because that would write a comparison its author never stated. An agent inferring one from old work comes close to that.
- **Framing traces stay out of the record** (adr-50, brief invariant 14). Sessions are full of rejected options.
- **The transcript store has a listed set of readers** (brief invariant 15). A new one is a change to the invariant.
- **Other tools' sessions** (iss-217) are parked. A project built with another agent may have no others.
- **A person's words are not quoted in this repository's record.** A turn's text kept as evidence would do that here.

## Open Questions

None of these is settled.

- **Product thinker.** Should a record say who decided, a person or an agent, given the refusal of a who field for `origin`?
- **Product thinker.** Is the day of a decision a field of its own beside the dated id, or is a sentence in the text enough?
- **Product thinker.** May words from a session be committed at all, or only a pointer and a restatement? A pointer into one computer's transcript store leads nowhere on another.
- **Product thinker.** May an intent stand as shipped with no spec and no audit?
- **Product thinker.** Does a recovered principle get its typed keys from an agent, state them as null, or stay untyped?
- **Product thinker.** Does a person accept proposals one at a time, or in groups?
- **Technical facilitator.** Does recovery become a listed reader of the transcript store, and which ADR says so?
- **Technical facilitator.** Is "recovered" a new origin value or a key of its own?
- **Technical facilitator.** Is this the trigger iss-217 waits for?
- **Technical facilitator.** Which starting point is built first, and what measurement picks it?

## Decomposition

Routed by the agent on 2027-01-01; a person confirms it at the planning interview. No draft or planned intent was found that is this ability: itd-142 and itd-90 cover the brief alone.

| Part | Type | Home |
| --- | --- | --- |
| proposed records from code, sessions or both, which a person accepts | capability | this intent |
| evidence, observed or inferred, who decided, which day | capability | this intent |
| recording a feature delivered before abcd | capability | this intent |
| writing a principle, drafting a brief, filling many records | capability | this intent, unless the interview splits them; itd-142 and itd-90 for asking a person about the brief |
| a recovered record is never taken for one made at the time | trust rule | an ADR and a brief invariant, at planning |
| what may be read from the transcript store and then committed | trust rule | invariant 15, by an ADR, at planning |
| abcd checks and the host's agents judge | stance | adr-25, already |
| a session in an unread form reads as empty | fault | iss-2701011948574005 |
| agent-composed text is stamped hand-written | fault | iss-2701011949004845 |

Verdict: FILE-AS-IS.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
