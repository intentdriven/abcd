---
schema_version: 1
id: "iss-2612230851291120"
slug: "the-details-screen-of-an-earlier"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/experiment/details.go"
remedy: "Carry the set-aside count into DetailResult and show it as N set aside beside N not run in internal/surface/cli/experiment_details.go. Leave the edited-tests count to the owner of the design. Test: a run with one set-aside try shows 1 set aside on the details screen."
---

The details screen of an earlier experiment run shows passed out of tried without saying that some tries were set aside. A builder with three tries, two set aside by the compliance check and one passed, reads 1/1 in green with no note. DetailResult in internal/core/experiment/details.go carries no count of set-aside tries, and they are in neither tried nor never ran. It needs a compliance exclusion or an unexamined copy. The same screen also leaves out that passing tries edited existing tests, which the end screen does say; that follows the written design in itd-2612141509467149 and is not part of this fault. Found by reading the code.
