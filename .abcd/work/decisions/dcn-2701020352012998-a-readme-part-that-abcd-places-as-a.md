---
id: dcn-2701020352012998
slug: a-readme-part-that-abcd-places-as-a
date: 2027-01-02
rule_texts: none
on_auto: true
---
2027-01-02 — A README part that abcd places as a block of its own gets one blank line, above it (below it at the top of the page), not one on each side as spec spc-2610031704338417 says. The reason: placing adds the part and that single line and removal deletes exactly those two, so a page nobody edited in between holds the bytes it had before; and since the part opens and closes with a comment line, a second empty line would not alter how the page renders. One exception in removal: the blank line stays when it is all that separates a paragraph written above the part from what follows it. To go back: have insertion write an empty line on each side, have composeReadmeRemoval delete the two, and update the tests that compare bytes.
