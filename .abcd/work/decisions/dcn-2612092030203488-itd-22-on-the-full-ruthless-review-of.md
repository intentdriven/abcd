---
id: dcn-2612092030203488
slug: itd-22-on-the-full-ruthless-review-of
date: 2026-12-09
door: two-way
risk: low
on_auto: true
---
2026-12-09 — itd-22, on the full ruthless review of the plan at c9e40ad, iss-2612090649322332 (a failing dogfood build at exit 1 never reaches the sub-agent start shim's fallback, and the pre-tool shim asks the installed binary again on that setup with no fallback line) and iss-2612090649377416 (the reference PATH-rung tables have no row for a PATH entry outside the working tree that is a folder link into it) stay open until step 5 of itd-22's spec is built, and the change that lands step 5 resolves both. Grounds: each concerns what step 5's hook-corpus and shim-failure checks measure, and nothing built before step 5 reads either; the decision the spec cited for the deferral, dcn-2612090616252934, was taken before both issues were filed and names neither. Reverse: resolve either in a change of its own before step 5, as a fix to the reference shims' tests.
