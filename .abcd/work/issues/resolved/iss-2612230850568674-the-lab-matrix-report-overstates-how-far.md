---
schema_version: 1
id: "iss-2612230850568674"
slug: "the-lab-matrix-report-overstates-how-far"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/stats.go"
remedy: "For the order figure only, take chance disagreement as one half within each pair: alpha is one minus twice the observed disagreement, with no small-sample term, bootstrapped over pairs as now. Leave the good-enough figure as it is. Do not code each value as first or second by copy id: agreeing judges would then give one value everywhere and read as not estimable. In the same change, record a decision amending dcn-2611211344327507 that says how chance is taken, and correct the wording in stats.go and the brief. Test: identical rankings give 1, two exactly reversed judges give -1, seeded random rankings give about 0."
resolution: "The order figure takes chance disagreement as one half within each pair of copies (dcn-2612231502440952), so judges ranking at random read about nought and two reversed judges read -1; the good-enough figure is unchanged."
impact: fix
resolved_by:
  commit: "00bb014ebd"
---

The lab matrix report overstates how far the judges agree on the order of copies. Judges who rank at random read as agreeing moderately, so a person may trust model ratings drawn from judges who share no judgement. In internal/core/matrix/stats.go, agreement() makes one unit for each pair of copies and records as each judge's value the id of the copy put higher. krippendorff() then takes chance disagreement from all copy ids pooled across pairs, although only two values are possible within one pair. Recomputed with three random judges over 500 draws, alpha was 0.34 with 4 copies, 0.42 with 8 and 0.48 with 24, where about 0 is right. The figure is right only at full agreement. By calculation, at 8 copies three judges who agree on 79% of pairs read 0.75 where 0.58 is meant, which lifts them over the usual 0.667 threshold, and two judges in exactly reversed order read -0.12 where -1 is right. The figure is printed for any writing task with three member judges. Related: dcn-2611211344327507 chooses nominal alpha, but not this coding of the values.
