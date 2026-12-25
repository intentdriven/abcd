---
schema_version: 1
id: "iss-2612181331029060"
slug: "the-experiment-and-matrix-packages"
severity: "minor"
category: "observation"
source: "review-followup"
found_during: "code review of matrixpath-1218"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/experiment/experiment_test.go"
remedy: "give the runner a test seam for where it looks up opencode, settable only from Go code (a hook in an internal test-support package the runner reads), never from the environment or config, and have both TestMains point it at no program, so PATH stays whole; a failing stand-in on PATH would not do, since the check passes only where none is found"
---

The experiment and matrix packages' TestMain hide the operator's opencode by dropping every PATH folder that holds an opencode file, so any other program in that folder goes too. Where opencode sits in a shared folder such as /usr/bin or a package manager's bin, git, make, cp and sleep leave PATH: the clone tests fail on git not found and the tests that skip without make or chflags skip silently. With opencode alone in its own install folder nothing else is lost, which is why it has not shown. Both packages have the filter on main: the experiment package's and, since matrixpath-1218 (iss-2612181328336209), the matrix package's.
