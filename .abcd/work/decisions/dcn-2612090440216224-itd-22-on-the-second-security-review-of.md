---
id: dcn-2612090440216224
slug: itd-22-on-the-second-security-review-of
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision judging the latest host record alone again"
on_auto: true
---
2026-12-09 — itd-22, on the second security review of the plan, the not-taken-on-auto rule judges every host record, not the latest alone. The parity check reads every host-state and host-degradations record for a host, those the merge base holds and those the change adds, in id order; a record marked on_auto true is an error naming the host when it is the host's first record declaring it supported, its first declaring degradations accepted, or a record that moves it from supported to adopting or its policy from none to accepted against the record before it, however many records follow it. Grounds: the review found that writing the same line twice on auto left a latest record that was neither a move nor a first, so a demotion or a loosening taken on auto passed without a hand edit. Reverse: a host record format that makes a repeated line impossible, and a decision judging the latest record alone again. (Amended 2026-12-09, on the third security review: every move to supported taken on auto is an error too, not only the host's first supported record, so a person's demotion cannot be undone on auto; dcn-2612090508457188.)
