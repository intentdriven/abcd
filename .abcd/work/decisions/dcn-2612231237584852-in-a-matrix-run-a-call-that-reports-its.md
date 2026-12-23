---
id: dcn-2612231237584852
slug: in-a-matrix-run-a-call-that-reports-its
date: 2026-12-23
door: two-way
risk: low
reverse: "Let such a call hold all that is left of the cap again, and say so on the stop screen, the end screen and commands/experiment.md."
files: ["internal/core/matrix/spending.go"]
on_auto: true
---
2026-12-23 — In a matrix run, a call that reports its cost only when it ends holds a limit of its own: five times the price declared for its cell, and never more than what is left of the spending cap. Today it holds all that is left. A call that ends with no cost reported is still counted at everything it held, and a cell with no declared price keeps today's rule. This refines dcn-2612161632265257 and dcn-2612161916372674, and it covers an experiment's tries and readings and every other matrix launch. Grounds: the cost of a killed call is unknown and must not count as nothing, but that needs an upper limit, not the whole remainder. With the whole remainder, one reading that reaches its time limit, or one Ctrl-C, ends every later reading and metered try; the screen then says that the cap was reached, and the resume that the stop screen advises is refused, although itd-2612141509467149 says that a stopped run can be continued. The program that makes the call already takes such a limit from abcd, so the cap still holds: a call can pass its limit by one answer, as it can today. Five times leaves room for a price that was a guess; a try stopped at its own limit is shown with that reason and never as the run's cap. Such a try was tried and did not pass, as one that meets its time limit, so it stays in the rate with that reason; a try stopped because the rest of the cap was the smaller amount did not run, as today (dcn-2612160115343130, dcn-2612161709172471). The Start screen's time, as dcn-2612161709170966 counts it, stays as a safe upper limit, but its reason, that no other metered try can start beside such a one, no longer holds. Rejected: counting a killed call at the cost of the messages it had sent, because the last one is missing; and keeping the rule and only correcting the screens, because the paid run would still be lost.
