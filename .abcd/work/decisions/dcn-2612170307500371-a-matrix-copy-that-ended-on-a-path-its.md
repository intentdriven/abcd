---
id: dcn-2612170307500371
slug: a-matrix-copy-that-ended-on-a-path-its
date: 2026-12-17
on_auto: true
---
2026-12-17 — A matrix copy that ended on a path its model chose, which the harness refused, stays tried and failed and is flagged with that path (step 13 of spc-2612160118357936, dcn-2612161359197988): the trial record carries refused_path (empty on every earlier record, so an older run still reads), the failed copy's reason names it, and a builder's findings list it under refused with the path in files. Only a file call of opencode carries a path: a refused shell call names none and is the model's failure without one, and claude ends no session on a refusal. A path is the model's own text, so it is kept as written but clipped, masked and without the person's home. A refusal that cannot be told from the harness's report as abcd's own stays tried: calling a model's own failure not run is the costly mistake. To undo: drop the field and the findings list; the copy's reason keeps the path.
