---
schema_version: 1
id: "iss-2612230851291032"
slug: "the-details-screen-of-an-earlier"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/experiment/details.go"
remedy: "In Details, set Unread whenever LoadLost is not empty, by dropping the condition that no metric was recorded, and keep the peaks that were read. Test: a run with one reading that does not decode and others that do shows both the peaks and the line saying not all was read."
---

The details screen of an earlier experiment run can show peak readings, such as GPU memory, with no warning that some load readings could not be read. The highest reading may be the missing one. Details in internal/core/experiment/details.go reports the loss only when no metric at all was recorded, although peaksOf in internal/core/matrix/load.go returns partial peaks together with an error. The end screen of the same run does say that readings are missing. It needs a damaged reading record or one of another schema version, so it is rare. Only a reading that is on disk and does not decode can be shown here; one that a launch failed to write is on no record. Found by reading the code, not seen.
