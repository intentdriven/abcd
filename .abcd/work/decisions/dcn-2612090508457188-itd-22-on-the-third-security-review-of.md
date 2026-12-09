---
id: dcn-2612090508457188
slug: itd-22-on-the-third-security-review-of
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision letting a restoring promotion ride on auto"
on_auto: true
---
2026-12-09 — itd-22, on the third security review of the plan, every move to supported needs a record not taken on auto. A host record marked on_auto: true is an error naming the host when it moves the host to supported from any other state, whether or not it is the host's first supported record, so a person's demotion cannot be undone on auto. The rest of the rule stands, judged on every host record in id order: a demotion, a loosening of the degradation policy and a first accepted declaration taken on auto are errors, and a repeat does not hide one. Grounds: the review found that a promotion back to supported after a person demoted the host was neither the host's first supported record nor a demotion, so no clause caught it, and the demotion may rest on a live check the suite keeps informative. Reverse: a host whose state moves often for a mechanical reason, and a decision letting a promotion that restores a state a person set ride on auto.
