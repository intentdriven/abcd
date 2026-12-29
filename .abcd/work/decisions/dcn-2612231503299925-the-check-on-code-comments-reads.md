---
id: dcn-2612231503299925
slug: the-check-on-code-comments-reads
date: 2026-12-23
reverse: "Key entries on file and id alone, or read test files with a marker on each example."
run: run-2612231442515828
agent: 97b817e9-53d9-4484-89ca-2c50edbac4ee
intent: itd-2612231258074417
on_auto: true
---
2026-12-23 — The check on code comments reads production Go only, not test files, since test comments use record ids as made-up examples and were not measured. A baseline entry holds the file, the id and how many places in that file cite it, so one more stale citation in a file the baseline names is refused, which the file and id alone would let through (this narrows dcn-2612231326222486). A cited record whose file was pruned after it was replaced is followed through the successor that names it as replaced. That the baseline can grow, by a named command and only for citations a record's own change made stale, departs from the letter of the ratchet principle and keeps its point. Decided by the technical facilitator on auto (itd-2612231258074417).
