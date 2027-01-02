---
id: dcn-2701020352012998
slug: a-readme-part-that-abcd-places-as-a
date: 2027-01-02
rule_texts: none
on_auto: true
---
2027-01-02 — A README part that abcd places as a block of its own gets one blank line, above it (below it at the top of the page), not one on each side as spec spc-2610031704338417 says. The reason: taking the part out again gives the file back byte for byte, and the part begins and ends on a comment line, so the page renders the same either way. Where that blank line alone keeps a paragraph written above the part apart from the text below it, removal leaves it. To go back: make placing add a blank line on both sides and removal take both, and change the byte-for-byte tests with it.
