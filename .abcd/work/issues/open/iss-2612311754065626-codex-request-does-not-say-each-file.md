---
schema_version: 1
id: "iss-2612311754065626"
slug: "codex-request-does-not-say-each-file"
severity: "nitpick"
category: "documentation"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/codex.go"
remedy: "State the three-word minimum in the request; try any new wording against the old with the model that runs the prompt before it replaces it."
---

The request sent to Codex does not say how many words each line of its files section needs. codexOpening (internal/core/landreview/codex.go:63-70) asks for words of the reader's own after each colon, and a line counts only with at least three (ownWordsNeeded, internal/core/landreview/codex_answer.go:35). A shorter honest line is not counted.
