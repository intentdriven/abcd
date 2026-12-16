---
id: dcn-2612161632167415
slug: a-model-matrix-cell-s-harness-joins-a
date: 2026-12-16
door: two-way
risk: low
reverse: "Leave launcher.supervised unset in internal/core/runner/cellenv.go, and each harness leads its own group again, ended only while abcd lives."
files: ["internal/procgroup/supervise.go", "internal/core/runner/proc.go", "internal/core/matrix/groups.go"]
on_auto: true
---
2026-12-16 — A model-matrix cell's harness joins a process group abcd's supervisor leads, rather than being started by the supervisor's shell (spc-2612160118357936 step 4). The harness stays abcd's own child, so its start, its exit status, its output, its limit and its environment are read and given as before, its key never enters the supervisor, and the run's records name the group before a harness is in it. The hidden tests and a local model's server keep the form they had, the shell running the command, from the same one script in internal/procgroup. A harness's backstop is the longest run the load gate allows for its limit and thirty seconds more; a server's is past the longest every copy it serves can take. Each group's beginning and end are two write-once records under the run's groups folder, since a lab's records are never replaced or removed; a beginning that cannot be written refuses the group, and a missing end means the group may still live. A process that leaves its group is out of reach, which is the known limit: abcd says so where the process still holds the copy's output, and cannot see one that closed it.
