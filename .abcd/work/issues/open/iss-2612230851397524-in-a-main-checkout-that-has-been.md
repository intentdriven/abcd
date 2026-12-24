---
schema_version: 1
id: "iss-2612230851397524"
slug: "in-a-main-checkout-that-has-been"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Keep a seen set over the candidates so each name is judged once, and skip r.defName before judging it. Test: over a reflog with many switches, count the git log calls and assert one per distinct branch other than the default and none for the default."
---

In a main checkout that has been switched between branches many times, every turn end grows slower, and in the worst case the stop check runs out of time and lets the session stop. findOwn in internal/core/autonomy/owedread.go takes both branch names from every checkout line of the newest 5,000 HEAD reflog entries and never removes repeats. Only names already judged the session's own are skipped, so main, or a merged branch still present locally, starts one git log at each occurrence. A call was measured at 6.55 to 7.6 ms, so 300 such occurrences add about 2 s, and spending the 14 s budget needs about 2,000 of them, from some 1,000 to 2,000 switches. The usual cost is far lower. It does not apply when another live session shares the main checkout. When the budget ends, the checklist check is skipped; the findings-list hold still applies. Found by reading the code, not seen.
