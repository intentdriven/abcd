---
schema_version: 1
id: "iss-2612171243233211"
slug: "a-retired-refusal-code-names-the-release"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/refusal"
remedy: "At launch ship, require every Retired value newer than the anchor tag to equal the derived version, or have the cut rewrite it to that version, with a test over a registry entry retired in the cut."
---

A retired refusal code names the release it was retired in by hand (decide/no-acceptor says v0.19.2), and nothing checks that value against the version the cut derives, so if the next cut derives another version, abcd explain names a release that never existed.
