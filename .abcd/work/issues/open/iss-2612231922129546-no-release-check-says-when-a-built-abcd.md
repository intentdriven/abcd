---
schema_version: 1
id: "iss-2612231922129546"
slug: "no-release-check-says-when-a-built-abcd"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/owned_copy.go"
remedy: "Add a release check that fails when a built program passes three quarters of the limit, read from the shared constant."
---

No release check says when a built abcd program is nearing the largest size that is taken (256 MiB, one constant for update and install). The earlier limit of 64 MiB was found only when a build of 23 December 2026 came within a few per cent of it.

## Figures 2026-12-23, fourth round

The program had grown to 97 per cent of the earlier limit before a reader, not a check, found it (iss-2612231913489362). Finding every size limit that a program file passes through took several rounds of searching. The release check asked for here is one case of a wider gap: no check says when anything is nearing a fixed limit of abcd's own. iss-2612231845443500, filed the same day, is another such limit.
