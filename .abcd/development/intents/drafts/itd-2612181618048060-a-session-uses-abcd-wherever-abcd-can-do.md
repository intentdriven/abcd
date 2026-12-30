---
id: itd-2612181618048060
slug: a-session-uses-abcd-wherever-abcd-can-do
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609221656361680, itd-2610301428378830]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# Sessions use abcd where it exists

## Press Release

> A session uses abcd's command wherever doing the act by hand would skip a check or a record the repository relies on. When abcd refuses on purpose, the reason is followed, never worked round. When abcd is broken, the act may be done by hand, the check is still kept, and one line notes it. When abcd works but could be better, it is used and the improvement is proposed. abcd notes its own faults on the owner's computer, the owner chooses what reaches abcd's own repository, and when a release holds the repair, abcd says so and closes the note.

## Why This Matters

> A session that does by hand what abcd already does skips the checks abcd's route carries, and a session that works round a broken abcd leaves no trace unless it remembers to. A session has briefed its own reviewers instead of taking abcd's brief, and has opened a pull request by hand where `abcd land` opens none itself. The principle that a workaround records the defect covers abcd breaking, but it relies on the session to do the recording, and nothing stops a raw command that skips a check.

## Mechanism

> We expect sessions to keep abcd's checks when the stop is short and certain, and abcd's faults to reach a repair when abcd notes them itself, because a note that waits for a session to remember is usually not written. This would be shown wrong if, over a week of sessions on a repository abcd manages, a listed act ran by hand with its check not held and the guard in reach of it, or a fault of abcd's own left no note.

## Scope Conditions

- Agent sessions and drives in a repository abcd manages are stopped at the shell guard's seam. A person's manual work never reaches that seam, since the guard sees only what a host hook hands it, so for a person the rule is held where the work must pass abcd's own gates (the pre-push receipt gate, the landing review gate and the record gates), and the guard is not extended into a person's shell.
- The stop list is short and closed, ships beside the guard's hazard registry, and takes an act only where abcd's route for it carries a check or a record the repository relies on.
- A bypass abcd cannot see is out of the guard's reach and stays with the principle and the gates: an act done outside the shell, a file written by an editor tool, and the same act reached by another command inside the shell, such as `gh api` on the pulls endpoint or a script file.
- abcd can note a fault it sees itself. A wrong answer that exits 0 is noted only when somebody says so.
- A note lives under one computer account's home folder and reaches no other account or computer unless somebody sends it.

## Acceptance Criteria

Telling a refusal from a fault comes first, since the rest rests on it.

