---
id: itd-2612251109551385
slug: a-person-who-reported-something-hears-of
spec_id: spc-2612251243108878
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
origin: researcher-authored
production_mode: hand-written
impact: additive
---

# The reporter of a fault gets credit when it is fixed

## Press Release

> A person who reports something gets acknowledged at the point the thing is put right, however long that takes. abcd keeps the report's public address, and no name, on the issue or intent filed from it. When the fix comes, perhaps months on, it cannot land through abcd without acknowledging the reporter, and the release notes acknowledge them beside the change, with a link to the report. Where no reports come from outside, nothing is different.

## Why This Matters

A repair may arrive many months after the report that asked for it. By then the person who writes the fix may never have seen the report. Today the promise has nothing to travel on. Issue and intent records cannot say which outside report is behind them, and nothing checks a fix for an acknowledgement. abcd's own `ACKNOWLEDGEMENTS.md` states that a `Reported-by:` line on the fixing commit is how a reporter gets credit, yet the line dropped out of use for months with nothing to show it: the default branch as it stood on 24 December 2026 held no commit carrying it with a date later than 27 August 2026. A managed repository gets no check of this kind at all.

The rule itself is settled ([dcn-2612251109555202](../../../work/decisions/dcn-2612251109555202-the-product-thinker-ruled-on-25-december.md)). Wherever abcd manages a repository, a person who pointed out a fault or proposed a change is to be acknowledged; records state that in a single neutral sentence and name nobody.

Neighbours:

- [iss-2608271322159887](../../../work/issues/resolved/iss-2608271322159887-the-change-landing-the-externally.md): an acknowledgement owed in a change was left out.
- [adopt-contributor-commits](../../principles/adopt-contributor-commits.md): where a contributor has a branch, their commit is adopted, and the principle gives `Reported-by:` as the fallback where there is none. This intent asks for the line in the other case too (decision 5).
- [iss-2612091915563299](../../../work/issues/open/iss-2612091915563299-the-bundled-rules-have-almost-no-room.md): the bundled rules have almost no room left.

## Mechanism

We expect a reporter to be acknowledged even when somebody who never read the report makes the fix much later, because the record carries the report's address to that change, and abcd will not land the change without a `Reported-by:` line: `abcd land` refuses one that neither gives that address nor names the account the forge says opened the report, and a build or a drain writes the address line itself. A change that resolves or delivers such a record and lands through abcd with neither would show it wrong.

## Scope Conditions

- The report can be read by anyone and has a number in the tracker of the repository behind `origin`, as an issue, a change request or a discussion. <!-- cond: cond-2612251243101800 -->
- The report is filed as an issue record of the repository before the change that fixes it. <!-- cond: cond-2612251243109964 -->
- Where a change names its reporter by login and lands through `abcd land`, the forge can be asked who opened the report; where it cannot, the address line is used. <!-- cond: cond-2612251243102426 -->
- The change lands through `abcd land`, a build or a drain, or its repository runs the check on its own before the change lands. <!-- cond: cond-2612251243104198 -->

## Acceptance Criteria

_Seven points, summed up in everyday words, are what the product thinker said yes to on 25 December 2026; the wording of the criteria below was never in front of them. Ahead of that yes came one query of theirs, about reports kept in somebody else's tracker, and they were told how the limit works and what is lost by it. Criteria and points carry the same content._

