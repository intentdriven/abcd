---
id: dcn-2612161612149270
slug: a-matrix-launch-makes-its-copies-in
date: 2026-12-16
on_auto: true
---
2026-12-16 — A matrix launch makes its copies in lanes, for every run and not only an experiment's: one lane for all local models, and one for each remote provider, named by the first part of the copy's model route (spc-2612160118357936 step 2). A lane makes one copy at a time, and the concurrency the run declares bounds the remote lanes together. So a run a person launches by hand, whose copies all go to one provider, now makes them one after another whatever concurrency it declares. The copies of a launch used to run as many at once as the run declared, two of one local model included, which the spec replaces in place of the one loop rather than beside it; a second loop for hand-launched runs would keep two behaviours to prove and would still let two local copies share the machine. The limit a person chose is the one thing kept apart: only a declaration with an experiment block sets it, and every other run keeps its runners' own limits. A reviewer's answer keeps its role's limit too, since the person chose how long a try may take and not a reading. To undo it: give laneOf in internal/core/matrix/lanes.go a lane for each copy where the run's lab is not an experiment's.
