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
