---
schema_version: 1
id: "iss-2612230850598947"
slug: "the-lab-matrix-report-can-state-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/stats.go"
remedy: "Cap the figure at 1. Where it was over 1, say these repeats could show no difference short of every copy passing against none; where the report's own test would not find even that, as at 1 copy each, say they could show none. Do not say that no difference could be detected at 2 or 3 copies each: that is false. Test: at 3 and 3 copies the note states no number above 1 and gives the first sentence; at 1 and 1 it gives the second."
---

The lab matrix report can state a smallest detectable difference larger than 1 between two pass rates, which is impossible. minDetectable in internal/core/matrix/stats.go returns the normal-approximation figure with no upper bound, and report.go prints it in the comparison note and in the limitations. It happens at small repeat counts: recomputed, 1.14 with 3 copies each and 1.98 with 1 copy each, at a pooled pass rate of 0.5. The smallest pilot and every quick look reach it. What is true is narrower than the number suggests: at 2 or 3 copies each the report's own test would still find one difference, every copy passing against none, and at 1 copy each it would find none. The same sentence goes on to say the pair is not ranked, so nobody is likely to act wrongly on it. No test pins a value above 1.
