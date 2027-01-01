---
schema_version: 1
id: "iss-2701011407012116"
slug: "review-check-refuses-on-an-unread-remote"
severity: "nitpick"
category: "inconsistency"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/reviewfirst.go"
remedy: "Keep the refusal, name the read that failed in it and correct the heading comment; test first that a failing forge listing gives a refusal that says the forge was not read."
---

The comment heading internal/core/landing/reviewfirst.go says that anything the check cannot read is left to the merge gate. A failed read of the remote tip (line 67) or of the forge pull requests (forgeHoldsHead, lines 93-100) instead counts as no, so a head without a receipt is refused. A person whose remote or forge cannot be reached is asked for a review pair and hears nothing of the read that failed.
