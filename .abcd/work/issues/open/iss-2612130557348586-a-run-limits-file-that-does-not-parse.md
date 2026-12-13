---
schema_version: 1
id: "iss-2612130557348586"
slug: "a-run-limits-file-that-does-not-parse"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "autoscope-1211 reviews of 64ecf3b"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_limits.go"
remedy: "Let --reset replace a run limits file that does not parse with one that holds no run-time limits, saying it did so, or have the refusal name the file and how to clear it; with a test."
---

A run limits file that does not parse blocks abcd implement load limit <key> --reset, the one command meant to take a key back out of it, so the person has to remove the file by hand. Carried by the autoscope-1211 reviews of 64ecf3b.
