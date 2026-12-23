---
schema_version: 1
id: "iss-2612230853123344"
slug: "when-abcd-ahoy-install-replaces-the-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/apply.go"
remedy: "Remove the os.Remove calls and let the atomic rename replace the entry. Record the mode change and drop or restamp the provenance record only after the write succeeds. Where an entry stood, word the write's refusal as the existing removal tests expect (could not replace the existing PATH entry) and say it is left as it was. Test: fail the write over an existing entry and find that entry still there."
---

When abcd ahoy install replaces the abcd entry on PATH and the write fails, the working entry is already gone. installOwnedEntry and installDevShim in apply.go remove the old entry before writing the new one, although fsutil.WriteFileAtomic renames over the target and needs no removal. installDevShim also drops the provenance record and records the change of install mode before the write. installOwnedEntry records a mode change early only when the old entry is a dev shim. So the changes list can say the mode switched when nothing was installed. The failure is reported, but installOwnedEntry's note does not say the old entry was removed. This was found by reading. It needs a narrow failure such as a full disk, and running install again restores the entry.
