# Watch the cut for what abcd could catch

**The rule.** A release cut is watched for failures that show a gap in abcd itself. Every failure met on the way to a cut gets one question asked of it, and so does every friction: a check gone red, a gate refusing what a local check passed, a step redone, an hour lost to a queue. The question is whether abcd could have caught or prevented it, and cheaply. Where the answer is yes, the gap is captured in the same turn as an issue against a future version of abcd, and its remedy names the check or the default that would have caught it. Fixing the instance and moving on is not enough: the instance is the evidence, and the gap it exposes is the finding.

**Beyond the cut.** The question is not only for releases. When a person runs into a fault at any other moment, whoever explains it to them adds how abcd could have stopped it, and files that gap before the turn ends. A long run has a further habit, the friction round: at intervals of a few hours the coordinator collects from the other sessions what held them up and which tools they improvised, and uses the same occasion to confirm that the faults explained meanwhile were answered and filed. This is the person's request of 25 December 2026, made when it turned out that steps within a session's reach had sat on their list for a day or two (iss-2612251255387489).

**Why.** abcd is built with abcd, so each cut runs abcd's whole pipeline on a real change set under real pressure: reviews, gates, preflights, the merge queue, the release guard. No designed test reaches that much of the system at once, and none of it costs anything extra, because the cut has to happen anyway. A failure that is fixed by hand and forgotten throws that evidence away. The same gap then costs the next cut the same hour, and every repository abcd manages carries it unseen. Asking the question every time is self-optimisation: the tool improves at the rate it is used, not only when someone sets out to improve it.

Measured on 5 December 2026, three failures came within one hour of a cut. Each was fixed by hand before the question was asked:

- A lane's quick check passed a branch that its full preflight failed an hour later, because the quick check picks its audit tests from a list of names (iss-2612052215167256).
- A pull-request body passed the local outbound lint, but CI refused it on an issue-resolution rule the lint does not run (iss-2612052215175468).
- CI's watchdog stopped a test job at its deadline, with no test failing, and showed it only as a red check (iss-2612052215194304).

All three were cheap to catch earlier, and each was nearly lost as a line in a status report.

**The tension, stated.** Not every failure is abcd's to prevent, and a cut is the wrong moment to build a fix. So the rule asks two things only, and neither stops the cut:

- **Cheaply** filters. A gap whose check would cost more than the failures it saves is noted and let go. A gap that sits in someone else's tool is judged by [abcd fixes what it adds](abcd-fixes-what-it-adds.md).
- **Captured** is the whole act during the cut. The fix waits for its own change, shaped as [fix the detector](fix-the-detector.md) says: the check that catches the class, proven on the instances that exposed it.

A gap seen again in a later cut is a [recurrence](recurrence-is-signal.md). It is evidence that the first capture was not acted on, and is escalated rather than filed twice.

**How to apply.** The session coordinating a cut keeps the question open beside its state. Whenever something fails or has to be redone, it asks the question before moving on, captures each yes with its remedy, and lists the captures in its state and in the cut's retrospective. A cut whose retrospective names no such gap says it looked.
