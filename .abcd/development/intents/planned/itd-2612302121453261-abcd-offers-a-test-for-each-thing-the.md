---
id: itd-2612302121453261
slug: abcd-offers-a-test-for-each-thing-the
spec_id: spc-2612311214499928
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-1]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2611101319479162]
related_adrs: [adr-2612311222136255]
blocked_by: [itd-2610161621364075, itd-2612302121430634, itd-2612310852141162]
---

# abcd offers a test for each thing the person asked for

## Press Release

> **abcd writes a test for each thing the person asked for, and shows which promises have no test.** For every accepted acceptance criterion that a program can check, abcd writes a test drawn from that criterion, with one plain sentence that says what is done, what must come out and what is not covered. A criterion counts only with a test that was shown to fail.
>
> New and existing behaviour are treated alike. For behaviour a change adds, the test must fail on the version before the change and pass on the one after. For behaviour that already exists, abcd breaks it to see the test fail, and only in a throwaway copy that reaches neither the person's files nor the network. Where the computer offers no such place, abcd breaks nothing and reports the criterion as not proven here.
>
> A test abcd had written for a promise runs only inside abcd's sandbox until the change that carries it has passed its two reviews; then it is part of the project. In a build done by the agent in the person's own open session abcd writes no tests, and the list says so. The first release covers projects in Go. In a project in another language abcd lists each promise as not proven, because the language is not yet supported.
>
> The tests are written before building starts. A machine then checks that every accepted criterion has a test, or is listed as having none, and that each new test fails on an assertion and not on a build error. Where the old version cannot build with a test, the test runs against a stub that builds and does nothing. As a trial, for a safety promise or a change to existing behaviour, an agent that did not write the tests also reads them before the build and names each promise without a test and each wrong program they would let pass. A test may change during the build for a stated reason, and only that change is read again. The later code and security reviews stay as strict as before.
>
> The person is told what each test checks and is not asked to approve it, and a test they later refuse is taken out. A test that fails on the finished feature is reported as a promise not met. Every other promise is listed too: not proven, without a test, for a person to judge, or out of date. A feature can be finished with a promise that has no test, and abcd lists it. A feature finished earlier gets the same when the person names it. In a project adopted without written promises, the person first confirms a short list of behaviours, and the tests are drawn from that list.
>
> "I used to see a green run and assume it meant the thing I asked for worked," said Iris, a product thinker. "Now I read one sentence per promise, and I can see which promises have no test."

## Why This Matters

A person who asks for a behaviour wants to know that the behaviour is there. A test run that passes does not say which of their requests it covers, and a test written from the code records what the program does, faults included. Drawing tests from what was asked for is the answer this intent tries. Whether such tests find more faults is what the trial in its spec measures.

abcd today asks for tests and holds none of them against a criterion. The brief for fixing an issue asks for a test that fails before the fix and passes after. The brief for building an intent asks for the tests of the changed packages, not one for each criterion. The intent auditor may call a criterion met by citing a test, and nothing asks it whether that test was drawn from the code. A criterion has no lasting name: it is numbered by its place in the list. Nor does abcd record that a person accepted a single criterion: a seeded criterion is a proposal, planning is the sign-off, and `abcd build --auto-plan` can plan an intent with no person present. Model comparisons already run tests written from acceptance criteria, against an export of the code, with a time limit and no credentials in their environment; that run is no sandbox, and keeps the home folder and the network in reach (dcn-2611251934117439).

## Mechanism

We expect that tests drawn from accepted criteria find departures from what the person asked for that tests drawn from the code miss, because their expected results come from the request and not from the code under test. Shown wrong if, on ten criteria of shipped intents with the same planted faults, the tests drawn from the criteria find no more of the faults than the tests drawn from the code.

## SOTA

What the repository's own public notes support, and what exists here to build on.

