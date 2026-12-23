---
id: dcn-2612231502440952
slug: in-a-matrix-report-the-agreement-on-the
date: 2026-12-23
door: two-way
risk: low
reverse: "Read the order units with krippendorff in place of pairAlpha in internal/core/matrix/stats.go."
files: ["internal/core/matrix/stats.go"]
on_auto: true
---
2026-12-23 — In a matrix report, the agreement on the order of copies takes chance disagreement as one half within each pair: alpha is one minus twice the observed disagreement, over the pairs two judges or more ranked, with no small-sample term, and its interval is bootstrapped over pairs. This amends dcn-2611211344327507, which names Krippendorff's nominal alpha without saying how chance is taken; the good-enough figure keeps nominal alpha as it is. Grounds: a pair of copies has two orders and no other, while nominal alpha over copy ids pooled across pairs takes chance from every id, so judges ranking at random read as agreeing (about 0.34 with 4 copies and 0.48 with 24, where nought is right) and two judges in exactly reversed order read about -0.12 where -1 is right. Rejected: coding each value as first or second by copy id, since judges who agree everywhere would then give one value and read as not estimable.
