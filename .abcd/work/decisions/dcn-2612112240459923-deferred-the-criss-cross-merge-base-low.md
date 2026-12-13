---
id: dcn-2612112240459923
slug: deferred-the-criss-cross-merge-base-low
date: 2026-12-11
on_auto: true
---
2026-12-11 — Deferred the criss-cross merge-base low the autoscope-1211 security review raised at 171cf3a to iss-2612112240390193 rather than holding the landing. Grounds: guard settings is advisory and enforces nothing; the shape needs a branch that merged a tightening branch and then restored an older looser config; both reviewers otherwise cleared the branch, and every prior round's findings are closed. Reverse by fixing iss-2612112240390193 (merge-base --all, judge every base) before the next release or by holding the branch.
