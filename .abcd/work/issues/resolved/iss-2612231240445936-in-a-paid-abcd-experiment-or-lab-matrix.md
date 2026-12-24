---
schema_version: 1
id: "iss-2612231240445936"
slug: "in-a-paid-abcd-experiment-or-lab-matrix"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/spending.go"
remedy: "As dcn-2612231237584852 decides: in take(), for a runner that reports at its end and a cell with a declared price, hold the smaller of what is left and five times the price; with no price, and in settle(), keep today's rule. A call that met only its own limit must not be shown as reaching the run's cap: correct claude.go's budget-stop words, capHanded and its use in meter(), and commands/lab.md and 31-lab.md. A try stopped at its own limit was tried and did not pass, like a time-out, and stays in the rate with that reason. One stopped by the cap's smaller rest did not run, as today (dcn-2612160115343130, dcn-2612161709172471). Keep the Start screen's time; change only its reason, in takesTurns, estimateOf, planTime and itd-2612141509467149 (dcn-2612161709170966). Amend step 5 of spc-2612160118357936. Where a call was counted at what it held, say so with the amount on the end and stop screens, print no resume line that capRemainder would refuse, and put the rule in commands/experiment.md. Change the tests pinning today's rule: TestACopyThatReportsAtItsEndHoldsWhatIsLeftOfTheCap, TestAJudgesSpendingIsHeldAndFollowedAsACopysIs and TestAResumeTheCapCannotCoverIsRefusedByNameBeforeTheYes. Test, failing first: in internal/core/matrix, a stand-in claude killed in its first review leaves the second able to start, and a resume is not refused."
resolution: "As dcn-2612231237584852 decides, a call that reports its cost at its end holds five times its declared price, never more than what is left of the cap. The Start and resume plans show that amount in a Try limit row, read from the value the run enforces. A try stopped at its own limit was tried and did not pass and stays in the rate; one stopped by the smaller rest of the cap did not run. A call counted at what it held is said with the amount on the stop and end screens, and a stop names no resume the cap would refuse."
impact: fix
resolved_by:
  commit: "559399c37f"
---

In a paid abcd experiment or lab matrix run, one killed claude call can lose the rest of the run. A runner that reports cost only at its end holds all that is left of the spending cap (take in spending.go), and a call that ends with no cost reported counts at all it held. Every reviewer runs on claude. One claude review or try stopped by Ctrl-C or its time limit leaves no money for later paid calls. After a time limit the end screen says the cap was reached, though real spending may be far below it. After Ctrl-C the stop screen advises a resume, which is refused if paid work is left. The charge is a recorded rule, since an unknown cost is never nothing; dcn-2612231237584852 now limits what a call holds. iss-2612222356223782 is its neighbour: it lets a resume do the free work, but brings back no paid work and corrects no screen. Read in the code; no claude call or test was run. abcd experiment is in no release yet. abcd lab matrix is released, but v0.19.1 holds the cap by each cell's declared cost, so this charge is in no release.