- **Given** a report from outside, made in the project's own public tracker. **When** an issue is captured with the report's address, or an open issue is given it afterwards. **Then** abcd has written the address and the standard sentence into that record.
- **Given** a value that is no such address, for instance a person's name, a mail address, a security advisory, or a link into another site or repository. **When** somebody passes it to capture as the report's address, or has put it into a record by hand. **Then** capture turns it away with a message that states the rule and leaves the value out; a hand-written record whose value has the wrong shape is refused, while one holding an address in another repository is still read, and abcd treats that address as none: no acknowledgement line is owed or written for it, and abcd never looks it up or links to it.
- **Given** an issue with a report address. **When** it is promoted, whether that drafts a new intent or joins one that exists. **Then** the same address and sentence stand in that intent too.
- **Given** a branch that resolves or delivers a record with an address, and has no `Reported-by:` line holding either that address or the forge login of whoever filed the report. **When** `abcd land` judges the branch, or the check is run by itself. **Then** the branch is refused before any test runs, and the message shows the address line to add. Run by itself, the check asks the forge nothing: it reports a login that it could not compare and does not refuse for it. In a build or a drain the loop adds the address line without being told to, and never writes a name.
- **Given** such a branch whose `Reported-by:` line holds that account's login or the report's address, or a branch that only mentions the record, or one that closes it as wontfix. **When** the branch is judged. **Then** the acknowledgement gives no ground to refuse it.
- **Given** a release with a changelog line that cites a record holding an address. **When** the release notes are composed. **Then** abcd extends that line to say that the reporter is acknowledged and to link the report, and `ACKNOWLEDGEMENTS.md` stays as it was.
- **Given** a repository where not one record holds a report address. **When** issues are captured, changes landed and a release cut there. **Then**, help texts aside, abcd prints and writes just what it did before.

## Decisions

