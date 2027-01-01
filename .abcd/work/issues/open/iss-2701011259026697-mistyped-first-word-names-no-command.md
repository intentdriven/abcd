---
schema_version: 1
id: "iss-2701011259026697"
slug: "mistyped-first-word-names-no-command"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "a person mistyping the update command"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/usage_errors.go"
remedy: "Where the first word is unknown and a command is near it, by the measure of nearness the sub-verb guard uses, name that command wherever the text form is printed, a pipe included, as intent, capture and decide do, and offer help instead of the whole list; let only the colour and the layout (a red cross, what went wrong, the line to type) depend on a terminal; keep the exit code and the JSON object and do not echo the typed word; start with a failing test that captures the output of updaate and expects update"
refines: [iss-2611252111095541]
---

Typing `abcd updaate`, one `a` too many for the update command, brings back an answer that is hard to take in and gives no help with the slip. It is uncoloured text with no shape to it: abcd reports that it does not know the command, prints every command name it has and sends the reader to `abcd explain`. The word `update` is not offered. One level down abcd does propose the near name, for a sub-verb of `intent` or `capture` (internal/surface/cli/cli.go) or of `decide` (internal/surface/cli/decide.go); the first word of a line gets no such check. The refusal is worded in internal/surface/cli/usage_errors.go. What a refusal should show instead is three things: a red cross, what went wrong and the line to type. iss-2611252111095541, on all the text the command line prints, already notes the missing suggestion; this record is the narrower case.
