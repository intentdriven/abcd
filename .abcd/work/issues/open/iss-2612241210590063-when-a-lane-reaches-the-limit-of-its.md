---
schema_version: 1
id: "iss-2612241210590063"
slug: "when-a-lane-reaches-the-limit-of-its"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/capdefer.go"
remedy: "In `capFilingFor`, pass the return through `landing.NormalizeLineBreaks` before `readCapFindings`, as `validate.go`, `judge.go` and `sheet.go` do; the digest check stays on the bytes as they are. Tests, failing first: a return with a minor finding and a major one without a security word, separated by a carriage return, and the same with U+2028, holds the lane; two minor ones give two findings; a return with Windows line ends and a `FIX-FIRST` label reads like the same return with line feeds."
---

When a lane reaches the limit of its repair rounds, abcd reads the reviewer's return and files what is left as issues. `capFilingFor` in `internal/core/implement/loop/capdefer.go` hands the return over as it stands, and `eachCapFindingsLine` splits it at a line feed only. A finding that follows another line break, such as a lone carriage return or U+2028, becomes part of the finding before it: it gets no issue of its own, and its severity is not read. So a lane whose second finding is major can land. A second finding whose words bear on security still holds the lane. A return with Windows line ends errs the other way: a label such as `FIX-FIRST` between the findings is not known as a label (`capLabelRe`), and the lane is handed back. Every other reader of a return in the loop, and the reader of review receipts, first turns each such break into a line feed (`landing.NormalizeLineBreaks`). Since v0.18.1. Found by reading; no return with such a break has been seen. Neighbour: iss-2612231914219939.
