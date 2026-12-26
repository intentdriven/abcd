---
schema_version: 1
id: "iss-2612260956492692"
slug: "review-prompt-paragraph-marks"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "the person marking a decision reviewed, 26 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/decide_gap.go"
remedy: "Draw the decision text with `wholeLines` at both prompts, give every line the indent the first one has, and test with a two-paragraph decision that both paragraphs show and no `??` does."
---

The prompt of `abcd decide --reviewed` shows `??` wherever the text of a decision has a blank line between paragraphs. A long decision then reads as one damaged block at the moment the person is asked to judge it, and `--keep` draws it the same way. `reviewDecision` passes the whole text through `wholeField`, which is made for one value on one line: it calls `termsafe.SanitizeLine`, and that turns each control character, the line feed included, into `?`. A single line break therefore shows as one `?`. `wholeLines`, beside it in `internal/surface/cli/capture_summary.go`, sanitises a block and keeps its lines. iss-2612162213098870 plans a redraw of this screen and does not mention these marks. Seen on 26 December 2026 while the person reviewed dcn-2612251306097571.
