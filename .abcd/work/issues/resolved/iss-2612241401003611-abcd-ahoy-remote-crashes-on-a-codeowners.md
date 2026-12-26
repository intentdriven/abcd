---
schema_version: 1
id: "iss-2612241401003611"
slug: "abcd-ahoy-remote-crashes-on-a-codeowners"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "building a matcher for ruleset ref patterns, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go"
remedy: "A pattern that does not compile covers nothing, and the audit goes on. Test through codeownersFinding: a file with one Latin-1 pattern and one good one gives a report in which the good one counts."
resolution: "A CODEOWNERS pattern that is not valid UTF-8 now covers nothing, and the audit reads on and reports the path as not covered. A test through codeownersFinding panicked before the change and passes after it."
impact: fix
resolved_by:
  commit: "05f554ddf9696f5f8ff931720adc11830c6ecd06"
---

abcd ahoy remote crashes on a CODEOWNERS file with a badly encoded character. codeownersGlob in internal/core/ahoy/remote_baseline.go turns each pattern into a regular expression that must compile, and a pattern that is not valid UTF-8, such as one with a Latin-1 accented letter, does not. The whole audit then stops with a Go panic instead of a report. Confirmed on 24 December 2026 with a throwaway test.
