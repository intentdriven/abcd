---
id: spc-2612241812552429
slug: abcd-handles-inbound-security-advisories
intent: itd-149
origin: researcher-authored
production_mode: hand-written
---
# abcd-handles-inbound-security-advisories

## Summary

This spec delivers
[itd-149](../../intents/planned/itd-149-abcd-handles-inbound-security-advisories.md).
abcd takes in issues and private advisories by people outside a project, answers
them with fixed text the person approved once, and lists what waits. One new
verb, `abcd intake`: bare, it lists and writes nothing; `intake pass` runs one
pass; `intake on` and `intake off` are the person's switch. Private reports keep
their home in the embargo store.

The intent's Decision 1 names three steps, and its criteria use those numbers.
Here the second is split in two, so its third is step 4 below. The split is
there because everything in the second needs a person's acceptance of
[adr-2612241302351648](../../decisions/adrs/2612241302351648-a-model-that-has-read-an-outsider-s-text.md),
given on 26 December 2026: step 2 is that acceptance written into the brief, and
a lane that reaches it without what step 2 asks for hands back, so no later step
starts. The choices the
plan reviews left to this spec are settled in [dcn-2612241815188248](../../../work/decisions/dcn-2612241815188248-the-spec-of-itd-149-spc-2612241812552429.md).

## Footprint

- packages: internal/core/intake, internal/core/embargo, internal/core/github, internal/core/ahoy, internal/core/board, internal/core/capture, internal/core/claim, internal/core/landreview, internal/core/autonomy, internal/core/oracle, internal/surface/cli, commands, .abcd/development/brief
- tests: a fake forge for every read and post; a live read-only pass against a test repository before step 3 lands

## Steps

1. Take in and list, posting nothing
   - packages: internal/core/intake, internal/core/embargo, internal/core/github, internal/core/ahoy, internal/core/board, internal/core/capture, internal/core/claim, internal/core/landreview, internal/surface/cli, commands
   - tests: C1; C10; C9 for the older abcd, for an unread report the intake meets and for a hosted workflow's log; C13 without what was sent, the marks or the warning; the cases under "Step 1" below
   - needs: none
2. The accepted rule, written into the brief
   - packages: .abcd/development/brief
   - tests: record-lint over the changed invariants; the lane hands back unless adr-2612241302351648 is accepted and a decision that states the person's yes to it carries the person's mark as accepted (`abcd decide --reviewed`, without `--keep`)
   - needs: 1
3. The standing yes and the acknowledgement
   - packages: internal/core/intake, internal/core/embargo, internal/core/capture, internal/core/autonomy, internal/core/github, internal/core/board, internal/surface/cli, commands
   - tests: C2; C3 without the kinds and the sorting route; C4; the second half of C7; C8; the rest of C9; C11 without the limit on model calls; C12 without the marks; C13's record of what was sent and its warning; C14 without labels and the model; C15; the cases under "Step 3" below
   - needs: 1, 2
4. Sorting public issues
   - packages: internal/core/intake, internal/core/oracle, internal/core/github, internal/surface/cli, commands
   - tests: C5; C6; the first half of C7; the kinds and the route in C3; the marks in C12 and C13; the limit on model calls in C11; labels and the model in C14; the cases under "Step 4" below
   - needs: 1, 2, 3

## Approach

### Step 1

- **Reading.** A failure on the private side does not stop the public side, nor
  the other way round.
- **Each report is handled on its own**, and a failure is listed against that
  report. A report whose id, state and CVE id abcd can read, but which it cannot
  handle in full, is held in this step by its id, reserved CVE id and title, as
  adr-2610120558328615 asks, in the list the state already keeps for reports
  that wait, unless the store already holds it as an advisory. One that fails on any of those three counts as a report abcd cannot
  read, and goes in the new file below.
- **What is newly held** goes in a file of its own beside the store's state,
  readable by the person's account alone. The shape of the state file does not
  change, so an older abcd on the same computer still reads every store. The file
  holds one short entry for each open report abcd cannot read. The build sets its
  bound and says on the list when it is near. What abcd already holds of a report
  stays held. An entry leaves the file when the report is read, or when the forge
  reports it published. A damaged file is refused by name, as a damaged state
  file is.
- **The note of what was not covered** travels through every caller of the
  outbound check, so each can show it.
- **The list** says who has judged a private report when an agent has and no
  person did, so a report nobody has to act on under today's rule is not shown as
  untouched. Two reports with no readable id are told apart by when they were
  filed. In a hosted workflow the list and the pass leave private reports out
  and say so.
- **The form** is put to the person before the install's plan screen, so that
  screen lists a form only when it will be written.
- **The changelog.** An intent with an open spec is announced by nothing, so
  this step resolves an issue of its own for the changed intake and the list.

Cases to test: a pass writes nothing to the embargo store, in a repository
with a store and in one without; a report that fails at each point where one
can, beside one that does not; a listing longer than one page; the previous
release's outbound check still runs beside the new file; an author the
forge gives no answer for; a private report a person replied to and nobody
judged stays on the list; the board gives no count of private reports; a title
holding instructions appears in no output.

