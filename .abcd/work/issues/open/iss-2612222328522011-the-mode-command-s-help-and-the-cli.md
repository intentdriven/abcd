---
schema_version: 1
id: "iss-2612222328522011"
slug: "the-mode-command-s-help-and-the-cli"
severity: "nitpick"
category: "documentation"
source: "review-followup"
found_during: "review of queueact-1220 (PR 2203), rounds 3 and 4"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/mode_away.go"
remedy: "Word the three absolutes in the mode queue help, commands/mode.md and the CLI reference (an open step is never deleted; no open or classed step is ever cut; a settled step under a class is never let go) as holding for every write that makes room, and leave the oversize path to the paragraph that describes it."
---

The mode command's help and the CLI reference say no open or classed step is ever cut, which is absolute; Record.Fit can still let one go on a record past about 63 KiB, a size only a hand-grown record reaches, and mode.md describes that path a few lines further on.
