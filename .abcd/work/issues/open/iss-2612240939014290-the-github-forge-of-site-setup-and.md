---
schema_version: 1
id: "iss-2612240939014290"
slug: "the-github-forge-of-site-setup-and"
severity: "nitpick"
category: "tech-debt"
source: "agent-finding"
found_during: "repair of the release texts in other projects"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/forge.go"
remedy: "Run gh under the context each method is given, with the context-bound runner in internal/core/github, and test it with a context that is already done"
---

The GitHub forge of site setup and launch scaffold takes a context and ignores it: DefaultBranch and Private in internal/core/site/forge.go run gh under no caller's deadline, so a cancelled or bounded run is held until the 30 second limit of each gh call ends it
