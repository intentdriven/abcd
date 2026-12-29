---
id: adr-2612241302351648
slug: a-model-that-has-read-an-outsider-s-text
status: accepted
accepted_by: "the person"
accepted_at: 2026-12-26T09:35:30Z
date: 2026-12-24
supersedes: null
superseded_by: null
related_intents: [itd-149, itd-2612241302336614]
related_rfcs: []
related_adrs: [adr-44, adr-2610120558328615, adr-2610222222326104]
---

# ADR-2612241302351648: A model that has read an outsider's text holds no login, no private record and no outward words

## Context

abcd is about to read text written by people outside a project, with nobody
watching ([itd-149](../../intents/planned/itd-149-abcd-handles-inbound-security-advisories.md)).
Such text can carry instructions, and no filter reliably finds them: the
admission verdict recorded as dcn-2612241300113242 cites twelve published
defences that were bypassed. What a successful instruction can do depends only
on what the model that read it holds.

Already locked: a remote write happens only through a dedicated, confirmed verb
under the caller's own identity ([adr-44](0044-remote-mutation-and-caller-identity.md));
nothing public carries an unpublished advisory's id or a hint of one, and
publishing or closing an advisory needs one approval per act
([adr-2610120558328615](2610120558328615-a-private-advisory-s-record-never-enters.md)).
adr-44 assumes a person confirms each write. An answer sent while the person is
away has nobody to confirm it, so the confirmation has to be given beforehand,
and this record says what it may cover.

An outsider here is an author the forge does not report as a collaborator of the
repository, which counts its owners and the members with access. If the
forge does not answer for an author, abcd counts that author as an outsider too,
and sends them nothing. This record is
about the text of outsiders' issues and private reports that abcd takes in.
Reviewing an outsider's pull request (.abcd/work/intake.md) and reading web pages
for research are outside it and keep their own rules.

## Decision

1. **A model that has read an outsider's text holds nothing worth taking.** It
   is started with no tools, no network of its own beyond the model's route, no
   forge login and no private record. It binds every model abcd
   gives such a report to, and every session that works from abcd's pages: a page never tells an unattended agent,
   which holds the login and the private store, to open an outsider's report.
2. **Its answer is a choice, never words.** abcd accepts from it only values on
   closed lists, checks each in plain code, and drops an answer holding anything
   else. No text it writes is posted, stored as an instruction, or handed to
   another agent as one.
3. **Plain code does the outward writing, from fixed text.** The code that holds
   the login takes the checked choices and never acts on the report's prose.
4. **A standing yes may stand in for a yes per message, for exactly what was
   shown.** The person confirms, at a terminal, the full set of messages, labels
   and caps; the yes is kept in their own abcd home, bound to a digest of that
   set, for one repository. A changed set needs a new yes. A repository's own
   files can withdraw it and never grant it. This refines adr-44's first rule
   for replies to outsiders and labels on their public issues only, whoever starts
   the pass: the person, their schedule or a session. No other act falls under
   it. adr-2610222222326104 asks for a yes to each single drive, kept
   for no later one, before abcd starts an agent with no host session; a pass starts none, so that rule stands
   untouched. Publishing and
   closing an advisory stay under adr-2610120558328615 and the later rulings on
   who approves them (dcn-2612111025096591, dcn-2612161202217130); declining one
   or closing an issue stays under adr-44. The heading of the brief's invariant 22 reads wider
   than that record, as if every act on an advisory needed its own approval;
   once this record is accepted, and before any reply can be posted, the heading
   is narrowed to publishing and closing, and invariants 7 and 10 name these
   replies and labels.
5. **No verdict that ends an outsider's report is reached unattended**, in any
   facilitator mode. For an outsider's private report abcd refuses every
   triage verdict an agent records as the technical facilitator's, and an agent's
   closing or resolving of the report before a person has recorded a judgement on
   it, or against that judgement afterwards. Carrying out what the person decided is no such act, and neither is
   publishing an advisory whose fix is released; both stay under rule 4. This narrows
   two rulings of the person's, dcn-2612111730178396 and dcn-2612161202217130,
   for outsiders' reports alone; both keep their force for the project's own
   people. The refusal is a filter against mistakes, not a boundary: a program
   running as the same user can get past it.

## Alternatives Considered

- **One agent that reads and replies, with an injection filter in front.**
  Rejected: it holds untrusted text, private data and outward action together,
  and filters are bypassed.
- **A reading model whose free-text reply a second model checks.** Rejected: the
  second model reads the same text, so one instruction can reach both.
- **Asking the person before every message.** Rejected for this use: with the
  person away nothing would be sent, which is the state this replaces.
- **Letting the facilitator's mode decide.** Rejected: the mode says who decides
  for the project's own work. It says nothing about who wrote the text.
- **Closed choices, fixed text, and a yes bound to a digest.** Chosen: each part
  can be checked by a test, and the worst a report can do is pick the wrong item
  from a list the person approved, for that report alone.

## Consequences

- Replies are plain and sometimes ill-fitting. That is the price of the rule.
- A later verb that takes in outsiders' reports inherits all five rules.
- A model that reproduces a report needs tools and writes a test, which rules 1
  and 2 forbid. itd-2612241302336614 therefore cannot be planned until this
  record is amended to say what such a model may hold inside a sealed sandbox and
  what may leave it.
- An outsider's text stays on the forge, and the title and any CVE id on the
  report stay there until a person takes the report in, so no session finds a stranger's words among the
  private records. adr-2610120558328615 (its decision 3) has the outbound check
  cover a private advisory's id, reserved CVE id and title. For an outsider's
  report it covers the id the forge assigned from the first pass, and the title
  and the CVE id once a person has taken the report in. An intake a person runs
  later brings both up to date, an agent's does not, and once a person has
  judged the report a vulnerability, a CVE id reserved later falls under the check too. The check's page
  states that limit. What a store already holds when this is built stays covered
  as it is. Fixed wording the person approved is not refused for
  sharing words with a title, whenever they approved it. Both narrow that
  decision. The brief's invariant 22 does not say so yet: step 2 of
  spc-2612241812552429 writes that.
- A model route that cannot be started with no tools cannot serve as the reader.
- Acceptance put no invariant behind the rule. Invariant 22 now covers one
  piece of it: under auto the session neither publishes nor closes an advisory
  by itself where a step would mean opening a report from outside the project
  (rule 1). No invariant covers the rest: what else a model that reads such a
  report holds and answers (rules 1 to 3), the standing yes (rule 4), and the
  verdicts and resolutions an agent may not reach (rule 5). Adding one falls to
  the second step of spc-2612241812552429; while that is outstanding, the
  present record carries those parts.
- A real hole an outsider reports privately waits for a person to judge it, even
  with the technical facilitator on auto. Whether a test of abcd's own may change
  that is for the amendment itd-2612241302336614 needs.
