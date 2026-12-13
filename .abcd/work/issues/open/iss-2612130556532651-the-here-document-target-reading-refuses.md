---
schema_version: 1
id: "iss-2612130556532651"
slug: "the-here-document-target-reading-refuses"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrixstore.go"
remedy: "Accept UTF-8 letters and a trailing ~ in plainTarget, decide ! and ~user/ on whether either shell expands them there, and add a row for each."
---

The here-document target reading refuses note lines whose target holds a byte it does not take: a non-ASCII name (/tmp/s/résumé.md), a trailing ~ (x.md~), a ! (n!.md) or a ~user/ folder, when the body names a run record and the line also writes somewhere it does not fix (ls | tee "$LOG"); the same line with resume.md is allowed. Round 39 named what the target may hold in the comment and added the after-body allow row; the bytes stay refused. Found by the routeflag-1210 ruthless review of 5af9596.
