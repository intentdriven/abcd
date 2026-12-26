---
schema_version: 1
id: "iss-2612251828553573"
slug: "abcd-ahoy-remote-can-say-codeowners"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go"
remedy: "Compile a question mark as any one character other than a slash. Table test: a pattern with a question mark where the path has a slash does not cover it, and one where the path has a letter still does."
---

abcd ahoy remote can say CODEOWNERS covers a path where GitHub gives it no owner, because a question mark in a pattern is read as matching a slash too. codeownersGlob in internal/core/ahoy/remote_baseline.go writes a question mark as any one character, while its single star stops at a slash. A pattern with a question mark standing where a path has a slash therefore counts as covering that path, and the person is not told to add an owner. Found by reading on 25 December 2026; no run has shown it.