- A test has to depend on what it guards: take the guarded thing away, see the test fail, put it back ([principles survey](../../research/notes/2026-07-08-principles-sota-mapping.md)). That is the targeted form of planting faults to judge tests.
- A test that would still pass with the code reverted checks nothing ([bug-hunting principles](../../research/notes/2026-07-17-bug-hunting-principles.md)).
- abcd's model comparisons run tests written from acceptance criteria against an export of the code (working, no sandbox).
- [itd-109](../drafts/itd-109-a-two-part-verification-suite-for-abcd.md) would run criteria as checks (a draft), and iss-2611101319479162 asks for the command that shows a new test failing (open).

**Path 2, a native floor with a seam.** The project's own test command is the seam, and abcd does the rest itself: the link to the promise, the runs before and after, and the fence.

## Scope Conditions

- Projects abcd manages that have accepted acceptance criteria, or a short list of behaviours the person has confirmed. <!-- cond: cond-2612311214490143 -->
- Behaviour a program can observe; a criterion only a person can judge is listed as for a person to judge. <!-- cond: cond-2612311214495979 -->

## What's In Scope

- A test for each accepted criterion that a program can check, for new and existing behaviour alike, with one plain sentence that says what is done, what must come out and what is not covered. None is written in a build done by the agent in the person's own open session, and the list says so.
- A demonstration that the test can fail. For behaviour a change adds, it fails on the version before the change and passes on the one after. For behaviour that already exists, abcd breaks the behaviour.
- The throwaway copy in which existing behaviour is broken. It is part of this intent, and it needs its own design review and security review before it is built.
- A list of every promise with its state: a test shown to fail, not proven, without a test, for a person to judge, or out of date. Only the first kind counts.
- A count, kept apart, of the tests tied to no promise.
- A machine check before the build that every accepted criterion has a test, or is listed as having none, and that each new test fails on an assertion and not on a build error. Where the old version cannot build with a test, the test runs against a stub that builds and does nothing.
- On trial: for safety promises and changes to existing behaviour, a fresh agent that did not write the tests reads each one before the build, without its author's explanation. It says what the test proves and answers which promise has no test and which plausible wrong program would still pass. It may flag only a contradiction, a requirement nobody stated or a named missing case, and it quotes the criterion. There is one round, and an unresolved flag goes back to the spec.
- A test may change during the build with a stated reason, and only that change is read again.
- The trial of the reader: with and without it, counting cost, wrong flags and faults that escape. It stays only if fewer faults escape.
- A test written for a promise runs only inside abcd's sandbox, for new behaviour too, until the change that carries it has passed its two reviews. This feature does not start until the sandbox holds them (blocked by itd-2610161621364075).
- Such tests are kept outside the project's tree and join it only with the landing of a change that has passed its two reviews.
- A test run has a time limit, no port and no network, and takes its dependencies only from what the machine already holds.
- Go alone in the first release; other languages are named as not yet supported.
- A new test runs with no internet, no sign-in and none of the person's own files. A promise that can only be shown with one of them reads not proven, with that reason.
- A first deliverable that is useful alone: a command that shows a named Go test failing before a change and passing after it.
- A design review and a security review of the runner and of the throwaway copy before either is built.
- A table, given when the feature is delivered, that tells the person what each test checks. Nothing waits for them, and a test they refuse is taken out.
- For a feature finished earlier, the same when the person names it; abcd says that the features not named are not listed.
- For a project adopted without written promises, a short list of behaviours the person confirms first.

## What's Out of Scope

- Running the checks on a change and saying what they are: itd-2612302121430634.
- Running criteria as checks, keeping their results and walking the person through the rest: itd-109.
- Asking the person to approve a test before it counts.
- Holding a feature back because a promise has no test.
- Relaxing the later code and security reviews.
- Running a test written for a promise outside abcd's sandbox before the change that carries it has passed its two reviews.
- Languages other than Go, in the first release.
- Writing tests in a build done by the agent in the person's own open session: abcd writes none there, and the list says so.
- Listing older features the person did not name.
- Writing tests for behaviour nobody asked for or confirmed.

## Acceptance Criteria

_Each criterion confirmed by the product thinker, as worded here, at the planning interview on 2026-12-31._

