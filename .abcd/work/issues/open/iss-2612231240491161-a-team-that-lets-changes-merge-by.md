---
schema_version: 1
id: "iss-2612231240491161"
slug: "a-team-that-lets-changes-merge-by"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/review.go"
remedy: "Name both kinds in commands/land.md, the help of abcd land and the --review-brief text. On the hand path, not the build loop's, require --reviewer for each return and refuse, naming the missing kind, unless a ruthless and a security review are declared. One return is declared ruthless and a different one security, and at least two different returns stay required. Keep the kinds in the receipt, hold a --rests-on pair to the same, and keep the required kinds in one list. Do not infer a kind from the verdict word, and do not raise verdictRule, which would void standing receipts. The gate says when a receipt names no kinds; an older one still counts. Test, failing first: in internal/core/landing, two SHIP returns declared ruthless are refused naming the security review, and one of each is recorded."
---

A team that lets changes merge by themselves can have one merged with no security review, or no code review. abcd land --record-review writes the review receipt from any two different returns that name the head and say SHIP or APPROVE (judgeReturns in internal/core/landing/review.go). It never asks which kind of review each is; --reviewer declares a kind, but it is optional and does not reach the receipt. The ruled pair is a ruthless and a security review (dcn-2611012113436014), and the build loop takes each verdict word only from its own kind. But commands/land.md and the --review-brief text do not say which two reviews are needed. This is no security fault: the gate already trusts the session that records the returns. In the receipts that could be read, one merged change to a test file and an issue record had a code review and a record review, and no security review. Read in the code and receipts; no test was run. Older than the reviewed commits, and released since v0.16.0. Related: iss-2612080936161117 and iss-235.

Added 24 December 2026, from a comparison of all the open records with each other: Build this together with iss-2612231646097663. Once --record-review requires --reviewer, a pair without flags is refused, so the test in iss-2612231646097663 cannot pass. Keep the note of that record for a missing cause, and for a missing reviewer only with --record-round. Put --reviewer into the printed command and commands/land.md in the same change. Test the note on those two cases, and that the printed command is accepted.
