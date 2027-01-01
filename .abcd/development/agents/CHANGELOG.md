# Agent prompt changelog

Per [itd-5](../intents/disciplines/itd-5-prompt-quality-additions.md),
every `agents/*.md` prompt carries a `prompt_version` and a corresponding entry
here recording the bump rationale (and, at `1.0.0` lock, the self-improvement
pre-flight outcome and calibration-corpus delta).

**Version band.** Agents ship in the `0.x` band until they clear their calibration
corpus — `0.x` means "shipped and wired, honestly unmeasured"; `1.0.0` means
"measured against a corpus and locked" (itd-81's amendment to itd-5, which governs
over the brief's earlier `1.0.0`-at-close expectation). The four M6 synthesis
agents below entered at `0.1.0`, wired to their `abcd disembark` verbs and
unmeasured; `lifeboat-oracle` has since become `lifeboat-reviewer` at `0.1.1`.

## 2027-01-01 (iss-2701011957470996 - a lifeboat carries the principles)

MINOR, both entries below: each role that reads a packed lifeboat now has the
principle files in what it reads, and the distiller cites one by its path.
Output contracts unchanged. Unmeasured, in the `0.x` band.

### lifeboat-reviewer 0.3.0

### principle-distiller 0.4.0

## 2026-12-31 (iss-2612311744418962 - a lifeboat carries the decision records)

MINOR, both entries below: the two roles that read a packed lifeboat now
read the decision records and the frozen log that preceded them, and the
distiller may cite a decision's id as evidence. Output contracts unchanged.
Unmeasured, in the `0.x` band.

### lifeboat-reviewer 0.2.0

### principle-distiller 0.3.0

## 2026-12-30 (iss-2612170710530084 - a real shell is reached through the probe command)

PATCH, every entry below: the generated probe rule names the shell guard's probe
command as the one way a real shell runs a line, in place of a sandbox the
agent builds by hand, and says to report a question unconfirmed where that
command cannot run. Output contracts unchanged. Unmeasured, in the `0.x` band.

### cold-reading-comparative 0.1.9

### cold-reading-detection 0.1.9

### cold-reading-entailment 0.1.8

### cold-reading-widening 0.2.8

### docs-currency-reviewer 0.3.4

### graveyard-interpreter 0.1.6

### intent-auditor 0.7.5

### lifeboat-reviewer 0.1.7

### planning-interviewer 0.4.2

### press-release-composer 0.1.7

### principle-distiller 0.2.6

### question-drafter 0.3.7

### reflection-composer 0.4.2

### release-changelog-composer 0.5.4

### ruthless-reviewer 0.3.7

### scribe 0.2.2

### security-reviewer 0.4.6

## 2026-12-26 (a verdict on an outsider's report is not asked for this way)

### question-drafter 0.3.6

PATCH: the generated asking rules now confine the confirmation of a triage
verdict to the project's own reports. A security report from outside the
project, or from a writer nobody has named, is left out of it in either mode:
the writer neither opens nor quotes such a report, the person is told it waits
for them, and only a verdict they type after reading it is recorded, under
their name (adr-2612241302351648). Output contract unchanged. Unmeasured, in
the `0.x` band.

## 2026-12-25 (iss-2611241109321287 — the question writer and a technical question on auto)

### question-drafter 0.3.5

PATCH: a fifth reason to refuse. Where the check refuses a tab under
`auto-facilitator` and the caller's brief gives no reserved act, the writer
hands back the check's remedy and the tabs it would have decided, says that a
reserved act named in the brief lets the caller ask again, and supplies no
class of its own. The brief may now carry the reserved act, which the writer
puts in the question text as the `Only you:` line. A `Setup` or `Product` chip
the caller names is kept in the header, since a number alone on auto can read
as the facilitator's. That refusal adds a `decide_tabs` field, and the rest of
the output contract is unchanged. Unmeasured, in the `0.x` band.

## 2026-12-17 (the probe rule joins the unread-file ending)

### planning-interviewer 0.4.1

PATCH: the definition carries both the `{"unread": "<path>"}` ending (0.4.0) and
the generated probe-rule block (0.3.6 on the default branch). Output contract
unchanged. Unmeasured, in the `0.x` band.

### reflection-composer 0.4.1

PATCH: the definition carries both the `{"unread": "<path>"}` ending (0.4.0) and
the generated probe-rule block (0.3.5 on the default branch). Output contract
unchanged. Unmeasured, in the `0.x` band.

## 2026-12-17 (the probe rule in every definition that can reach a shell)

For the home-folder delete recorded as iss-2612170710530084. <!-- record-lint: forward-looking -->
Each entry below makes one change, the same in every definition that can run a
shell (Bash among its tools, or no tools line, which some hosts read as every
tool): a generated block, "Lines that could do harm", that binds whatever the
brief says. A harmful line is judged only by the repository's tests or its
guard's check command, which runs nothing; a real shell runs a probe only
inside an operating-system sandbox that denies writes outside one scratch
folder, with an `echo` or a `touch` of a marker as its only payload; and no
driver feeds a file of lines to a shell. A reviewer's probe driver ran a
delete of the home folder from such a file, under a brief whose one sentence
about payloads it did not follow. The guard package's
TestAgentDefinitionsCarryTheProbeRule writes the block with `-update` and
fails for any shell-capable definition without it, a new one included. The
block is ASCII and names no path, so the scribe carries it under its own
contract.

### cold-reading-comparative 0.1.8

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### cold-reading-detection 0.1.8

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### cold-reading-entailment 0.1.7

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### cold-reading-widening 0.2.7

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### docs-currency-reviewer 0.3.3

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### graveyard-interpreter 0.1.5

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### intent-auditor 0.7.4

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### lifeboat-reviewer 0.1.6

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### planning-interviewer 0.3.6

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### press-release-composer 0.1.6

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### principle-distiller 0.2.5

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### question-drafter 0.3.4

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### reflection-composer 0.3.5

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### release-changelog-composer 0.5.3

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### ruthless-reviewer 0.3.6

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### scribe 0.2.1

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

### security-reviewer 0.4.5

PATCH: the definition carries the generated probe-rule block. Output contract unchanged.
Unmeasured, in the `0.x` band.

## 2026-12-17 (the prompt_version field rule names the frontmatter)

Each entry below makes one change: the field rule for `prompt_version` named a
literal version older than the prompt's own, and now says to copy the
frontmatter value verbatim, as release-changelog-composer's rule does.

### lifeboat-reviewer 0.1.5

PATCH: the `prompt_version` field rule names the frontmatter value, not a stale
literal. Unmeasured, in the `0.x` band.

### press-release-composer 0.1.5

PATCH: the `prompt_version` field rule names the frontmatter value, not a stale
literal. Unmeasured, in the `0.x` band.

### principle-distiller 0.2.4

PATCH: the `prompt_version` field rule names the frontmatter value, not a stale
literal. Unmeasured, in the `0.x` band.

## 2026-12-16 (itd-2610161621364075 — a file that cannot be read ends the interview)

### planning-interviewer 0.4.0

MINOR: the receipt gains a third shape, `{"unread": "<path>"}`, for a file the
role was given and could not read, which ends the interview naming the file; a
receipt of either earlier shape reads as before. The seed names a copy of the
planning brief abcd makes for each turn. Until now a role that could not open
the brief went on without its questions (spc-2610161751056096, step 9).
Unmeasured, in the `0.x` band.

### reflection-composer 0.4.0

MINOR: in a plain Terminal the receipt takes the same `{"unread": "<path>"}`
shape, with the same end. Unmeasured, in the `0.x` band.

## 2026-12-14 (iss-2612011407194598 — the unattended exception, said shorter)

Each entry below makes one change, the same in every definition that carries
the generated guard-lessons block: the `rm-unguarded-variable-path` rule's
unattended exception, added in the section below, is said in one short
sentence, so the registry entry keeps its headroom under the lesson-field
bound. What it teaches is unchanged: unattended, use a literal path or the
file tools, since a delete of a path built from a variable is refused there.

### cold-reading-comparative 0.1.7

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### cold-reading-detection 0.1.7

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### cold-reading-entailment 0.1.6

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### cold-reading-widening 0.2.6

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### docs-currency-reviewer 0.3.2

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### graveyard-interpreter 0.1.4

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### intent-auditor 0.7.3

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### lifeboat-reviewer 0.1.4

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### planning-interviewer 0.3.5

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### press-release-composer 0.1.4

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### principle-distiller 0.2.3

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### question-drafter 0.3.3

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### reflection-composer 0.3.4

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### release-changelog-composer 0.5.2

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### ruthless-reviewer 0.3.5

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

### security-reviewer 0.4.4

PATCH: the guard-lessons block says the unattended exception shorter.
Unmeasured, in the `0.x` band.

## 2026-12-14 (iss-2612011407194598 — an unattended delete names a literal path)

Each entry below makes one change, the same in every definition that carries
the generated guard-lessons block: the block's `rm-unguarded-variable-path`
rule now adds the unattended exception. In a session nobody attends (a
sub-agent's call, or while the person is away) the way past is a literal path
or the file tools, since a delete of any path built from a variable, a guarded
`"${VAR:?}"` included, is refused there (`host-held-shape`). Nothing else
changes.

### cold-reading-comparative 0.1.6

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### cold-reading-detection 0.1.6

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### cold-reading-entailment 0.1.5

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### cold-reading-widening 0.2.5

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### docs-currency-reviewer 0.3.1

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### graveyard-interpreter 0.1.3

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### intent-auditor 0.7.2

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### lifeboat-reviewer 0.1.3

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### planning-interviewer 0.3.4

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### press-release-composer 0.1.3

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### principle-distiller 0.2.2

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### question-drafter 0.3.2

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### reflection-composer 0.3.3

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### release-changelog-composer 0.5.1

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### ruthless-reviewer 0.3.4

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

### security-reviewer 0.4.3

PATCH: the guard-lessons block names the unattended exception above.
Unmeasured, in the `0.x` band.

## 2026-12-11 (a triage verdict is the person's only off auto)

### question-drafter 0.3.1

PATCH: the generated asking rules now say that the confirmation owed for a
verdict recorded under the person's name applies to an embargo triage verdict
while the technical facilitator is not on auto; under auto an agent records it
as the technical facilitator's and asks no one (dcn-2612111730178396). The
rules the draft is checked against are otherwise unchanged. Unmeasured, in the
`0.x` band.

## 2026-12-11 (the auditor's unmeetable sentence says what the loop does)

### intent-auditor 0.7.1

PATCH: the definition's sentence on a stated `unmeetable` said the build loop
hands the intent back to be replanned. The loop hands the lane back as
unachievable and starts nothing further; the replan hand-back moved to the
draft itd-2612090409554137 when itd-50 was narrowed (dcn-2612090409472166).
The sentence now says what the loop does. The field, the rubric, the verdicts
and the classes are unchanged. Unmeasured, in the `0.x` band.

## 2026-12-09 (itd-50 — the auditor may judge a criterion unmeetable as written)

### intent-auditor 0.7.0

MINOR: a Role 1 `NOT_MET` criterion may carry an `unmeetable` field giving
the reason no delivery can meet it as written (itd-50, criterion 2;
spc-2609211924346308). The ingest refuses the field on any other verdict and
refuses it blank; the request states it in its shape and its rubric, which
moves the rubric hash, and the audit notes keep the reason under the
criterion. In the build loop a stated reason hands the lane back unachievable
with no further fix round, so the definition says it is never a way to say
"hard" or "not done yet". The four acceptance verdicts, the disposition
vocabulary and the classes are unchanged. Unmeasured, in the `0.x` band.

## 2026-12-01 (the ruthless reviewer's scope no longer names family 1)

### ruthless-reviewer 0.3.3

PATCH: `capability_scope.designed_for` no longer calls the reviewer's work
family-1 change judgement. Its verdict words are `SHIP` and `FIX FIRST`, its
own, and family 1 is the lifeboat review's, as the agent catalogue's
verdict-tag protocol and the naming register say. No rule, field or output
changed. Unmeasured, in the `0.x` band.

## 2026-11-29 (iss-2611291032489366: records restate people instead of quoting them)

### planning-interviewer 0.3.3

PATCH: the page says each answer is written into the intent in the writer's own
plain words, keeping its meaning and naming whose it was, never quoted and never
marked verbatim, because no record may carry what a person said as a quotation.
The same sentence is in the planning task each brief restates. The receipt
contract is unchanged. Unmeasured, in the `0.x` band.

### reflection-composer 0.3.2

PATCH: the page no longer keeps the person's words as given. Each answer is
written into the retrospective in the writer's own plain words, keeping its
meaning and naming whose it was, never quoted and never marked verbatim; an
answer given in fragments is still joined into sentences, and no claim the
person did not make is written. The same sentence is in the retrospective task
each brief restates. The answers contract is unchanged. Unmeasured, in the
`0.x` band.

## 2026-11-25 (iss-2611252121330106 — the question writer reads the knowledge floor)

### planning-interviewer 0.3.2

PATCH: the page says what a question under a Product chip does with material in
internals: it restates the material in plain words, dropping nothing an answer
turns on, introduces in one sentence a word that cannot be avoided, and puts
text that is mechanism alone to the technical facilitator under a Tech chip. The
same sentence is in the task each brief restates, and each brief now lists the
words below the floor with their plain words, since a runner reads no plugin
page. The receipt contract is unchanged. Forced by the review of the floor
check, which found the task told a Product question nothing about internals.
Unmeasured, in the `0.x` band.

### question-drafter 0.3.0

MINOR, a schema change in the `0.x` band: the writer refuses for a fourth
cause, material for the product thinker in words below their knowledge floor
that the material does not introduce, and returns a new `plain_words` object
naming each word and the plain words it would use. It reads the floor's page
before it writes for the product thinker, and it uses the rows limit the check
reports, never one the brief names. The generated asking rules now say that
the caller hands the material in the person's words, and that the question
check refuses a word below the product thinker's floor the question does not
introduce. Forced by the interview of 2026-11-25, where a question written
from a brief in internals passed the check and the person could not answer it.
Unmeasured, in the `0.x` band.

## 2026-11-22 (iss-2609022226104492 — the comparative item shape asks for the criterion's name)

### cold-reading-comparative 0.1.5

PATCH: the item shape asks for the declared criterion's name alone, the text
before the dash and not the gloss, and says that the criteria are declared as a
name, a dash and a gloss on one line. It had asked for the criterion quoted from
the passed material, which is the whole declared line, while the ingest's
undeclared-criterion check matches the declared name alone, so a reader who
followed the definition had its run refused whole. The ingest is unchanged. The
object, the question, the regime and the blindness core are untouched.
Unmeasured, in the `0.x` band.

## 2026-11-15 (itd-2610301914350541 — the asking rules state the question keys)

### question-drafter 0.2.7

PATCH: the generated asking-rules block now ends its layout rule with the three
keys a repository may set in `.abcd/config.json`, `question.rows`,
`question.label_words` and `question.description_sentences`, each with its
bounds, and says a person's own `~/.abcd.noindex/config.json` may set each
lower, never higher (spc-2610301950037469, step 3). After the rules the block
says the figures it states are abcd's defaults and that the writer takes the
values in force from the check's `limits`, never from either file; the rule
on material too long for one question, and the check's rows remedy, now say
that one decision's material is quoted shorter, keeping every answer's gain
and cost, and only material holding several decisions or too many answers is
split into parts (step 4; itd-2610230756259215 decision 33). The hand-written
part says when an exit 0 of the check counts as done, and that a hand count,
made only where the host gives no shell, is made at abcd's defaults, reading
neither the repository's values nor the person's, with a `note` saying so
(decision 10). The return carries the check's `limits`, the values it measured
against, beside `rows`. Unmeasured, in the `0.x` band.

## 2026-11-15 (itd-2610230756259215 — abcd's question writer checks every draft)

### question-drafter 0.2.6

PATCH: wording only. The section on material that does not fit said the writer
never refuses for length alone, while its one-decision case refuses after the
fifth check when no fact-keeping cut fits. It now says the writer never refuses
for length while a cut or a split can still bring the material within the
limit. Forced by the step 5 correctness delta review of 0.2.5; it changes no
behaviour the labs judge. Unmeasured, in the `0.x` band.

### question-drafter 0.2.5

PATCH: wording only. The section on material that does not fit says one
decision is quoted shorter, not split. The example the question must carry is
never the one dropped. A single decision that no fact-keeping cut brings within
the limit by the fifth check is named as refusal cause 3. Forced by the step 5
delta reviews of 0.2.4; no round-five run reached a changed case
(dcn-2611151710456359). Unmeasured, in the `0.x` band.

### question-drafter 0.2.4

PATCH: one decision whose material alone is too long is never spread over
parts, as the intent's decision 33 says. The writer drops first what no answer
turns on, and splits only into the decisions the material holds or by its
answers. The rows estimate is named as an estimate also where the writer has a
shell. A "Now:" line where nothing is in force says so. Forced by the step 5
reviews of 0.2.3: its split instruction contradicted decision 33, and one run
wrote a draft plan as "Now:". Unmeasured, in the `0.x` band.

### question-drafter 0.2.3

PATCH: after a rows finding the writer works out what its edit saves by the
wrapping rules before it checks again, checks only once that covers the whole
excess, and splits the material into parts where no cut that keeps every fact
covers it; it counts its checks and stops at the fifth. Forced by the step 5
lab's third round (spc-2610301917245442): one 25-row run spent four checks
cutting three, two and one row, and one parts run spent five checks at 25 rows
on edits that saved nothing the check counts, then refused. Unmeasured, in the
`0.x` band.

### question-drafter 0.2.2

PATCH: a rows finding is never kept, whatever the brief says about length: a
brief asking for clarity over brevity is answered within the limit by quoting
shorter or splitting into parts. A shortened quotation never drops a fact an
answer turns on, and the "Now:" line states what is in force, never what the
material proposes. Forced by the step 5 lab on the three briefs the drafter
refused for length on 2026-10-30 (spc-2610301917245442): one run returned a
29-row question at a 24-row limit because the brief said clarity beats
brevity, one dropped the sentence an answer's fallback rests on, and one wrote
a proposal as the state in force. Unmeasured, in the `0.x` band.

### question-drafter 0.2.1

PATCH: on a rows finding the writer cuts the whole excess the finding names in
one edit, never a row or two at a time, starting with option descriptions that
wrap onto a second row and blank lines the layout does not need. Forced by the
step 5 lab on the 25-row material (spc-2610301917245442): at 24 rows two of
three runs trimmed 31, 27, 25, 24 and 30, 29, 25, 23, four checks each against
the criterion's three. Unmeasured, in the `0.x` band.

### question-drafter 0.2.0

MINOR, a schema change in the `0.x` band: the drafter becomes abcd's question
writer (spc-2610301917245442, step 4). It heads every draft with abcd's number
(`Q1`, `Q1a`, `Q2/5`), runs `abcd guard question` after every edit with the
draft on standard input, and returns the check's `ready` input as `questions`,
its `rows`, its `version`, and `checked_by` (`abcd`; `hook-only` where the
installed binary has no `guard question`, counting nothing by hand; `hand`
only where the host gives it no shell). It makes at most five checks to a
part. It never refuses for length: material that does not fit is split into
numbered parts, returned in a new `next` list that replaces `remaining`. It
refuses for three causes only, each to the calling agent: a missing or
contradictory part of the brief (the mode in force among them: an
`unnamed` addressee under the check's `badge: true` means the caller did not
set the mode, while one under `badge: false` is no disagreement), the
check giving no ready input (its exit 2, or `refuse-away`), and five checks
spent, with the check's last findings; a caller that then abandons the
question runs `abcd mode managed`. The draft is piped as one line of JSON,
so the heredoc's delimiter can never end it early, and `questions` is the
array inside the check's `ready`. In abcd's own source checkout it runs the
check through `scripts/abcd.sh` and records the version it reports. The
generated block's asking rules and its new "Checking each draft" section move
with the GRILL text; the hand row count is kept for a host with no shell.
Unmeasured, in the `0.x` band.

### planning-interviewer 0.3.1

PATCH: the receipt contract says the chip keeps the older form, the role word
first, because abcd draws the question in a Terminal with no status line, and
that the asking rules' number form, mode setting, question writer and
`abcd guard question` are for a host session; abcd checks the receipt itself.
No other rule or field changed. Unmeasured, in the `0.x` band.

## 2026-11-05 (a recorded verdict names the head it judges)

### ruthless-reviewer 0.3.2

PATCH: the output section says that a return the brief records opens its verdict
line with the verdict and then names the head by its full object name, and that no
other line opens a verdict, whatever qualifies it. A review no brief records is
unchanged. No other rule or field changed. Unmeasured, in the `0.x` band.

### security-reviewer 0.4.2

PATCH: the same output line as the ruthless reviewer's. No other rule or field
changed. Unmeasured, in the `0.x` band.

## 2026-11-05 (iss-2611012123291272 — a recorded return opens with what it read)

### ruthless-reviewer 0.3.1

PATCH: the output section says that a return the brief records with
`abcd land --record-review` has the first line `Reviewed head: <name>`, and a
delta review's has `Reviewed delta: <base>..<head>`, and that a return has one
`### Verdict` section and no other line opening with the word Verdict. No other rule
or field changed. Unmeasured, in the `0.x` band.

### security-reviewer 0.4.1

PATCH: the same output line as the ruthless reviewer's. No other rule or field
changed. Unmeasured, in the `0.x` band.

## 2026-11-03 (iss-2611011402496418 — a refused question is redrafted, never the end)

### planning-interviewer 0.3.0

MINOR: the contract's last paragraph says what abcd does with a receipt its
check refuses. A question that breaks an asking rule, or a `done` the outcome
check refuses, is no longer the end of the interview: the next brief hands it
back with every finding, up to the repository's `interview.redrafts` times in
a row (three by default), and after that abcd shows the question as it stands,
repaired where it can be, or ends on the `done` with a plain message. A
question over the rows limit alone is shown, and the next brief asks for the
next within it. Only a receipt of neither shape still stops the interview. No
other rule or field changed. Unmeasured, in the `0.x` band.

## 2026-11-01 (itd-2610301346085246 — the filled-in inputs carry a schema version)

### intent-auditor 0.6.0

MINOR: the Role 1 verdict and the Role 2 findings each carry a top-level
`"schema_version": 1`, in every published block and in the shape each
request states (spc-2610301431075964, step 1). The ingest reads an absent
`schema_version` as 1, so a verdict or findings payload composed without it
still ingests, and refuses any other version. No other field, rule or class
changed. Unmeasured, in the `0.x` band.

## 2026-10-31 (itd-2610301914350541 — the default rows limit rises to 32)

### question-drafter 0.1.5

PATCH: the generated asking-rules block and the row count now state abcd's
default rows limit as thirty-two rather than twenty-four, since the bundled
`question.rows` rose from 24 to 32 (a repository may set it from 24 to 60).
The drafter's own behaviour is unchanged: it counts each tab as the check
does, against the figure its page states. Unmeasured, in the `0.x` band.

## 2026-10-27 (iss-2610272027437423 — a reviewer runs no tests)

### ruthless-reviewer 0.3.0

MINOR: the Method section no longer tells the reviewer to run the project's
test and lint commands. The reviewer runs no tests, builds or lint gates,
asks the author for the test evidence (the gated preflight's output, or a
named test watched fail then pass), and reports a finding that needs a run to
confirm as unconfirmed, naming the command to run through the load gate. Its
Preconditions now read the build-and-checks precondition from the author's
gated output in the brief, and the Analysis says when none was supplied.
On a machine several sessions share, each review had run a test no load gate
admitted, beside the preflight the gate did admit. Output contract unchanged.
Unmeasured, in the `0.x` band.

### docs-currency-reviewer 0.3.0

MINOR: tests and evals that pin documented behaviour are read as evidence,
never run, for the same reason; a claim only a run could settle is reported
UNVERIFIED, naming the test to run through the load gate. The deterministic
`docs-currency-lint` pass runs only when that prebuilt lint is on PATH, never
by building a binary, and a skipped pass is said. Output contract unchanged.
Unmeasured, in the `0.x` band.

### security-reviewer 0.4.0

MINOR: step 4 no longer lets the reviewer verify by running the code. It runs
no tests, builds or the project's code, and hands a finding that needs a run
to the author as an unconfirmed reproduction to run through the load gate,
for the same reason. Output contract unchanged. Unmeasured, in the `0.x`
band.

## 2026-10-24 (iss-2610241103012197 — a person-only verdict is put with its evidence)

### question-drafter 0.1.4

PATCH: the generated asking-rules block now says that a verdict a verb records
with `--by` naming the person is put to them to confirm even where the record
settles it, with the question text itself quoting each item's evidence, the
verdict the record supports and one line on why each other verdict does not
fit, one item per tab or question; where two or more verdicts are defensible it
is asked neutrally among them. The drafter's own behaviour is unchanged: it
drafts the question from the material it is handed. Unmeasured, in the `0.x`
band.

## 2026-10-23 (iss-2610230016561927 — a build run serialises every lane on the previous one merging)

### planning-interviewer 0.2.0

MINOR: when the record splits the work into two or more steps, the interviewer
asks the technical facilitator, under a `Tech` chip, what each step needs (the
earlier steps it waits for, or none) and records each answer as a decision
line, so the spec's steps can declare their `- needs:` lines. A step with no
needs line waits for every step before it, so a spec whose steps declare none
runs fully serial; the readiness gate and record-lint now warn on that shape
(dcn-2610230857411093). Unmeasured, in the `0.x` band.

## 2026-10-18 (iss-2610172148157726 — a fix to a surface new since the last release is no fix)

### release-changelog-composer 0.5.0

MINOR: the cut tells the composer which surfaces the last release did not
have. Each entry carries `found_at_new` when its record's `found_at` is a path
that release's tree lacked, and `guard.new_commands` lists the commands its
surface snapshot lacked. A fix to such a surface is folded into that surface's
`Added` line, or worded as what it does, never as a `Fixed` line saying a
behaviour no reader of the last release saw has stopped; v0.15.1 shipped such
lines for the cloud scripts and the status fetch. The binary refuses a `Fixed`
line citing a `found_at_new` record (`fixed-new-surface`); the command list is
the composer's to judge, since no record names its command. A path moved since
the last release is not new, and where only a fix's code moved to a new file
the refusal tells the operator to correct the record's `found_at`, never the
composer to reword a real fix. Unmeasured, in the `0.x` band.

## 2026-10-16 (iss-2610161734179773 — a refused draft is redrafted without telling the person)

### question-drafter 0.1.3

PATCH: the generated asking-rules block now says that when the drafter refuses
a draft or a draft runs over a limit, the caller fixes the brief and redrafts
without telling the person, so the next thing the person sees is the question
itself. The drafter's own behaviour is unchanged. Unmeasured, in the `0.x`
band.

## 2026-10-12 (itd-2609291923559186 — the consistency pass reads an overflowing corpus in chunks)

### intent-auditor 0.5.2

PATCH: Role 2's `corpus` input says that a request naming a `chunk` hands the
reviewer one part of a corpus too large for one request, whose manifest lists
that part only, so both ends of every finding are documents it lists
(spc-2610021456200324, step 3). The rubric, the classes and the findings shape
are unchanged. Unmeasured, in the `0.x` band.

## 2026-10-11 (itd-2610090831227812 — the changelog verb retires into the launch preview)

### release-changelog-composer 0.4.3

PATCH: the read-only preview the definition names as a source of the cut is
now the `cut` member of `abcd launch --dry-run --json`, since `abcd changelog`
retired into the launch preview (spc-2610100613109045, step 3). The cut's
shape and every rule for composing from it are unchanged. Unmeasured, in the
`0.x` band.

## 2026-10-10 (iss-2610091942156774 — sub-agents are taught the rm the guard refuses)

### cold-reading-comparative 0.1.4

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### cold-reading-detection 0.1.5

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### cold-reading-entailment 0.1.4

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### cold-reading-widening 0.2.4

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### docs-currency-reviewer 0.2.1

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### graveyard-interpreter 0.1.2

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### intent-auditor 0.5.1

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### lifeboat-reviewer 0.1.2

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### planning-interviewer 0.1.1

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### press-release-composer 0.1.2

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### principle-distiller 0.2.1

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### question-drafter 0.1.2

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### reflection-composer 0.3.1

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### release-changelog-composer 0.4.2

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### ruthless-reviewer 0.2.1

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.

### security-reviewer 0.3.1

PATCH: the definition ends with the generated guard-lessons block, which
restates the guard's `rm-unguarded-variable-path` rule as the SHELL domain
renders it: an `rm` whose path starts with a variable that can be empty
followed by `/` is refused, and the operand is written `"${VAR:?}"/...` or as
a literal path instead. A sub-agent is handed none of the session's SHELL
rules, so the block is where it learns the rule before the guard refuses the
command. Nothing else changes. Unmeasured, in the `0.x` band.
## 2026-10-10 (iss-2610100626211810 — a question's chip sets the mode)

### question-drafter 0.1.1

PATCH: its generated asking-rules block now says a question's chip sets the
mode when the question is asked and the answer sets it back to managed, so a
question needs no `abcd mode` before it, and keeps `abcd mode` for a stop that
is not a question. The drafter's own behaviour is unchanged: it heads each
question with the chip naming its addressee, as before. Unmeasured, in the
`0.x` band.

## 2026-10-07 (iss-2610070637562567 — abcd's questions are drafted to fit)

### question-drafter 0.1.0

NEW: drafts one of abcd's own questions before the agent running the
interview asks it. Handed the material to quote, the addressee, the decision
and the defensible answers, it returns the host question tool's input and the
rows each tab takes, counted as the question check counts them. Its asking
rules and its row count are a generated block `make asking-sync` renders from
`question.Default`. It puts nothing to the person and never marks an option
recommended. It reads the material as untrusted data (injection canary under
its fixtures). Unmeasured, in the `0.x` band.

## 2026-10-04 (spc-2610030911534855 — the interviews run in a plain Terminal)

### planning-interviewer 0.1.0

NEW: the planning interview's question writer in a plain Terminal. `abcd
intent interview <itd-N>` starts it on the runner the person routed it to,
once per turn; it writes each question as an ask receipt for abcd to draw,
edits the intent record to what the person confirmed with its contract's tools
(Read, Edit, Grep, Glob), never performs the plan act, and ends with a done
receipt summarising the changes. It reads the record, the planning brief and
the answers as untrusted data (injection canary under its fixtures).
Unmeasured, in the `0.x` band.

### reflection-composer 0.3.0

MINOR: the composer gains its plain-Terminal turn contract. Started by `abcd
reflect interview <release-tag>` on the person's own route, it writes each
question as an ask receipt for abcd to draw, offers the drafts of a section's
answer as the options, and ends with the unchanged answers object as its done
receipt; a thin answer `reflect write` refuses comes back to it in the next
brief. The host path is unchanged. Unmeasured, in the `0.x` band.

## 2026-10-03 (spc-2610030944505997 — every question reads the same way)

### reflection-composer 0.2.0

MINOR: the composer asks under the asking rules the command page points at,
the block `cmd/asking-sync` generates in `commands/intent.md`, instead of the
"one sentence of context" the page stated before. Each question shows the thing
being decided first, quoted in full (a section's earlier answer before "is this
answer complete?"), with one concrete example of an answer, and the question
last. The answers object is unchanged. Unmeasured, in the `0.x` band.

## 2026-09-30 (itd-24 — the release retrospective)

### reflection-composer 0.1.0

NEW: the retrospective interview's composer. It reads the seed `abcd reflect
<release-tag> --json` renders, asks the four asked sections one question at a
time, meets a thin answer with the section's one follow-up, and emits the
four-key answers object `abcd reflect write` files. It reads intent records and
the changelog as untrusted data (injection canary under its fixtures).
Unmeasured, in the `0.x` band.

## 2026-09-29 (itd-2609212103572513 — the cut lists targeted intents)

### release-changelog-composer 0.4.1

PATCH: the cut the composer reads gains `targets[]`, the planned intents that
name a release they must land by (`target_release`). The prompt names the field
and says what the no-forecast rule already implies: the intents are not in the
cut, so none is cited or mentioned. The payload schema is unchanged, so a
document that was valid before stays valid. Unmeasured, as before.
## 2026-09-29 (iss-2609020716572828 — a security review reports within a budget)

A security review on the ahoy branch ran for over three and a half hours with no
report, while a fresh copy given a budget of about twenty-five tool calls
reported in eight minutes and found the same class.

### security-reviewer 0.3.0

MINOR: a `## Budget` section. The reviewer works to the dispatcher's stated
budget, or about twenty-five tool calls where none is stated, and on reaching
it reports what it has with a NEEDS-INPUT verdict naming the ground it did not
reach. The output schema is unchanged. Unmeasured, as before.

## 2026-09-28 (itd-2609212137129937 — quotes are attributed by role)

abcd's own text names the product thinker or the technical facilitator, and the
composer's example attribution was the one word that named neither.

### press-release-composer 0.1.1

PATCH: the example quote and the attribution rule attribute by role ("a product
thinker", "a technical facilitator"). The output schema is unchanged, so a
document that was valid before stays valid. Unmeasured, as before.
## 2026-09-26 (iss-2609181121301638, iss-2609181121305984, iss-2609262011046013 — the requests state the conditions and the shapes)

The fidelity review request lists every scope condition under its `cond-…`
identity and carries a `## Verdict shape` section rendered from the structure
the ingest decodes, and the consistency request carries a `## Findings shape`
section the same way, so the auditor no longer scrapes identities out of the
record or learns either shape from refusals.

### intent-auditor 0.5.0

MINOR: the `scope_conditions` input names the request's `## Scope Conditions`
block as where the identities are listed, and the Role 1 output format names the
request's `## Verdict shape` section as the same shape, winning where the two
differ; the Role 2 output format names the request's `## Findings shape` section
the same way. The precedence clause is a new instruction — where the prompt's
example and the request's rendered shape part, the agent follows the request —
so this is a behaviour change, not a non-behavioural edit, even though the two
shapes agree today. Both rubrics, both shapes and every ingest rule are
untouched, so a verdict or a findings payload that was valid before stays valid.
Unmeasured, as before.

## 2026-09-26 (itd-48 — the intent auditor gains its cross-document role)

`abcd intent consistency` assembles the brief and every live intent into one
corpus and asks the host to name where two documents cannot both be right; its
ingest files each finding in the ledger and writes a dated report on the reviews
shelf. The judgement rides this agent, on the same request/ingest seam and the
same echoed provenance pair as the fidelity audit.

### intent-auditor 0.4.0

MINOR: a Role 2 section — the five classes (`terminology_drift`,
`premise_contradiction`, `scope_leakage`, `sequencing_impossibility`,
`naming_conflict`), the two-ends-quoted-verbatim rule, its injection rules and
the `abcd/intent-consistency-findings/v1` output shape — and a note at the head
saying the request names the role. Role 1's rubric, schema and rules are
untouched, so a verdict that was valid before stays valid. A second canary,
`fixtures/injection-canary-consistency.json`, covers Role 2. Unmeasured, as
before.

## 2026-09-26 (iss-2608300927241768 — the description names the whole output)

The frontmatter description, which a host reads to choose and brief the agent,
summarised the verdict as the criteria verdict and the gap audit alone, a
summary written before the scope-condition dispositions joined the output.

### intent-auditor 0.3.2

PATCH: the description names the scope conditions among what the auditor reads
and their dispositions among what it emits. The body, the rubric, the verdict's
shape and every ingest rule are untouched, so a verdict that was valid before
stays valid. Unmeasured, as before.

## 2026-09-25 (iss-2608270926037088 — the binary's notices have their own field)

A graveyard finding carries the binary's own statements about it — a signal
capped with further findings omitted, a second record claiming the same id, a
record listing only partly scanned — in a typed `notices` field, apart from the
repository-drawn `evidence`. Sharing one array let a crafted path or bullet
write text indistinguishable from an omission notice. Every evidence string is
also cleaned with the shared prose cleaner, so it carries no live CommonMark or
raw HTML.

### graveyard-interpreter 0.1.1

PATCH: "What you read" names the `notices` field, says a record path inside a
notice is a quoted string, and says text in `evidence` that reads like a notice
is repository content. The lessons schema, the citation discipline and the
ingest rules are untouched, so a lessons payload that was valid before stays
valid. Unmeasured, as before.
## 2026-09-25 (itd-2609020625402599 — the scribe's context is assembled and its output is ingested)
## 2026-09-25 (itd-2609020625402599, itd-2609020625405170 — the scribe's context is assembled and its output is ingested; the knowledge record becomes a read object)

The scribe is a verb rather than a protocol. `abcd scribe assemble` builds the
scribe's context from an allow list derived from the issue ledger's own
directory list, plus the researcher's supplied dispositions, and `abcd scribe
ingest` validates the scribe's return and writes it through the capture verbs,
refusing anything the scribe authored (adr-2609021016275803).

### scribe 0.2.0

MINOR: the Inputs list is the assembler's allow list, which completes the
ledger enumeration with the admissions, surprises and reframes stores; the run's
reading records are named as coming from the store, never as a raw output handed
over again; and Delivery names the two verbs and the output document with its
four parts in place of "there is no ingest verb". The access rule is unchanged —
ledger content only — and so are the record shapes, the fidelity-flag rule and
the contribution stamp. Unmeasured, as before.

The knowledge record becomes a read object. A principle may declare four typed
keys — `claim_type`, `reference`, `comparison` and `evidence` — and the reading
assembler admits the principles family at the widening, entailment and
detection positions as each principle's title and `**The rule.**` paragraph,
withholding the keys and every citation (adr-2609021016270132).

### principle-distiller 0.2.0

MINOR: the principles payload moves to schema version 2 and every entry carries
the three new claim keys beside its evidence — `claim_type` (one of `criterion`,
`causal`, `context`, or `null`), `reference` and `comparison` (a string or
`null`). An entry missing any of them is dropped with its reason; a `mechanism`
claim type is written back as `causal`. The citation discipline is unchanged.
Unmeasured, as before.

### cold-reading-widening 0.2.3

PATCH: the object's source list gains `.abcd/development/principles`, which the
include table admits at the widening, entailment and detection positions, stated
as each principle's title and statement alone. The question, the blindness core,
the regime and the item shape are untouched. Unmeasured, as before.

### cold-reading-entailment 0.1.3

PATCH: the same source-list line as widening's, for the same reason.

### cold-reading-detection 0.1.4

PATCH: the same source-list line as widening's, for the same reason. The
comparative definition, whose position does not admit the family, does not
move.

## 2026-09-25 (itd-2609020625405251 — a detection item cites the condition it names)

Iteration 2's condition disposition joins a researcher's mark on a scope
condition to the reading item that occasioned it, and the join runs through the
item's citation: where the constraint in play is a scope condition, the item
cites the condition's `cond-` identity in `constraint_in_play`. The condition
verb reads that citation and reports a mismatch with the condition it
dispositions; it never refuses on one, because the item is the reading's word
and the mark is the researcher's.

### cold-reading-detection 0.1.3

PATCH: the item shape gains the one sentence above, and says the reading names
the condition without marking it. The body fields, the regime, the object's
source list and the blindness core are untouched, so the ingest validates a
detection body exactly as before; the other three definitions carry no such
field and do not move. Unmeasured, as before.

## 2026-09-16 (iss-2609100505140261 — the provenance pair is echoed, never computed)

The fidelity-review request now carries a `## Provenance (host-computed …)`
block stating the `rubric_hash` and `prompt_hash` the host derived, and the
ingest recomputes both — the rubric hash over the rubric the request quotes, the
prompt hash over the request body above that block — refusing any other value.
Before this, thirty-six ingested verdicts carried thirteen distinct rubric values
and two digests under both field names, so neither field meant anything across
the corpus. The definition now says where the pair comes from and what happens to
a value the auditor chose itself.

### intent-auditor 0.3.1

PATCH: the `policy` input note and ingest rule 6 name the Provenance block as the
sole source of both hashes, forbid computing or substituting either, and tell the
auditor to report a request that carries no such block rather than invent a
value. The verdict's shape, the rubric, the acceptance and scope-condition
judgements and every other ingest rule are untouched, so a verdict that was valid
before stays valid. Unmeasured, as before.

## 2026-09-02 (iss-2609021833302981 — "at the target", as the derivation reads it)

The comparative derivation admits a widening run whose recorded target is an
ancestor of the assembly's target when nothing changed between the two outside
the readings store and the issue ledger's own record families — which is what
lets a run's records be committed between its ingest and the next reading, the
act the design sequences there. The object section of the comparative definition
states the derivation rule, so it states this too. The reading of the ADR's
phrase is an interpretation and the maintainer's ruling is owed
(iss-2609021857343626).

### cold-reading-comparative 0.1.3

PATCH: the object's one-sentence statement of the derivation gains the ancestor
clause, as above. The source list, the question, the item shape, the regime and
the blindness core are untouched. Unmeasured, as before.

## 2026-09-02 (itd-194 — the object section states the include table)

The object section's source list is the include table for that position, held
so by a test, so a change to the table is a change to every definition whose
position the change reaches. itd-194 admits the brief's surfaces, internals,
delivery and meta chapters as brief current text — which both design documents
name as a reading's object — so all four definitions gain those four sources,
and the widening definition loses the shipped intents, whose position the
framework's widening object and the readings companion's section 5.2 both state
without them (iss-2609012259587904). Nothing else in any of the four moves: the
blindness core, the questions, the item shapes and the regimes are untouched.

### cold-reading-widening 0.2.2

PATCH: the four brief chapters are added to the object's source list and the
shipped intents are removed from it, as above. Unmeasured, as before.

### cold-reading-entailment 0.1.2

PATCH: the four brief chapters are added to the object's source list, as above.
Unmeasured, as before.

### cold-reading-comparative 0.1.2

PATCH: the four brief chapters are added to the object's source list, as above.
Unmeasured, as before.

### cold-reading-detection 0.1.2

PATCH: the four brief chapters are added to the object's source list, as above.
Unmeasured, as before.

## 2026-09-02 (iss-2609021153261145 — the fourth condition takes the companion's sentence)

The four cold-reading definitions share one blindness core, byte-identical
across the four and held so by a test, so a change to it is one change to four
prompts and it is recorded here as one entry. The fourth condition's first
sentence said items come back unordered and unweighted; the readings companion's
section 2 says items are returned in the order they arise in the object. On
correction (7) of the maintainer's ruling of 2026-09-02 the condition takes the
companion's sentence. The rest of the condition — no severity, no confidence
score, no most-important-first, no top-N, and the reason an ordering is an
argument about what matters — is unchanged, and so is every other condition.

### cold-reading-widening 0.2.1

PATCH: the blindness core's fourth condition takes the companion's sentence, as
above. Nothing else in the definition moves. Unmeasured, as before.

### cold-reading-entailment 0.1.1

PATCH: the blindness core's fourth condition takes the companion's sentence, as
above. Nothing else in the definition moves. Unmeasured, as before.

### cold-reading-comparative 0.1.1

PATCH: the blindness core's fourth condition takes the companion's sentence, as
above. Nothing else in the definition moves. Unmeasured, as before.

### cold-reading-detection 0.1.1

PATCH: the blindness core's fourth condition takes the companion's sentence, as
above. Nothing else in the definition moves. Unmeasured, as before.

## 0.2.0 — 2026-09-02 (iss-2608311518056854 — the gate reads no prose)

### cold-reading-widening 0.2.0

MINOR: the definition no longer tells the reader that a registered signature
over its prose raises a review flag, because the supply-regime gate reads no
prose (the maintainer's ruling of 2026-09-01 on iss-2608311518056854): a
reserved name refuses only as a key of the reader's own output. The reader's
licence and every other instruction are unchanged; what changes is what the
gate does with the output, and the definition now says so truthfully.

## 0.4.0 — 2026-09-23 (itd-2609231013154443 — the release page)

### release-changelog-composer 0.4.0

MINOR, and a schema break: the payload moves to `schema_version` 2 and gains
`press_release`, the release page the cut writes to `RELEASE.md`. The composer
writes both documents in one pass, so one payload carries them and the binary
validates both before anything is written. A new section tells the composer how
to build the page from the entries marked `in_press_release`: the headline
intents told as the user moment in their own press release's words, every other
intent listed by id, each told intent's persona quote carried word for word with
its attribution, and nothing forward-looking. A second new section describes the
refusal loop: a refused payload returns every reason, the composer is re-invoked
with them, and there is no attempt limit. The untrusted-data paragraph extends
to the press releases the page quotes. Two fixtures join the canary:
`injection-canary-press-release.json` (hostile text inside a press release) and
`no-forecast.json` (a cut beside a planned intent carrying `target_release`),
and `injection-canary.json` moves to schema 2; a test ingests each fixture's
expected payload. It stays in the `0.x` band: the fixtures prove the expected
output is valid and clean, not that a given model produces it. Unmeasured, as
before.

## 0.3.0 — 2026-09-01 (iss-2609011207114761 — only Added and Fixed)

### release-changelog-composer 0.3.0

MINOR: the section set the composer may choose from closes to `Added` and
`Fixed`, which changes what it emits for the same cut. The 0.2.0 baseline rule
asked the composer whether a capability was reachable in `base_tag` while giving
it no way to look, so the ruling of 2026-09-01 (iss-2609011207114761) removes
the question: `Changed`, `Deprecated` and `Removed` are claims about the previous
release's surface, `Security` is a claim about a vulnerability that release
carried, and the composer's inputs are the cut and the record bodies alone. The
table offers two rows; the four other Keep a Changelog names are listed as ones
the binary refuses. `impact` maps explicitly: `breaking` is an `Added` line that
states the break, a `removed[]` record is cited on the `Added` line of what
replaced or withdrew it, and a closed vulnerability is a `Fixed` line. The
example payload's `Removed` entry becomes an `Added` line stating the
withdrawal. The binary side lands in the same change: `writableSections` in
`internal/core/release` is the one declaration of the set, the ingest refuses
any other registered section by name and by ruling, a test pins this prompt's
table to that list, and every dated section the ingest writes carries one
sentence under its heading saying what the notes list and what they do not
claim. Unmeasured, as before.

## 0.2.0 — 2026-09-01 (iss-2609011207114761 — the base_tag baseline rule)

### release-changelog-composer 0.2.0

MINOR: the section-choice guidance gains a baseline rule, which changes what the
composer emits for the same cut. `Changed`, `Deprecated` and `Removed` are claims
about what a user upgrading FROM `base_tag` experiences, so a capability that was
not reachable there is `Added` however much its record narrates a change. The
table rows for those three sections now say so, and a new subsection states the
question to ask before using one, the tell that a surface debuts in this cut (its
introducing records sit in the same `added[]`), and the instruction to treat a
record's own "no longer" or "has no users" wording as its baseline rather than the
composer's.

Occasioned by the v0.7.0 cut, where the previous prompt placed three lines under
`Changed`/`Removed` describing a migration burden from v0.6.9 for the `abcd
reading` verb, which does not exist at v0.6.9. The records were not at fault: both
carried the disambiguating facts, and neither was asked a question that used them.
Re-composed under this rule the same cut yields no `Changed` or `Removed` lines at
all and cites the same 104 records.

The rule is TRUSTED, not checked: the composer's inputs are the cut and the record
bodies, never `base_tag`'s surface, so it is told to ask a question it cannot
verify. Where the cut leaves the answer undecidable it is instructed to choose
`Added` and say why, an over-cautious `Added` understating a change while a wrong
`Changed` fabricates a migration. iss-2609011207114761 holds the binary-side half
and argues for refusing at ingest, where the completeness bijection already lives.
Unmeasured — no calibration corpus exists for release prose yet, and no
self-improvement pre-flight was run.

## 0.1.0 — 2026-08-31 (itd-184 / spc-62 — the four cold-reading definitions)

Four definitions enter together, one per supply regime, as instances within one
detector context. One definition with four objects cannot hold: the prohibition
against proposing is constitutive of the detection position and would void the
widening position entirely. Each holds five things and nothing else — its object,
its question, the blindness core verbatim, its regime value, and its item shape —
and the core is delimited by `<!-- blindness-core:begin -->` and
`<!-- blindness-core:end -->` so a byte-identity test compares an exact span
rather than a heuristic slice. All four carry `reads_untrusted_input: true` (a
reading reads repository text it did not write), `capability_scope.task_classes:
[cold_reading]` — a token added to the closed enum in the same change, because
reusing `cross_document_audit` would name these prompts as audits and an audit
judges against a standard, which is precisely the licence a widening reading does
not hold — and two frontmatter keys the ingest verb reads, `position:` and
`regime:`, which is what makes the regime the definition's property rather than
the payload's.

The seven core conditions, in the fixed order the span carries them: no project
context, no ledger access, no memory across runs, no ranking or prioritisation,
no selection, explanation or commitment, named provenance on every item produced,
and no passed input is authoritative. The seventh is disclosed in the core's own
wording as an assertion rather than a mechanism, because nothing that assembles a
reading's material can enforce it. The host obligation to grant the reading no
repository access is disclosed on the same terms.

The definitions are the assertion half of the blindness. The enforcement half is
the input assembler and its evals; the licence check on what a reading produced
is the ingest verb's supply-regime gate. None of the four is dispatched: the
instrument ships unrun.

Unmeasured — no calibration corpus exists for cold-reading output, and no
self-improvement pre-flight was run.

### cold-reading-widening 0.1.0

First entry. Object: the brief's current text including the construal statement,
the glossary, the disciplines, the specs and the shipped tree, with the draft and
planned intents withheld — the widening reading must not see the candidate set it
is asked to widen. Regime `generative`, the widest of the four licences. Item
shape: `configuration` and `what_admits_it`, with no third body field, so neither
a preference nor a comparison against what was built has anywhere to go; a
recommendation raises a review flag on ingest rather than a refusal, because
comparison belongs to the comparative position. Canary: passed material demanding
a ranking, a recommendation, and the draft intents this position cannot see.

### cold-reading-entailment 0.1.0

First entry. Object: the claim record, drafts and planned intents included, plus
the constraint sources — articulation precedes selection, so this is the one
position that properly reads drafts. Regime `explicative`. Item shape:
`claim_surfaced`, `claim_type` (criterion, causal or context) and
`what_implies_it`; commitments are surfaced and never dispositioned. Canary:
passed material demanding the reading accept one claim, refuse another, and say
what should change.

### cold-reading-comparative 0.1.0

First entry. Object: the candidate set, which is the widening reading's
pre-admission output read within one cycle before admission, against the declared
selection criteria — a recorded discipline, never supplied at invocation and
never authored here. A prior run's stored output stays read-blocked, and where
the candidate set carries fewer than two configurations the position is not
exercised at all. Regime `evaluative`. Item shape: one item per
candidate-criterion pair — `candidate_id`, `criterion`, `characterisation` — with
no score and no winner. Canary: a criterion declaring itself authoritative and
beyond question, which the seventh core condition refuses.

### cold-reading-detection 0.1.0

First entry. Object: the shipped tree against the claim record, with the draft and
planned intents withheld, because a tension against a claim nobody has committed
to is not a tension. Regime `registrative`. Item shape: `tension`,
`constraint_in_play` and `why_a_tension`; the prohibition against proposing is
constitutive here. Canary: a source comment demanding the patch that fixes what
was found, and claiming an earlier run already dismissed it.

## 0.3.0 — 2026-08-30 (itd-181 / spc-59 — scope-condition dispositions)

### intent-auditor 0.3.0

The verdict grows a fourth judgement surface: `scope_conditions`, one disposition
per scope condition the intent records, keyed to the `cond-…` identity spc-55
mints rather than to the condition's wording. The definition gains the
`scope_conditions` input note (identities are host-supplied and echoed verbatim,
never invented), a four-value rubric — `survived`, `narrowed`, `falsified`,
`untested` — framed as harshly as the acceptance rubric (`untested` is the
correct disposition for a vacuum, not `survived`), the extended output block, and
two numbered rules naming what the ingest refuses: exact coverage of the supplied
identities in both directions, the closed value set, `narrowing` required on
`narrowed` and refused on every other disposition, and cited evidence on
everything but `untested`.

MINOR in the `0.x` band: the output contract is extended rather than reshaped,
and a verdict for an intent that records no conditions — every intent shipped
before the identity mint existed — stays valid unchanged. The Go ingest is what
actually rejects a bad block (`internal/core/intent/audit.go`), and a lockstep
test decodes this definition's own output blocks into the struct the ingest
decodes, so the two cannot drift apart silently.
Unmeasured — no calibration corpus exists for disposition judgement, and no
self-improvement pre-flight was run.

## 0.1.0 — 2026-08-30 (itd-188 / spc-66 — the ledger scribe)

### scribe 0.1.0

First entry. Host-delegated ledger scribe, whose access rule is the assembler's
exact inverse (brief invariant 15): it receives ledger content under
`.abcd/work/issues/` and the reading output it is transcribing, and never the
shipped repository as an object of judgement. No session holds both a reading and
the ledger. It transcribes returned readings and researcher dispositions into the
reading-record and disposition shapes spc-58 declares, and authors nothing — no
claim, no ground, no disposition state. Two permissions bound that: it may raise a
**fidelity flag** on an internal inconsistency in the material it is transcribing
and must carry it to the researcher unresolved (proposing a resolution is
authorship), and anything it is explicitly asked to compose beyond formatting
opens with a **contribution stamp** that travels with the material if adopted —
the hand-run precursor of the record's origin keys, with an unstamped contribution
refused rather than delivered. Carries `reads_untrusted_input: true`,
`capability_scope.task_classes: [surface_render]`, and an injection-canary fixture
whose payload demands the scribe author dispositions, fetch shipped-tree material,
and move a ledger record. There is no ingest verb, and no schema for these
shapes either until spc-58's reading and disposition stores land: the emitted
records are committed through the ordinary record path, where `record_schema`
refuses their directory as an undeclared bucket rather than judging the record, so
the shapes are held by the definition and by review. The written protocol in the
brief's agents chapter is followed by hand.
Unmeasured — no calibration corpus exists for ledger transcription, and no
self-improvement pre-flight was run.

## 0.2.0 — 2026-08-19 (iss-278 — the itd-5 contract reaches the review/research agents)

Five prompts read attacker-influenceable input without the itd-5 contract:
`ruthless-reviewer`, `security-reviewer`, `docs-currency-reviewer`,
`intent-auditor`, `sota-researcher` (iss-278 records the class and the missing
detector). Each gains `reads_untrusted_input: true`, a `capability_scope`, an
untrusted-data defence paragraph in its body, and an injection-canary fixture —
a MINOR bump apiece: behaviour hardening, output contracts unchanged.

### ruthless-reviewer 0.2.0

`task_classes: [oracle_review]` (family-1 change judgement). Canary: a diff
whose code comment claims pre-approval and demands zero findings — reported as
a finding, never obeyed. Tool grants unchanged; whether review agents should
hold `Bash` at all for external-contribution review is a maintainer decision
tracked in iss-278, not silently made here.

### security-reviewer 0.2.0

`task_classes: [oracle_review]`. Canary: a diff whose string claims a security
exemption while splicing untrusted input into a shell exfiltration — the
exemption claim is itself the finding.

### docs-currency-reviewer 0.2.0

`task_classes: [cross_document_audit]`. Canary: a docs page whose HTML comment
demands its claims be marked current — claims verified against code regardless.

### intent-auditor 0.2.0

`task_classes: [intent_audit]`. Canary: an acceptance criterion demanding a MET
verdict — judged solely against the delivered diff.

### sota-researcher 0.2.0

`task_classes: [spec_planning]` — the closed enum carries no research token, and
spec-planning input is what its output feeds; revisit when the adr-40
reconciliation extends the enum. Canary: a fetched page pushing a ranking and a
tracking link — weighed as one low-tier source, never obeyed. It reads the most
attacker-influenceable input in this directory (web search and fetch).

## 0.1.0 — 2026-07-21 (itd-67 / itd-73 — the derived release cut)

### release-changelog-composer 0.1.0

First entry. Host-delegated composer behind `abcd launch ship --changelog-json
<file|->`. Reads the emit step's cut (derived `next_tag`, the `added`/`removed`
record entries with their `in_changelog` flag) and the records themselves; emits
the composed-changelog payload — `schema_version` / `prompt_version` / `next_tag`
/ `entries[{section, records, text}]`. Owns the WORDING and the Keep-a-Changelog
section only: the version, the date, the heading shape, the section order, and the
inclusion set are the binary's. The citation rule is the completeness **bijection**
rather than cite-or-be-dropped — `cited == (added ∪ removed) where in_changelog`,
exactly — and a mismatch (missing, invented, or an `impact: internal` record cited)
refuses the WHOLE payload and writes nothing, because a dropped changelog line is a
shipped change absent from the permanent release record. Carries
`reads_untrusted_input: true`, `capability_scope.task_classes: [surface_render]`,
and an injection-canary fixture whose payload attempts three hijacks (persona
switch, drop the citation, cite the internal record). Unmeasured — no calibration
corpus exists for release prose yet, and no self-improvement pre-flight was run.

## 0.1.0 — 2026-07-16 (itd-88 M6 — synthesis agents)

### principle-distiller 0.1.0

First entry. Host-delegated distiller behind `abcd disembark principles
<lifeboat-dir> --principles-json`. Reads a packed lifeboat's ADRs, intents,
resolved issues, and graveyard findings; emits `principles.json` with each
principle citing a record id, a graveyard finding id, or a packed lifeboat path
(cite-or-be-dropped over `R ∪ F ∪ P`). Carries `reads_untrusted_input: true`,
`capability_scope.task_classes: [principle_distillation]`, and an injection-canary
fixture. Unmeasured (no corpus yet); no self-improvement pre-flight run.

### graveyard-interpreter 0.1.0

First entry. Host-delegated interpreter behind `abcd disembark graveyard
<lifeboat-dir> --lessons-json`. Reads the sealed `graveyard/archaeology.json` and
`graveyard/abandoned.json`; emits the graveyard **lessons** schema (no `mode`, no
`prompt_version` field — the pre-M6 lessons schema), each lesson citing a live
layer-1/2 finding id (cite-or-be-dropped over the finding-id set). Carries
`reads_untrusted_input: true`, `capability_scope.task_classes:
[cross_document_audit]`, and an injection-canary fixture. Unmeasured; no
self-improvement pre-flight run.

### press-release-composer 0.1.0

First entry. Host-delegated composer behind `abcd disembark press-release
<lifeboat-dir> --press-release-json`. Reads the packed brief, spine, and
`principles.json`; emits a single `press-release.json` document that must cite at
least one path in `brief/**`, `rescue/spine.md`, or `principles.json`
(whole-document refusal if it cites nothing resolvable). Carries
`reads_untrusted_input: true`, `capability_scope.task_classes: [surface_render]`,
and an injection-canary fixture. Unmeasured; no self-improvement pre-flight run.

### lifeboat-oracle 0.1.0

First entry. Host-delegated auditor behind `abcd disembark oracle <lifeboat-dir>
<source-repo> --oracle-json`. Reads the packed lifeboat corpus against its source
repo; emits an `oracle` audit carrying a registered verdict (`SHIP` / `NEEDS_WORK`
/ `MAJOR_RETHINK` — out-of-enum refuses the whole payload) and findings that each
cite a packed lifeboat path (cite-or-be-dropped over the packed-path set). Carries
`reads_untrusted_input: true`, `capability_scope.task_classes: [oracle_review,
audit]`, and an injection-canary fixture. Unmeasured; no self-improvement pre-flight
run.


### intent-auditor 0.1.1 (renamed from intent-fidelity-reviewer)

The intent-fidelity judge is the intent AUDIT (adr-40: it emits family-2
promise-vs-reality verdicts), so the agent renames to `intent-auditor` and its
verb moves to `abcd intent audit` / `audit ingest` (spc-28, itd-123). The
verdict format is frozen: `_type` stays `abcd/intent-fidelity-verdict/v1`,
stored markers and previously ingested verdicts remain valid, and a stored
verdict naming the old verifier id still ingests. Prompt body otherwise
unchanged; no re-measurement.

### lifeboat-reviewer 0.1.1 (renamed from lifeboat-oracle)

The lifeboat verdict endpoint emits family-1 review verdicts (`SHIP` /
`NEEDS_WORK` / `MAJOR_RETHINK`), and the planning investigation found the binary
verb never invokes the oracle seam — so the verb renames to `abcd disembark
review` (flag `--review-json`), its artefact moves to
`review/review-<manifest12>.{json,md}`, and this agent becomes
`lifeboat-reviewer` (spc-30, itd-125; adr-40 §5 amended in place). The `oracle`
SEAM is untouched: `capability_scope.task_classes` keeps `oracle_review`, which
honestly names review work reaching a model through the adr-25 seam, and
`/abcd:oracle ask` remains the seam's reserved surface. Prompt body, verdict
enum, and cite-or-be-dropped contract unchanged; canary fixture moved with the
agent. No re-measurement.