- Given a feature with accepted promises, when the person asks for its tests, then every promise is listed once: with a test shown to fail, not proven, without a test, for a person to judge, or out of date. Only the first kind counts.
- Given an accepted promise that a program can check, when abcd builds the feature, then it writes a test drawn from that promise, with one plain sentence that says what is done, what must come out and what is not covered.
- Given a test for behaviour the change adds, when abcd runs it on the version before the change and on the one after, then the promise counts only if the test fails before and passes after; anything else reads "not proven", with the reason.
- Given the tests of one feature, when the feature is delivered, then the person is told in one table what each test checks, nothing waits for them, and a test they refuse later is taken out and its promise listed as having none.
- Given a test that matches its promise, when it fails on the finished feature, then abcd reports that the promise is not met, and changes neither the test nor the promise to fit.
- Given a promise or its test that changed after the test was shown to fail, when abcd reports, then the row reads "out of date" and does not count until it is shown again.
- Given a promise about behaviour that already exists, when abcd breaks that behaviour to see whether its test fails, then this happens only in a throwaway copy that reaches neither the person's files nor the network; where the computer offers no such place, nothing is broken and the row reads "not proven here".
- Given a project taken on without written promises, when abcd would write tests for it, then the person first confirms a short list of behaviours, and no test counts for a behaviour they did not confirm.
- Given a feature with a safety promise or a change to existing behaviour, when its tests are written and building has not begun, then an agent that did not write them names each promise without a test and each wrong program the tests would let pass, and building starts once each point is answered.

_Beside criterion 2: abcd writes this test where it launches the build's agents inside its sandbox. In a build done by the agent in the person's own open session abcd writes no test, and the list says so (the product thinker, 2027-01-01)._

_Beside criterion 7: one limit of the sandbox bears on this (dcn-2612311146337555). What runs inside it can start a background service already installed on the account of the person, and the sandbox does not hold what that service does. The sandbox's spec, spc-2610161751056096, lists its other known limits._

## Prior Art

- [itd-109](../drafts/itd-109-a-two-part-verification-suite-for-abcd.md), a draft: runs a record's criteria as checks and hands the rest to a person. Its design rules that the checks are rendered from the record's own criteria and never written separately, that an assertion sits inline under its criterion, and that a result is a receipt and never state on the record. Both records stay: this one writes a test and shows that it can fail, and itd-109 runs the checks. Its design decisions 1, 2 and 8 were amended on 2026-12-31 to admit a test kept in the project (see Decisions). It also rules that running an assertion is a trust boundary: each passes the guard registry first, and no network is used unless declared.
- [itd-1](../disciplines/itd-1-acceptance-gates.md): requires the criteria this intent draws from. It leaves generating tests from criteria out of its scope and says that could become an intent of its own, so that line changes when this is delivered.
- [Guards prove themselves](../../principles/guards-prove-themselves.md): a refusal is tested by watching it refuse; showing a test fail applies the same idea to each criterion. The principle also holds that the proof runs both ways, because a guard proven one way only may simply refuse everything.
- [itd-193](../disciplines/itd-193-a-verifier-works-on-a-copy-no-agent.md): an agent that changes code to see whether a test catches it does so on a copy, never on the live worktree.
- [Evaluator outside the loop](../../principles/evaluator-outside-the-loop.md): says that a change which touches its own gate, a detector's tests among them, needs a decision from outside the loop.
- iss-2611101319479162, an open issue: asks for a command that shows a new test failing without the change, refuses a test that passes both ways or fails both ways, and reports a test that does not build apart from one that fails.
- [itd-2612010758290896](../drafts/itd-2612010758290896-each-release-cut-audits-the-planned.md), a draft: at each release cut, a verdict on whether each criterion is met. This intent is about whether a test exists, so a person would see two lists of the same criteria.
- [itd-2612090409554137](../drafts/itd-2612090409554137-a-build-that-cannot-meet-an-intent-hands.md), a draft: offers the person one check by hand once every criterion a machine can check reads met. It bears on the criteria only a person can judge.
- [itd-142](../drafts/itd-142-the-brief-creation-interview-abcd.md), a draft: an interview in which a person confirms each item of a brief, close to the list an adopted project would confirm here. What a person asked for lives in an intent's criteria (invariant 8), and [every claim has one home](../../principles/every-claim-has-one-home.md), so the confirmed list is kept as the criteria of one ordinary intent.
- itd-2612302121430634, the other half of the same filing: its criteria already ask a run of a check to report passes, fails or could not run here.