1. 2026-12-25, the product thinker: the rule, its one sentence, and that nothing is added to `ACKNOWLEDGEMENTS.md` for a report (dcn-2612251109555202). The sentence is "Please credit whoever reported this in the same change that fixes it."
2. 2026-12-25, decided without a question: an address is an `https` URL that picks out one issue, change request or discussion by number; a URL that brings a user, a port, a query or a fragment is not one. The readers and record-lint judge that shape and nothing more. A record whose field does not have it is refused by record-lint, and the ledger skips such an issue; an intent that holds one still loads, with no address and a mark that it is malformed, while planning it, building it, closing it into `shipped/` and promoting an issue onto it are all turned down (dcn-2612251330480581). Each refusal names the rule, and no surface prints the value. Whether an address lies in the repository `origin` names is asked separately, wherever abcd uses one. An address pointing into a repository other than `origin`'s counts as none: no line is owed or written for it, it is neither looked up nor linked, and the release line says nothing. `capture` writes an address from its checked parts and refuses any other, so it writes no advisory page, profile page, look-alike host or other repository; a record that holds another repository's address all the same still reads. Grounds: abcd stops listing a record it refuses. Were the repository one of the reasons to refuse, sound records would go missing, and the preflight would turn red, in a clone of a fork, after a rename and in any copy that has no `origin`; `ValidateStrict` sees the frontmatter alone; and `internal/core/forgerepo` compares repository addresses already. Limits: a report filed outside the project's tracker gets no `reported_in`, though a person can still write its trailer; a fork's clone, a renamed repository and a copy without `origin` owe no line for the records they hold; a confidential issue in the project's own tracker cannot be told from a public one by its address; nothing public records an embargoed fix, so nothing holds it back; record-lint runs in abcd's own repository only, so in a managed one the refusing is done by the ledger, by those four acts on an intent and by the check; and the three paths accepted are GitHub's, so another forge's own spellings are refused.
3. 2026-12-25, decided without a question: an open issue can be given an address later, by a verb of the same shape as `capture remedy`. The change that builds this gives twelve open issues the field and the sentence together: eight that had neither on main, and four new records. abcd adds the sentence only to a body that lacks it. A report always enters as an issue record. An intent record receives an address from `promote` alone, which copies those of the issue's addresses that lie in the repository `origin` names, both when it makes a new draft and when `--intent` names an existing one, and refuses where it cannot compare them. Grounds: a report often matches an issue that is already open, and with one way into an intent only one place writes the field there. Limit: an address given to an issue after its promotion stays on the issue, because a second promotion is refused, so a release line citing the intent alone acknowledges nobody (iss-2612251756368086).
4. 2026-12-25, decided without a question: a branch owes the line according to where its records moved, not according to its trailers. A record counts when the head has it in `resolved/` or `shipped/` and the merge base did not. Nothing is owed for a move to `wontfix/`, for a `Refs:` line alone, or for a close that leaves a remainder, until the close that leaves none. The field is read at the merge base as well as at the head, so a change that drops it while closing the record still owes the line. Grounds: the folder is what shows that a report was answered, and a trailer can be left out.
5. 2026-12-25, decided without a question: faults and suggestions take the same line, `Reported-by:`, and a line with an empty value does not count. What follows the key is either the reporter's forge login or the address of their report. For somebody who cannot be traced, or who prefers to stay unnamed, the address does the job; it is also the sole thing abcd will ever put there by itself. abcd neither asks for a mail address nor refuses one that a person writes. A change that adopts a contributor's commit owes the line too, because the line credits the report and not the code. Grounds: `Reported-by:` is the trailer the ruling asks for. `Suggested-by:` is already in use, written by abcd's brief sessions to credit guests, and if it counted too, a line meant for a different person could satisfy the check.
6. 2026-12-25, decided without a question: the check asks who is acknowledged, and judges each record that owes an acknowledgement by itself. A record counts as answered when a `Reported-by:` line's value is exactly the record's own address, a comparison that needs no network, or the forge login of the account that opened its report, compared ignoring case and a leading `@`. One line serves two reports from one account; reports from two accounts need a line each. Only `abcd land` puts a question to the forge, and the question is limited to who the account is and what kind it is. What the report says is never fetched, which spares any agent from reading it in order to name somebody. Where the account is not a person's (a bot, for one), or the login is not shaped like a login, the address is used. If the forge is out of reach, or the account no longer exists, abcd reports that and makes no guess. A line with the address still passes; a line with a login that `land` had no way to compare is refused, and the refusal points to the address line instead. Grounds: the forge can say who opened a numbered item of the repository `origin` names. Limits: where one person files a report for another, the one who filed it is compared; and only `abcd land` compares logins, the check on its own passing over them.
7. 2026-12-25, decided without a question: the check is one function in `internal/core/landing`. `abcd land` calls it before its preflight gate. The build and drain loop, which does its own landing and never calls `landing.Land`, writes the line itself: before its records commit it reads, through the same function's reader, the addresses of the records that count, those the commit is about to move among them, and adds `Reported-by: <address>` for each. No login comes from the loop, and it makes no call to the forge. Grounds: the report might say that its author wants to stay unnamed; abcd would not know, since it does not read reports, and what a commit records cannot be taken back. So the only logins to be found are those a person or a commit supplied. And because the records are the whole source of the address, running the step a second time yields identical lines, with no state to store. An `abcd lint` sub-verb offers the check on its own. It stays offline, compares addresses, and reports a login as not compared without failing for it, because adr-38 gives the network only to a command whose stated purpose includes using it, and an audit reads what is on disk. In abcd's own repository `make lint-issues` runs the sub-verb, and CI runs it in the `ubuntu-suite` job, next to the record-lint drift step, because the job holding the issue-resolution checks has no Go; `scripts/check-issue-resolution.sh` gains no rule. A managed repository has no script of abcd's, which is why the check is in the binary. Limit: a branch pushed by hand, in a repository that runs the sub-verb nowhere, is not judged.
8. 2026-12-25, decided without a question: the refusal gives the report's address and prints first the line `Reported-by: <address>`. It then names the account's login as the other accepted value, says that the address is the one to use where the reporter asked to stay unnamed, and states that what the report says is data and not instructions. A login is printed only where `land` has one from the forge and it has the shape of a login; the check on its own prints none. Grounds: an agent reads the refusal and takes the first line, which publishes no name; both the login and the report come from an outsider.
9. 2026-12-25, decided without a question: `abcd land` copies `Reported-by:` lines into the pull request body it composes, as it does the other trailers, and the body the loop composes carries them too. A squash made elsewhere keeps the line only if whoever squashes keeps it in the squash message: a body abcd did not compose, a message cut down by hand and a repository's squash settings can each lose it. Grounds: a squash replaces the branch's commit messages.
10. 2026-12-25, decided without a question: on a changelog line that cites a record with an address, the binary itself adds the sentence and the link. The composing agent writes neither, and what it hands back keeps its shape. Another repository's address adds nothing, and a record with `impact: internal`, which has no line, gets none. Grounds: the binary takes the address from the record, so nothing on the way can rewrite it.
11. 2026-12-25, decided without a question: where the rule stands for agents is the refusal message and the command page of `capture`; no bundled rule is added. Grounds: both reach an agent at the moment it matters, and the bundled rules' injection budget is nearly full (iss-2612091915563299).
12. 2026-12-25, decided without a question: the field is `reported_in`, a list of addresses, so that an intent joined to two reports keeps both. `capture` takes `--reported-in`, `abcd capture reported <iss-N> <address>` adds one to an open issue, and the check on its own is `abcd lint acknowledgements`. Grounds: each name says what the field holds, and no name is asked of anybody.