- **Given** any abcd command that does not succeed, **when** its result is read, **then** it says which of two things happened: abcd refused on purpose, with its registered code, or abcd failed of its own, with a fault code. A crash reads as a fault and never leaves with a refusal's exit status. *(Proposed, 30 December.)*
- **Given** a fault of abcd's own, **when** the command ends, **then** abcd has noted on the owner's computer the command's name, the abcd version, the fault code and a count, with no argument or output text, and has sent nothing. A repeat raises the count, and a note that cannot be written leaves the command's result as it was. *(Proposed, 30 December.)*
- **Given** a wrong answer, or a command that works but could be better, **when** an agent adds one line, **then** abcd keeps it beside the fault notes, redacted as a capture is; where the redactor cannot be built, the entry keeps the command's name and drops the line. *(Proposed, 30 December.)*
- **Given** any such entry, **when** it is kept, **then** it sits on the findings list abcd keeps under its own home (`abcd capture owed`), as a kind of its own, never straight in the committed ledger. It does not hold a session's stop, and is never a drain or build input until a person or a session captures it through the ordinary capture path, which keeps the main-checkout rule. *(Proposed.)*
- **Given** these entries, **when** a person lists them, **then** they read apart from untested findings, grouped by command, with faults apart from wrong answers and proposals. *(Proposed, 30 December.)*
- **Given** an agent session and a raw command on the stop list while abcd's route for it works, **when** the guard judges it, **then** it refuses, naming the abcd command and the check the raw command would skip. *(Proposed, 30 December.)*
- **Given** a raw command that is not on the stop list, **when** the session runs it, **then** it is not refused under this rule, and at most the session is told of abcd's command. *(Proposed, 30 December.)*
- **Given** abcd has refused an act on purpose, **when** the session tries the same act by a listed raw command, **then** it is refused, and the refusal is never noted as a fault or opens a way round. *(Proposed, 30 December.)*
- **Given** abcd's route for a listed act is broken, **when** the act is done by hand, **then** the check the route carries is still kept, and one line notes the workaround. *(Proposed, 30 December. How the guard learns of the break is an open question.)*
- **Given** abcd itself prints a command to run, **when** the session runs exactly the command abcd would print for that branch and head, recomputed by the guard at the moment it judges (never read back from a file a session can write), **then** it is not refused; the same command typed by hand for another branch or head is judged as a raw command. *(Proposed.)*
- **Given** a note in a repository abcd manages, **when** the person who owns that repository has not said yes, **then** nothing from it reaches abcd's own repository. The fixed fields (from a closed set, or written by abcd) go after one yes; free text goes only after a yes to the exact words shown; an agent cannot give either yes. *(Proposed, 30 December.)*
- **Given** a person who has not yet said whether reports on abcd go out, **when** a report first waits and that person is there to answer, **then** abcd asks the question once and keeps the answer. Setup asks no such question, a later report does not ask it again, and the answer is changed later through `abcd ahoy`. *(Decided by the person on 30 December; the wording is proposed.)*
- **Given** text that arrived from another repository, **when** an agent that builds reads the record made from it, **then** it is marked and quoted as that repository's words, and no remedy or instruction is taken from it. *(Proposed, 30 December.)*
- **Given** a noted workaround, **when** abcd on that computer moves to a release that holds the repair, **then** abcd says so where the workaround was noted and closes the note, so the session goes back to abcd's command. *(Proposed, 30 December.)*
- **Given** a person's manual work that skipped abcd's route for an act whose check abcd's gates carry (a push with no preflight receipt in a repository that mints receipts, a landing with no review receipt), **when** it reaches abcd's gate, **then** the gate refuses it as it does a session's, naming the abcd command. *(Proposed from the person's ruling of 18 December.)*

## Open Questions

- **Somebody whose account holds no abcd checkout.** The inbox lives in one computer account's home folder, so it joins the repositories of one account on one computer. Another account, computer or contributor does not reach it: `abcd report` still files into their own inbox, where nothing can promote it. Today such a person opens an issue on abcd's repository by hand, and `abcd capture --reported-in` in abcd's checkout can carry its address. Proposal: `abcd report` offers to open that issue from the report, after a yes and with the exact text and title shown. The closed fields (kind, severity, category) and the values abcd writes (version, command, fault code) are fixed; the report's title, surface, remedy, evidence and prose are free text, however short. The text passes capture's redactor first (filing a report runs none today), the sender's repository name and key are left out, and the person is told the issue appears under their own account. A security finding goes to the private vulnerability report that SECURITY.md names, which abcd's side reads with `abcd embargo intake`, and never to an issue. Until itd-116 is built, abcd's side turns an accepted issue into a ledger entry by hand. Recommended: yes, offered on request and named in the report's result, not guessed from the account, since abcd keeps no record of which accounts hold an abcd checkout.
- **Collect, review together, then send.** Asked as a question of feasibility: whether findings about abcd go to GitHub issues by themselves, or stay on the computer until many are reviewed together, by another model for instance. When the person is asked, and where the answer is changed, is decided below; the rest is not. This concerns reports on abcd only; a repository's own findings stay in its own ledger. Today reports wait in the account's inbox, which `abcd inbox` lists and `abcd inbox promote` files one at a time; abcd reviews no set of them, sends none, asks no question about it, and a connected provider has no such use. Proposal, with the recommendation for each part:
  - Staying local is the default. Before any report goes out, the collected reports and fault notes are reviewed together: duplicates joined, what the newest release already repairs dropped, private details found, and each checked for being about abcd at all. The reviewer only proposes; one yes, with the exact texts shown, sends the chosen ones. Recommended: yes. A review by another model hands that provider the text before the person's yes, so it should run only where the person has chosen a connected provider for this use, after capture's redactor, and never on a security finding.
  - Sending by itself is a choice of the person at the computer, kept in their own settings (`~/.abcd.noindex/config.json`) and never in a repository's, because an issue opens under their GitHub account. It covers the fixed fields only; free text always waits for a yes to the exact words. Recommended: offer it for fault notes only, with a title abcd composes, since a report stripped to its fixed fields says little. Such reports skip the review together, and planning should confirm that a choice made ahead counts as the one yes, and that only the person can make it, as some verbs are refused to an agent today.
  - A security finding never goes out by itself and never as an issue. The category is the reporter's own pick, so a report that reads as security is held back whatever its category says.
