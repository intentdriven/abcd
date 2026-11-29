---
id: dcn-2611291028340699
slug: a-recorded-approval-prompt-keeps-a
date: 2026-11-29
---
2026-11-29 — A recorded approval prompt keeps a summary, never the command: the command's first line, or the host's notification message, with the home redacted to ~, credentials in a URL taken out, control and hidden runes masked, whitespace collapsed, and cut to 160 bytes on a rune boundary, ending in an ellipsis when anything was left out. Grounds: the person needs to recognise what the agent wanted, not rerun it; a heredoc or script body past the first line is where the bulk and most of the risk of a long command sit, and the home path is the private detail every command carries. No secret scanner runs, because the hook runs on the host's clock and a token in the first line of a command is already in the session's own transcript. To reverse: change promptSummary or MaxPromptSummary in internal/core/autonomy/prompts.go; entries already kept stay as written until they age out.
