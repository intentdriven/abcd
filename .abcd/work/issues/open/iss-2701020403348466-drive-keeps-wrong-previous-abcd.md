---
schema_version: 1
id: "iss-2701020403348466"
slug: "drive-keeps-wrong-previous-abcd"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_update.go"
remedy: "Before the swap compare the digest of the installed file with the one the drive runs; where they differ, keep a copy of the binary the drive runs as the previous one, or do not take the release and say that the installed file was changed by something else."
---

A drive that takes a newer release can keep the wrong file to go back to. A drive runs v1 from its private copy; the person runs abcd update, which installs v2 and says the drive carries on; at its next check the drive takes v3. Before the swap nothing compares the installed file with the binary the drive runs (internal/surface/cli/drain_drive_update.go), so v2 is kept as the previous abcd. If v3 then cannot be started, the way back asks that the kept file be the one the drive runs or came from, refuses it and restores nothing. Where v3 cannot be executed at all, the drive goes on with v1 while v3 stays installed. Where v3 starts and then fails before its first move, the drive ends: the promised return to the old version does not happen and the drive stands still until the person acts. A file the person had put at the installed path is replaced as well and is found only under the previous name. Read in the code, not run.
