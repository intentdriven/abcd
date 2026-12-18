---
id: dcn-2612162039219645
slug: when-an-experiment-s-copies-of-the
date: 2026-12-16
door: two-way
risk: low
reverse: "Take the call of Prepared.Bundle out of internal/surface/cli/experiment_screens.go; a bundle already made unpacks with tar."
files: ["internal/surface/cli/experiment_screens.go", "internal/core/experiment/experiment.go"]
on_auto: true
---
2026-12-16 — When an experiment's copies of the project are packed (itd-2612141509467149). The command packs the copies with the lab's own bundling once the run has ended and its findings are read, and not one by one while it runs; a run that was stopped packs nothing; a copy that cannot be packed stays whole, is named on the error stream and does not fail the run. Grounds: the reviewer and the findings read the copies, so packing earlier could take one from under them; a stopped run may still be looked into; and a full disk after a good run loses nothing. The cost is that a long run holds every copy on disk until its end.
