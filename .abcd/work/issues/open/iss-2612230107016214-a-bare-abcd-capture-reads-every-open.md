---
schema_version: 1
id: "iss-2612230107016214"
slug: "a-bare-abcd-capture-reads-every-open"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Let capture.Status return the number of open issues by severity, which it knows before it cuts the list to ten, and draw the summary in surface/cli/cli.go from that instead of calling capture.List."
---

A bare abcd capture reads every open issue twice and asks git for the state of the ledger twice. The first pass already holds all open issues, but returns only the ten newest. The summary then needs the count by severity and reads them all again: about 1,800 files, and more with every issue filed. It is roughly a quarter of a command that takes 0.6 seconds.
