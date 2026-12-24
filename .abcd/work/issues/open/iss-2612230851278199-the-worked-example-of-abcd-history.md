---
schema_version: 1
id: "iss-2612230851278199"
slug: "the-worked-example-of-abcd-history"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/surface/examples.go"
remedy: "Put a placeholder source path in the example. Test: the example, with its placeholder filled, gets past argument checks in a repository with no history config."
---

The worked example of abcd history ingest, shown in its help, is refused in a repository with the default settings. The example in examples.go gives --into but no source path. Without a path the command reads ingest_roots from .abcd/config/history.json, and the default declares none, so it stops and asks for a path or that setting. This was found by reading; no command was run. It happens to anyone who copies the example in a repository that has not declared ingest_roots.
