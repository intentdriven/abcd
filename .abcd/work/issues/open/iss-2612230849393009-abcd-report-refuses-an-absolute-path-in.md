---
schema_version: 1
id: "iss-2612230849393009"
slug: "abcd-report-refuses-an-absolute-path-in"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/report/report.go"
remedy: "Add the backtick to the characters that may stand before a path in pathRe, and in the same change to both sets of characters that may stand around a plugin command in its slash form. With the first alone, a command such as /abcd:capture in backticks, which passes today, would be refused. Test: a field that holds an absolute path in backticks is refused, and one that holds a plugin command in backticks still passes."
---

abcd report refuses an absolute path in a report's fields, but accepts one that stands between backticks, which is how an agent usually writes a path. pathRe in report.go looks for a leading slash or tilde only at the start of the value, after white space or after one of seven punctuation marks, and the backtick is not among them. The effect is small. The check is documented as best effort and not a boundary, and the report's prose is never matched against it, so nothing is let through that could not come in another way. It only means that a report is less tidy than the page promises. Found by reading the pattern.
