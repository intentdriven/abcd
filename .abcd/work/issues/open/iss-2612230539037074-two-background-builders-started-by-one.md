---
schema_version: 1
id: "iss-2612230539037074"
slug: "two-background-builders-started-by-one"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "away run 23 Dec, two builds"
origin: researcher-authored
production_mode: hand-written
found_at: "the build brief and the SCRATCH rules domain"
remedy: "The build brief template and the SCRATCH rule name a directory per branch under ~/.abcd.noindex/<root-sha>/<branch>-msgs/ for every file a builder writes and later reads, never the session scratchpad; each builder reads back its commit message with git log -1 --format=%B after each commit."
---

Two background builders started by one session wrote their commit-message files into the host's shared session scratchpad under the same file name. One builder's message overwrote the other's, and one builder committed twice with another builder's message before it noticed and committed again. Nothing was pushed. The build brief and the SCRATCH rule do not say where a builder keeps a file it writes and then reads back.