- **How the guard learns that abcd's route is broken.** A fault note is a file a session can write, and `abcd guard allow --once` passes only a delete the guard could not prove, never a hazard entry. Recommended: the guard lets a listed raw command through on a fault note only when it reads the check itself, at that moment, and finds it held, so a forged note skips no check; where it cannot read the check, it stays shut and the person runs the command.
- **Which acts open the stop list.** The candidates are queueing a merge by hand where `abcd land` reads receipts first, publishing a release by hand past `abcd launch`'s gates, and `git worktree add` in only the forms `abcd ahoy worktree add` covers (never a detached or start-point worktree). Recommended: each is admitted at planning by naming the check or record it would skip.
- **How a release says which note it repairs.** A note that was never sent carries no record id. Recommended: the change that fixes a fault names its fault code, the release carries that list, and abcd matches it against the notes on the computer, with nothing sent.
- **Whether abcd keeps a list of acts it does not offer yet and notes each one itself,** as the text of 18 December had it. Recommended: no; a missing function is proposed in one line like any other improvement, and the stop list stays the only registry.

## Decisions

- The person ruled on 18 December that sessions and manual work always use abcd where it offers the function, always enforced, and work around it only where abcd does not yet offer it, in which case the workaround is a test of that function and is recorded as one. The stance is written into the principle workaround-records-the-defect. The decision of 30 December below narrows it.
- The person asked on 18 December for this intent to be planned unattended and built as a priority on Wednesday 23 December.
- Manual work is enforced at abcd's gates, not in the person's shell: decided on 18 December by the technical facilitator on auto, after the Opus and Fable reviews found the guard has no seam into a person's terminal. Reverse by building a shell integration the person opts into.
- On 30 December the person agreed to this rule. abcd's command is used wherever doing the act by hand would skip a check or a record the repository relies on. If abcd is broken, the act may be done by hand, the check is still kept and one line notes it; if abcd refuses for a reason, the reason is followed; if abcd works but could be better, it is used and the improvement is proposed. What reaches abcd's own repository is the choice of the owner of the repository it was seen in. It is held in this order: results tell a refusal from a fault; abcd notes faults on the owner's computer and an agent can add a wrong answer in one line; a short closed list of raw acts is stopped and every other act is at most told of abcd's command; sending takes a yes, and a yes to the exact words for free text, and what arrives never instructs an agent that builds; a release that holds the repair closes the note. No score or count of obedience is kept; a fault note's count says how often abcd failed.
- On 30 December the person decided that setup does not ask whether reports on abcd go out. abcd asks the first time a report waits, and `abcd ahoy` is where the answer is changed later. What the answer may send, and after which review, is still the proposal under Open Questions.

## Typed Links

- reverses in part the decision of 18 December above and the second half of the principle workaround-records-the-defect: fewer raw acts are refused, and abcd failing is covered beside abcd lacking a function. The principle still states the older rule and is to be reworded when this intent is planned.
- builds on itd-2609221656361680: the report, the inbox and promotion by hand. That record asks no yes before a report's free text is filed, and its promotion carries the text into abcd's ledger; the criteria here add the owner's yes.
- builds on itd-2610301428378830: refusals carry a registered code and exit 2 or 3. Faults carry no code and are outside that record, so the fault code is this one's.
- related to itd-116: it would turn an accepted issue into a ledger entry, the far end of the first open question.
- related to itd-2609151838312703 (shipped): sessions reach other accounts and computers through fixed-form announcements with no free text, so they carry no report.
- related to itd-2609151838327688: the broker draft carries the same fixed notices faster and is no route for a report either.
- built on by itd-2612181618023425: the reviewer's brief abcd writes closes the hand-written brief, a workaround of the kind this intent is about.
- iss-2612181644066149 holds minor wording owed here and in two other places. This text no longer compares a printed pull request body, narrows the worktree form, and puts the broken-abcd case in an open question, since `abcd guard allow --once` does not pass a hazard entry. The principle's line is still owed.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the person expects each gap abcd knows it has to be entered when a session meets it, because the guard can name abcd's command or enter the workaround at that moment, shown wrong if over a week of sessions an act abcd offers runs by a raw command unrefused or a workaround for a registered missing act leaves no entry