## Open Questions

- resolved: How does this divide from itd-109? (answered 2026-12-31; see Decisions)
- resolved: May the author of a change write its test? (answered 2026-12-31; see Decisions)
- resolved: What happens when a test fails because the product does not do what was asked? (answered 2026-12-31; see Decisions)
- resolved: How is breaking a behaviour kept away from the person's own files and from the network? (answered 2026-12-31; see Decisions)
- resolved: Does the person approve each test, or one table for each intent? (answered 2026-12-31; see Decisions)
- resolved: Does a promise with no test hold anything up? (answered 2026-12-31; see Decisions)
- resolved: Are intents that shipped before this covered? (answered 2026-12-31; see Decisions)
- resolved: What happens to a test when its criterion is reworded? (answered 2026-12-31; see Decisions)
- resolved: Is the agent that reads the tests before the build the same one that writes the plain sentences? (answered 2026-12-31 in spc-2612311214499928: one reader role, launched twice)
- **Deferred** to a later look: should every test, a reviewed one too, run only in the sandbox? The product thinker left it open (2027-01-01); nothing here undertakes it.

## Decisions

- 2026-12-31, the product thinker: everything is built together, behaviour a change adds and behaviour that already exists alike, so the safe place in which existing behaviour is broken is part of this intent. The reason in the option chosen: every promise is treated alike, at the price that nothing arrives until the safe place is built.
- 2026-12-31, the product thinker: the person does not approve tests and is only told what each one checks. The reason in the option chosen: nothing waits for them, at the price that a poor test counts until they notice it.
- 2026-12-31, the product thinker: a feature may be finished while a promise has no test, and the promise is listed. The reason in the option chosen: nothing stops and the gap can be seen, at the price that the list can be ignored.
- 2026-12-31, the product thinker: of the features finished earlier, those the person names get the list. The reason in the option chosen: the cost follows the person's interest, at the price that the picture stays incomplete, which abcd says.
- 2026-12-31, the product thinker: a check of the tests before building is part of this feature, as a trial.
- 2026-12-31, the technical facilitator under facilitator.mode auto: before the build a machine checks that every accepted criterion has a test and that each new test fails on an assertion and not on a build error. Where the old version cannot build with a test, the test runs against a stub that builds and does nothing.
- 2026-12-31, the technical facilitator under facilitator.mode auto: for safety promises and for changes to existing behaviour, an agent that did not write the tests reads each without its author's explanation, says what it proves, and answers which promise has no test and which plausible wrong program would still pass. It may flag only a contradiction, a requirement nobody stated or a named missing case, quoting the criterion.
- 2026-12-31, the technical facilitator under facilitator.mode auto: a test may change during the build with a stated reason, and only that change is read again. The later code review and security review are never relaxed.
- 2026-12-31, the technical facilitator under facilitator.mode auto: the trial compares work with and without that reading, counting cost, wrong flags and faults that escape. The reading stays only if fewer faults escape.
- 2026-12-31, the product thinker, accepting with criterion 9 a point the technical facilitator put to them: a promise allowed to stay without a test is a point answered in the check before building, so the ruling that a feature may be finished while a promise has no test stands.
- 2026-12-31, the technical facilitator under facilitator.mode auto: the same holds for a promise listed as one for a person to judge.
- 2026-12-31, the product thinker: tests an agent wrote run only inside abcd's sandbox, for new behaviour too, and until the sandbox holds them this feature does not start.
- 2026-12-31, the technical facilitator under facilitator.mode auto: this intent is therefore blocked by itd-2610161621364075, which delivers the sandbox. The runner that starts the tests gets reviews of its own. That sandbox is planned for the agents abcd's runner launches, so the spec has to show that it holds these tests.
- 2026-12-31, the product thinker: the order is three things: the `abcd checks` command first, then itd-2612302121430634, then this feature, once the sandbox is delivered. The command is itd-2612310852141162.
- 2026-12-31, the technical facilitator under facilitator.mode auto: this intent and itd-109 both stay. This one writes a test and shows that it can fail; itd-109 runs the checks, keeps the results and walks the person through the rest. The product thinker was told of this division and raised no objection. itd-109's design decisions 1 (the testing script is a view of the criteria, never written separately), 2 (assertions sit inline) and 8 (running an assertion is a trust boundary) need amending to admit a linked test in the project; they were amended when the spec was written. The `refines` link to it is removed.
- 2026-12-31, the technical facilitator under facilitator.mode auto: the author of a change may write its test and never decides that it counts. abcd runs the test itself, on the versions before and after or against the broken behaviour, and a fresh reader judges whether it matches the promise ([evaluator outside the loop](../../principles/evaluator-outside-the-loop.md)). This costs about one more agent for each feature.
- 2026-12-31, the technical facilitator under facilitator.mode auto: a test that fails because the product does not do what was asked stays as it is. The promise is reported as not met and takes the way an unmet criterion takes today. Neither test nor promise is bent to fit.
- 2026-12-31, the technical facilitator under facilitator.mode auto: behaviour is broken only in a throwaway copy with an empty home folder, no network and no credentials, held by the operating system and not by instructions. Where the computer offers no such fence, nothing is broken and the row reads "not proven here".
- 2026-12-31, the technical facilitator under facilitator.mode auto: a promise or a test whose words changed is out of date and does not count until the test is shown to fail again, as itd-109 already treats a changed criterion.
- 2026-12-31, the technical facilitator under facilitator.mode auto: a promise is accepted when its intent was planned. Where that happened with nobody present, the report says "accepted by abcd's stand-in, not yet read by you". Struck criteria do not count (iss-2610252224285242).
- 2026-12-31, the technical facilitator under facilitator.mode auto: tests are told apart by their link and not by their origin, since abcd cannot know how an older test was written. A test tied to no promise is counted apart as "not tied to anything you asked for".
- 2026-12-31, the technical facilitator under facilitator.mode auto: the link is one committed file for each intent, holding the promise's full text, the test's place and name, the sentence and the result, because a criterion's number is its place in the list and the place moves.
- 2026-12-31, the technical facilitator under facilitator.mode auto: the fresh reader writes the plain sentence. It first says, from the test alone and before it sees the promise, what is done and what must come out, so that the sentence does not report what the writer meant to do. It then reads the promise, judges the match and adds what is not covered, which cannot be said without the promise.
- 2026-12-31, the technical facilitator under facilitator.mode auto: a test that fails because the older version does not build proves nothing. It runs there against a stub, as the check before building has it, and where no stub lets it build the row reads "not proven".
- 2026-12-31, the technical facilitator under facilitator.mode auto: the command that runs one test is a setting the person confirms, stored as a list of words and never as a shell line, and read from the default branch.
- 2026-12-31, the technical facilitator under facilitator.mode auto: a row for a person to judge needs a one-line reason that the fresh reader agrees with, so that it is not the easy way out.
- 2026-12-31, the technical facilitator under facilitator.mode auto: one writer and one reader work on each feature, not on each promise, for cost.
- 2026-12-31, the technical facilitator under facilitator.mode auto: the runner that runs a named test is built once and shared with itd-2612302121430634. iss-2611101319479162 stays the home of the mechanism.
- 2026-12-31, the technical facilitator under facilitator.mode auto: in a project taken on without written promises, the confirmed list is the criteria of one ordinary intent (invariant 8, and one home for each claim).
- 2026-12-31, the technical facilitator under facilitator.mode auto: a lane is judged only on the criteria the spec's table gives to its step, and the whole list is judged once, when the feature is complete.
- 2026-12-31, the technical facilitator under facilitator.mode auto: tests an agent wrote are kept outside the project's tree, in abcd's own state for the run, and are run only by abcd in the sandbox until the two reviews of the change have passed. They join the project by that same landing.
- 2026-12-31, the technical facilitator under facilitator.mode auto: a failure counts as shown only when the test built and the declared message comes from the test's own report in a form a program can read. Where a language's runner cannot give that, abcd says so and lists the promise as not proven. The first release supports Go alone.
- 2026-12-31, the technical facilitator under facilitator.mode auto: a run takes its dependencies only from what the machine already holds, read-only; what is missing makes the row not proven, with the reason. The build cache lasts from one run of a build to the next.
- 2026-12-31, the technical facilitator under facilitator.mode auto: every test run has a time limit, no port and no network at all.
- 2026-12-31, the technical facilitator under facilitator.mode auto: a reader's flag is answered by a test added, by a reason from an agent that is neither the writer nor the reader, or by listing the criterion as without a test. After the one round it is listed openly and the build goes on, so nothing waits for a person.
- 2026-12-31, the technical facilitator under facilitator.mode auto: the trial comes right after the reader exists, and what it shows decides whether the steps on the reader's flags are built.
- 2026-12-31, the technical facilitator under facilitator.mode auto: the design and security reviews of the runner and of the copy come before they are built.
- 2026-12-31, the technical facilitator under facilitator.mode auto: the first deliverable is the runner, the copy and one command for a named Go test.
- 2026-12-31, the technical facilitator under facilitator.mode auto: "not proven here" is one form of "not proven", used where the computer cannot run the test, and not a further state.
- 2027-01-01, the product thinker: in a build done by the agent in the person's own open session abcd writes no tests, and the list says so.
- 2027-01-01, the product thinker: a test that was reviewed and is part of the project runs outside the sandbox, as all the project's other tests do. A new test not yet reviewed runs only in the sandbox. Whether all tests are to be held to the sandbox is looked at again later.
- 2027-01-01, the technical facilitator under facilitator.mode auto: the product thinker's ruling of 2026-12-31 that tests an agent wrote run only inside abcd's sandbox is read as covering the tests this feature's writer writes, as adr-2612311222136255 says. The ruling itself stays as it is.

