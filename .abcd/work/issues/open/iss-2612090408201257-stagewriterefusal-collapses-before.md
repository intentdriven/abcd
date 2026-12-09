---
schema_version: 1
id: "iss-2612090408201257"
slug: "stagewriterefusal-collapses-before"
severity: "major"
category: "security"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/stagewrites.go"
remedy: "judge the link-resolved form, walked component by component as the kernel walks it, as well as the collapsed one, and refuse where either leaves the allowed directories or where they differ, with a test that fails first"
---

StageWriteRefusal collapses .. before resolving links, so a path through an in-tree link to the tree root then .. judges inside the tree while the kernel reaches outside
