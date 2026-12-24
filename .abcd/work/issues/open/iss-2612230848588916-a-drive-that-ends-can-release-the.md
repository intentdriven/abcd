---
schema_version: 1
id: "iss-2612230848588916"
slug: "a-drive-that-ends-can-release-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal.go"
remedy: "In letGo, and in the list leftHeld makes, skip a run that drivenElsewhere reports and say it is left to its driver. Leave haltOnSignal as it is: halting on a stop is decided and pinned by a test. Test: a lane held by a live driver and the drive ended at its time bound; the reservation must still be held on origin."
---

A drive that ends can release the reservation of a drain lane that another live session is working on. At an end other than a stop, such as its time bound, a limit, a wall or a refusal, letGo (terminal.go) releases every lane recorded in progress that the drive has not passed over, and unlike letGoTakenUp it never asks drivenElsewhere. The issue is then free on origin, so a peer can reserve it, and the other session's landing is refused until it reserves again. The lane's files stay where they are. A stop is different: haltOnSignal halts and releases such a run on purpose, which a test pins (spc-2611141617199772). It needs a second session driving one of the drain's runs and the drive ending before the lane is set aside as stuck. A test that called letGo on such a run saw the release; a whole drive ending this way was not run. Related record: dcn-2611270753395749.