## Decomposition

| Part | Type | Home |
|---|---|---|
| a test for each accepted promise, shown to fail; the list of every promise's state; the table the person is told; the confirmed list of behaviours | capability | this intent |
| the throwaway copy in which existing behaviour is broken | capability | this intent, with its own design review and security review before it is built |
| behaviour is broken only on a copy that reaches neither the person's files nor the network | trust rule | itd-193 rules the copy; what a run may reach is [adr-2612311222136255](../../decisions/adrs/2612311222136255-a-test-an-agent-wrote-runs-only-through.md) (proposed), and a brief invariant is owed from that review |
| the machine check before the build, against a stub where needed | capability | this intent |
| a fresh agent reads the tests before the build | capability | this intent, on trial; it stays only if fewer faults escape (see Decisions) |
| a test written for a promise runs only inside abcd's sandbox until the change that carries it has passed its two reviews | trust rule | itd-2610161621364075 delivers the sandbox and blocks this intent; the runner gets a security review of its own |
| saying what checks a change and connecting the named commands | capability | itd-2612302121430634 |
| running criteria as checks and handing the rest to a person | capability | itd-109; both records stay (see Decisions) |
| running a named test on the code before and after a change | plumbing | iss-2611101319479162; the runner is shared with itd-2612302121430634 |
| the writer of a test never decides that it counts | stance | the principle [evaluator outside the loop](../../principles/evaluator-outside-the-loop.md), already written |
| a written test is checked before it runs | trust rule | the sandbox is the check: [adr-2612311222136255](../../decisions/adrs/2612311222136255-a-test-an-agent-wrote-runs-only-through.md) and spc-2612311214499928 |

Verdict: SPLIT, into this intent and itd-2612302121430634. New and existing behaviour stay in one intent (see Decisions). No typed link to itd-109.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: tests drawn from accepted criteria find departures from what the person asked for that tests drawn from the code miss; shown wrong if, on ten criteria of shipped intents with the same planted faults, they find no more of the faults than tests drawn from the code
