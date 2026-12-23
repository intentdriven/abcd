---
schema_version: 1
id: "iss-2612202008446679"
slug: "the-next-step-the-land-review-verb"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "gemfix-1220 sixth review round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/surface/next.go"
remedy: "Name both returns in the land review next step, as the verb's own output and the page's prose already do, and regenerate the page."
resolution: "the next step of abcd land review names both returns of the pair, and the generated blocks follow"
impact: fix
resolved_by:
  commit: "83a459ee0c"
---

The next step the land review verb prints, and the generated land page beside it, names one review return for the receipt, but a receipt needs the pair, so the printed command is refused as written.