### Step 2

Invariant 22's heading is narrowed to publishing and closing, and its text says
when an outsider's title and CVE id are covered, and that approved wording is not
refused for sharing words with a title. Invariants 7 and 10 name the
replies and labels. A new invariant states the ADR's own rule. The accept verb
stamps the same words whoever runs it, so the ADR's status alone is not the
person's yes. The lane looks for a decision that states it and that the person
marked at their own terminal with `abcd decide --reviewed`, without `--keep`,
which would mean the opposite. The verb refuses that mark to a session.

The person accepted the ADR, its rule 5 included, on 26 December 2026
(dcn-2612260935373700), so C8's second part, C9 and C13 stand as written (the
intent's Decision 6). That decision states the yes. The lane needs the person's
own mark on it, as above, which no session can give.

### Step 3

- **Who is an outsider.** One collaborator check for each author in a pass, kept
  for that pass. No answer counts as unknown: abcd sends nothing, lists the
  report and refuses an agent's verdict.
- **What a person's act is.** Taking a report in counts as the person's when the
  verb runs outside any agent host's session, the test the record writers
  already use. A session asked to do it gives the person the command to run.
  The page calls this a filter against mistakes, not a boundary.
- **What the private record holds.** For an outsider's report: the ids, the
  title and the link, never the report's text. A person who wants an agent to
  work on it writes in the record what is to be fixed.
- **Reports the store already holds** when this step arrives are neither deleted
  nor changed, and the outbound check covers them as before. The store does not
  say who took a report in, so the list says only that it came in under the
  earlier rule.
- **An older abcd on the same computer** keeps its own intake. The build settles
  what this step does about a report that one took in, and the page says it.
- **Once a person has taken a report in**, abcd holds its title and CVE id as they
  stood then. An intake a person runs brings both up to date; an agent's does
  not. Once a person has judged the report a vulnerability, its CVE id is
  covered as the forge gives it, one reserved later included.
- **The acts refused to an agent**: every triage verdict given as the technical
  facilitator's, always; and `embargo close`, `capture resolve` and `capture
  wontfix` on the private record until a person's judgement is on record, and
  after it when they go against that judgement. `embargo fixed` and publishing an
  advisory whose fix is released stay open.
- **What was sent** is kept in a file of its own that the outbound check does not
  read: the report's id, its author, which fixed message and when. It holds none
  of the report's words. The daily limits and the list are read from it, and an
  entry leaves it a year after its report was closed or published.
- **Fixed text** lives in one Go file, so the digest covers a fixed table.
  Approved wording is never refused for sharing words with a title, whenever it
  was approved.
- **The yes** is given at a terminal only and kept in the person's abcd home,
  never in the repository.
- **abcd's own messages are not a reply** by someone in the project, in C4, C6
  and C13 alike, although they carry the person's login. abcd tells the
  ones this computer sent by what it recorded sending, and the ones another
  computer sent by abcd's marker on a comment whose author is in the project.
  The list shows both as sent by abcd. A stranger's copy of the marker counts
  for nothing (C4).

Cases to test: each refused act by name; a close and a resolve that follow a
person's judgement go through, and one that goes against it does not; the store
holds no title, text or CVE id of an outsider's report, or of one whose reporter
cannot be placed, before a person takes it in; what the store already held is
still covered; a later change of title is held after the next intake by a
person, and not after an agent's; where a person has judged it a vulnerability, a CVE id reserved later is covered; the limits stop replies and never what
is held, and an author's private reports do not use up their public limit; a
crash between pick-up and post; a forged marker; two passes on one computer; a message one computer sent,
met by the pass and the list of a second, which count it as no reply and send
it no second time;
off set on the default branch during a pass; a private reply that hangs or is
refused leaves the public replies as they were; a changed set that waits is on
the board, and the new yes leaves no reporter from the gap unanswered.

### Step 4

- **The call** goes through the oracle's own provider call, which carries no
  tools, under a contract that admits listed values alone. A runner route is
  refused when it is set, and nothing falls back to a session.
- **Money.** Each call is reserved and settled against the person's own limits
  (adr-2611011231015519). A route billed for use with no limit set counts as no
  route: acknowledgements still go out and nothing is sorted.
- **Kinds** are part of the set the person approves, so a new kind asks for a
  new yes.

Cases to test: an answer with one value off the list; no fallback; a workflow
that starts on or names a label; no question on an issue a person has answered,
nor on one opened before the yes that brought in the questions; an issue
acknowledged one day and sorted the next is still asked; a billed route with no
limit.

## Left to others

A release cut that waits for a report nobody has judged is
[itd-2612111051111897](../../intents/drafts/itd-2612111051111897-a-release-cut-no-longer-ships-past-a.md),
which has to read the file of step 1. Reproducing and fixing a report is
[itd-2612241302336614](../../intents/drafts/itd-2612241302336614-when-someone-outside-a-project-reports-a.md).
