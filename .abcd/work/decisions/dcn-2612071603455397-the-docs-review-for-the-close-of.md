---
id: dcn-2612071603455397
slug: the-docs-review-for-the-close-of
date: 2026-12-07
on_auto: true
---
2026-12-07 — The docs review for the close of itd-2610222215485265 found no false brief sentence and noted two places where the intent's criteria and the shipped code differ. Both are left as they are, and neither stops the close. First, criterion 1 and decision 4 give the drive a default cap of eight, but the drive now runs with no cap by default and counts its own cap across the drains it works. That change came from spc-2611251810508418 step 4 (itd-2611251809580662), and decision 4 is amended to point there. Second, criterion 8's staged Ctrl-C (stop after the lane, then an orderly stop, then a kill) is the criterion of itd-2611150636498012, which this intent already names and which is still planned. It ships with that intent; today's code has two presses, as the brief says. Decided by the builder while the product thinker was away. To reverse: hold the close until the drive's default cap returns to eight, or until itd-2611150636498012 ships.
