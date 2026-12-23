---
schema_version: 1
id: "iss-2612230849306007"
slug: "a-change-that-stops-masking-an-earlier"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_repeat_test.go"
remedy: "Require the masked name, question marks included, in the picture instead of only looking for the raw characters. Test: remove SanitizeLine from gone(); TestAnEarlierRunsModelNameIsDrawnMasked must fail because the line separator is drawn as a space."
---

A change that stops masking an earlier run's model name on the line that says the model is gone would pass the tests. The behaviour works today; only its test is missing. TestAnEarlierRunsModelNameIsDrawnMasked puts an escape sequence and U+2028 into the name and looks for them in the picture of the emulated window. The emulator takes a colour sequence as colour, and U+2028 becomes a word break when the line is wrapped, so neither can appear. Escape bytes are also masked again where the list draws the line, so removing SanitizeLine in gone() (experiment_repeat.go) would only show a space where a question mark is drawn now. The list's own masking is covered by another test (internal/surface/cli/ask), so escape sequences stay guarded. Found by reading the code; no test was run.
