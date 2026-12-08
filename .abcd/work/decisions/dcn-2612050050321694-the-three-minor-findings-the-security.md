---
id: dcn-2612050050321694
slug: the-three-minor-findings-the-security
date: 2026-12-05
---
2026-12-05 — The three minor findings the security review of dash-1204-2 left at 165c3311a are deferred to dashboard step 11, which must settle them before it exports the two readers. First, a pre-flight report whose name and recorded instant are both set ahead still outranks later dry runs. Second, launch's preview reader normalises only the cut and returns the rest of a hand-laid report as found. Third, the status line's kept root commit can outlive a change of checkout. Grounds: both readers land unexported with no caller, as the dashboard's decision of 4 December on its readers says, so none of the three is reachable before step 11 draws the tiles, and the reviewer approved the head on that reading. Step 11's builder reads the review return first and fixes each with a test that fails before it. Reverse: fix any of them on dash-1204-2 before it lands, at the cost of a fresh review pair.
