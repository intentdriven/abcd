---
id: dcn-2612090112537052
slug: split-the-vertex-records-from-the
date: 2026-12-09
on_auto: true
---
2026-12-09 — Split the Vertex records from the Antigravity records so the Vertex intent can land and build tonight. Grounds: the Vertex intent, spec and ADR passed three review rounds clean on the combined branch, while each round found new majors in the Antigravity records; the build refuses an intent not planned on the default branch, so holding Vertex behind Antigravity's fix rounds held the person's priority build. Branch vertexrec-1209 carries the six Vertex commits cherry-picked onto main; vertex-1208 keeps the Antigravity work and is rebased after vertexrec lands. Reverse: drop vertexrec-1209 and land vertex-1208 whole.
