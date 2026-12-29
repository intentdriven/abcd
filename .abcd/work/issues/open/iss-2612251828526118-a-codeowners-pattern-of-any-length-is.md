---
schema_version: 1
id: "iss-2612251828526118"
slug: "a-codeowners-pattern-of-any-length-is"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go"
remedy: "Time the audit on a CODEOWNERS file of one very long pattern, then give CODEOWNERS patterns a length bound under which a longer one covers nothing, and compile each line once for all paths."
---

A CODEOWNERS pattern of any length is compiled by abcd ahoy remote once for each path it checks. codeownersGlob in internal/core/ahoy/remote_baseline.go sets no bound on a pattern, and codeownersFinding reads the file again line by line for every path that decides what CI runs and what a release publishes, so one very long line in a file of up to 1 MiB is compiled many times over. A person would only meet a slow audit; how slow was not measured. Ref patterns from a tag ruleset get a length bound in the change that reads them as GitHub does, and these get none. Found by reading on 25 December 2026; no run has shown it.
