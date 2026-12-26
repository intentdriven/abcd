---
schema_version: 1
id: "iss-2612231403551475"
slug: "under-a-stop-a-drain-names-every-run-it"
severity: "minor"
category: "ux"
source: "review-followup"
found_during: "security review of a follow-up branch"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/stop.go"
remedy: "Have mayWholeSave's refusal carry whether a live driver holds the run, and have drainStop keep its current step line only where one does; for a run with no driver named or a driver gone, say that nothing touched the run, that it has no driver to take the stop, and that it can be taken up once the stop is lifted; where the process table cannot be read, say the run is left as it stands and abcd cannot tell whether a driver will take the stop; test the four cases: no driver, driver gone, driver alive, process table unread"
---

Under a stop, a drain names every run it left unhalted at another schema version and tells the person that run's own driver takes the stop at its next check, with `abcd implement step --run <id>` from that driver's abcd. That line is wrong for a run with no driver in its control record, or with one whose process is gone: mayWholeSave refuses the whole save for those runs too, but no driver will come for them, and under the stop a step from any other session claims nothing and is refused by the stop itself, so the person waits for a step that never happens. The refusal's reason already says which case holds, that the control record names no driver, that the driver is gone or that it is alive (mayWholeSave in control.go), but drainStop ignores it and puts the same line ahead of every such reason, so for a run with no driver or a gone one the line contradicts the reason that follows it; besides that text, the refusal carries no field the drain could branch on. Found by reading the code; no run has confirmed it.
