---
schema_version: 1
id: "iss-2612240520517790"
slug: "when-the-audit-of-a-lane-judges-that-a"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/validate.go"
remedy: "Change one line: in `unmeetableLines`, fold the white space of the reason before it goes to `scanner.RedactRefusal`. Leave the mask and the length cut. Tests, seen to fail first: a reason of two lines is joined by a space. Tests that must hold: an escape character is still masked, and a token, and a key pasted over several lines, are still redacted. If the last fails, fold inside the redaction, after its scan. `keptWordings` wants the same order."
---

When the audit of a lane judges that a criterion cannot be met as written, the hand-back shows the auditor's reason as one line. A line break in the reason becomes a question mark: `first line?second line`. `unmeetableLines` redacts the text, masks control characters and only then folds white space, when no break is left to fold. Moving the fold in front of that mask does not help, because `scanner.RedactRefusal` masks its own result already. The same order stands in nine other places. Most of them get text that is one line, but the wordings that a drain's agent proposes (`keptWordings`) can hold a break too. Only the look of the text is harmed. Found by reading the code; it was not run.
