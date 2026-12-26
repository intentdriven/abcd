---
schema_version: 1
id: "iss-2612260354485206"
slug: "a-checklist-write-can-lose-a-drop-commit"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "joining the checklist move with the drop tips file"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/store.go"
remedy: "Have the write keep the verdict of its own read on the tips file: where that read passed the file over, refuse the write with nothing written."
resolution: "A write whose own read passed the drop tips file over is refused, with the reason that read found, and writes nothing, however the file reads at a second look. Run again, it reads the file afresh."
impact: fix
---

A checklist write can lose a drop commit that only the list held, and say nothing. The write's own read passes checklist.dropped-heads.json over, after a read or a secret scan of it that fails, which takes every commit off the items it hands on. A second look at the file during the same write succeeds, so the write saves a list and a tips file that both lack the commit. The branch then counts as owed again.