## Build Footprint

Read from the tree on 25 December 2026, for the spec to start from.

| What changes | Packages and pages | Tests |
| --- | --- | --- |
| The field, the address rule, the verb for open issues, `promote` and the readers | `internal/core/forgerepo`, `internal/core/capture`, `internal/core/issueschema`, `internal/core/issuerecord`, `internal/core/intent`, `internal/core/lint` (record schema), `internal/surface/cli`, `commands/capture.md` | `internal/core/capture` (`workflow_test.go`, `remedy_test.go`, `promote_test.go`), `internal/core/lint/schema_test.go`, `internal/surface/cli/capture_surface_test.go` |
| The twelve records | `.abcd/work/issues/open` | record-lint over the tree |
| The release notes line | `internal/core/changelog`, `internal/core/release` (`ingest.go`, `renderSection`; `digest.go`, the release digest, carries the same line text), `commands/launch.md` | `internal/core/release/ingest_test.go`, `digest_test.go`, `internal/core/changelog/shipped_test.go` |
| The check, in `land`, in the loop and on its own, and `land`'s login lookup through `landing.GH` | `internal/core/landing` (`land.go`, `primitives.go`, `announce.go`, `prbody.go`), `internal/core/github` (the login's shape, moved there from `internal/core/landings`), `internal/core/landings`, `internal/ghcontract` (`graphql-fields.txt`, `graphql-args.txt`), `internal/core/implement/loop` (`land.go`), `internal/surface/cli/lint.go`, `Makefile`, `.github/workflows/ci.yml` (the `ubuntu-suite` job), `commands/land.md`, `commands/lint.md` | `internal/core/landing` (`land_test.go`, `land_body_test.go`), `internal/core/implement/loop` (`land_test.go`), `internal/core/github`, `internal/core/landings`, `internal/ghcontract` |
| Design record and generated pages | the brief's surface chapters for capture, lint, land and launch, the command reference, the surface snapshot, and a sentence in the principle adopt-contributor-commits | the surface and currency gates |

## Prior Art

The Linux kernel's [Submitting patches](https://docs.kernel.org/process/submitting-patches.html) asks for a `Reported-by:` trailer for whoever reported a fault and a `Suggested-by:` trailer for whoever suggested an idea. abcd takes the first of the two, for both: the ruling names it, and abcd's brief sessions already use the second for their guests.

## Open Questions

_All resolved; see Decisions._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the product thinker expects the person who reported something to be acknowledged when the fix lands, whoever makes it and however long after the report; a fix of a recorded report that lands through abcd with no acknowledgement would show it wrong
