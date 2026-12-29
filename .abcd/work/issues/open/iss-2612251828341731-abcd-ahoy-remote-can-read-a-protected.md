---
schema_version: 1
id: "iss-2612251828341731"
slug: "abcd-ahoy-remote-can-read-a-protected"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go"
remedy: "Read a brace outside a character set as the character itself, and where any ref pattern is refused, say in the finding's note which ruleset held it and that it was not read. Table test: an exclude with a brace leaves v1.0.0 covered, and a pattern with a backslash is named in the note."
---

abcd ahoy remote can read a protected release tag as unprotected where a tag ruleset excludes a pattern that holds a brace, and does not say that it could not read the pattern. This holds once the change that reads ruleset ref patterns as GitHub does is on main. There writeRefLevel in internal/core/ahoy/remote_baseline.go refuses a brace outside a character set, although without brace expansion, which GitHub does not support, a brace is an ordinary character. refCovered treats a pattern it cannot read as covering nothing when it is an include and as leaving the ref out when it is an exclude, so an exclude such as one for tags that begin with a brace takes v1.0.0 out of an otherwise complete ruleset. The person sees unprotected, with no note. Found by reading on 25 December 2026; no run has shown it.
