---
schema_version: 1
id: "iss-2612231933540788"
slug: "a-person-landing-with-abcd-land"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/review.go"
remedy: "Check in `judgeReturns` and beside `parseVerdict`. Read only the Findings section (`reviewsheet.EachSectionLine`), only a top-level bullet opening with file:line, and only an explicit critical or major tag or label right after it, as `reviewsheet.ReadFindings` returns them. Never count the security tag, a severity from list position or filled in by abcd, or a word inside the sentence. The refusal names the bullet: put a settled finding in the Analysis; if it stands, say FIX FIRST or BLOCK. Generated briefs say the same; the loop hands the return out again. Test, seen failing first: SHIP over a `[major]` bullet."
---

A person landing with `abcd land --record-review` or the implement loop can have a review counted as passed although it lists a finding tagged critical or major. A return that says SHIP or APPROVE passes: `judgeReturns`, and in the loop `parseVerdict`, test the verdict word only, although abcd reads each finding's severity for the review sheet. `commands/land.md` says a passing review has no critical or major finding. No kept return did this, out of 3,169 passing ones searched. An answer that is cut off is refused already, having no verdict section. So this is a missing safeguard against a return that contradicts itself. Failing returns are not affected. Read in the code; no test was run.

Added 24 December 2026, from a comparison of all the open records with each other: The printed review brief asks for no Findings heading, so this check would read nothing from many hand returns. iss-2612231458466680 adds the heading and the line form: make that brief change first or in the same change. The check in the build loop need not wait. Test the hand check with a return filled in from the printed brief, not with a text made by hand.
