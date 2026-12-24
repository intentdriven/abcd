---
schema_version: 1
id: "iss-2612231709141432"
slug: "a-person-setting-up-a-provider-with-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ask/picker.go"
remedy: "Use one helper for the drawing and the ENTER key, so that they cannot differ again. Where `enter` would take the text (a typed part, no row kept, text that is not blank and not a number), draw one line saying that ENTER takes it, in place of `filter:` and `nothing matches`, and mark no row. Bare digits stay a choice of a row, and blank text keeps the marked row. While nothing is typed, draw no `nothing matches` line. The same text is taken and the same checks follow. Test, seen failing first: unmatched text on a question with a typed part gives lines with no marked row and no `nothing matches`; a question without one draws as today."
---

A person setting up a provider with `abcd ahoy connect` who types a value of their own, such as a Vertex project, is told that nothing matches it and sees Back marked, although ENTER takes the value. They may go back or give up on a correct value. The picker's `enter` (internal/surface/cli/ask/picker.go) takes unmatched text where the question takes typed text, but `Lines` does not ask that: it writes `filter:` and `nothing matches`, and draws the last row, Back, as chosen. A line that stays on the screen under the rows, such as `Type it, then ENTER`, softens this. It holds for every question with a typed part when the text matches no row. No wrong value is stored by this, and bare digits, which choose a row, are not affected. Read in the code; no screen or test was run.
