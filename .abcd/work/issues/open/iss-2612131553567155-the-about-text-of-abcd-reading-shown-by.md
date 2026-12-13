---
schema_version: 1
id: "iss-2612131553567155"
slug: "the-about-text-of-abcd-reading-shown-by"
severity: "nitpick"
category: "ux"
source: "user-observation"
found_during: "abcd explain reading, 13 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/reading.go"
remedy: "Reword the second paragraph of the reading verb's About text (internal/surface/cli/reading.go, the paragraph that opens with Blindness) to say the reader is handed no context, which is what makes the reading cold; make the same change on the plugin page commands/reading.md, in its opening paragraph and in the dispatch section's closing caution that calls a reader with repository access instructed blindness; then regenerate docs/reference/cli/commands.md from the command tree with go generate ./internal/surface/cli, since its drift test fails until the page matches. The other uses of the word stay: the blindness core heading and its begin and end markers in the four shipped cold-reading agent definitions (agents/cold-reading-*.md), a term the reader agent is handed and internal/core/reading/definitions_test.go pins; the past entries in CHANGELOG.md, which are history and never rewritten; and code comments and contributor notes."
---

The About text of abcd reading opens with the sentence that it assembles the input a cold reading is handed; its second paragraph then opens with the word blindness for the property it describes (internal/surface/cli/reading.go, about line 53), which reads as jargon to someone who has not met the term: what it means is that the reader is handed no context, which is what makes the reading cold. The text shows in abcd explain reading, under About, and in the generated reference page (docs/reference/cli/commands.md); abcd reading --help does not show it, since a verb's own help leaves the long text out and points at abcd explain (internal/surface/cli/helpgroups.go). The plugin page commands/reading.md carries the same word in its opening paragraph and in the dispatch section's closing caution.
