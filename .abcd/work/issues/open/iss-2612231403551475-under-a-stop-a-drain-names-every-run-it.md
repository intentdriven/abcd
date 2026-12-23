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
remedy: "Have mayWholeSave's refusal carry whether a live driver holds the run, and have drainStop keep its current step line only where one does; for a run with no driver named or a driver gone, say the run is left as it stands with no driver to take the stop and can be taken up once the stop is lifted; where the process table cannot be read, say the run is left as it stands and abcd cannot tell whether a driver will take the stop; test the four cases: no driver, driver gone, driver alive, process table unread"
---

Under a stop, a drain names every run it left unhalted at another schema version and tells the person that run's own driver takes the stop at its next check, with `abcd implement step --run <id>` from that driver's abcd. That line is wrong for a run whose control record names no driver, or names one whose process is gone: mayWholeSave refuses the whole save for those runs too, but no driver will come for them, and under the stop a step from any other session claims nothing and is refused by the stop itself, so the person waits for a step that never happens. The drain's line is built from the refusal's reason alone, which does not say whether a live driver holds the run. Found by reading the code; no run has confirmed it.
