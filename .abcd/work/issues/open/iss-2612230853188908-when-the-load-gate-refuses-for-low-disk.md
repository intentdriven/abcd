---
schema_version: 1
id: "iss-2612230853188908"
slug: "when-the-load-gate-refuses-for-low-disk"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_disk_trim.go"
remedy: "Say the gate trimmed, both in the opening words and in the outcome that the trim freed nothing, only when some step ran a trim it did not skip. Otherwise say no trim ran here, and that an unfinished one may still free space. Test: a paced step produces neither claim."
---

When the load gate refuses for low disk, it can say that it trimmed the Go cache and that the trim freed nothing, although no trim ran. floorTrim.at in load_disk_trim.go chooses that wording when BytesFreed is zero. That is also true when every step was paced out, unclaimed, skipped or without a toolchain. In the paced case a detached trim may be freeing space at that moment, and the disk is not read again. The lines printed just before give the true reason, so the fault is a wrong summary and changes no behaviour. This was found by reading; no test was run. It happens when the volume is under the floor and another trim started recently.

Added 24 December 2026, from a comparison of all the open records with each other: iss-2612231807071798 adds a case where nothing is trimmed because the cache belongs to the preflight itself. Say that an unfinished trim may still free space only when a step was held back by the hourly pace. For a preflight's own cache give only that reason. Test a paced step and a preflight's own cache: neither says that the gate trimmed.
