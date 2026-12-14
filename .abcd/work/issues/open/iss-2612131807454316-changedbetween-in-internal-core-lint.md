---
schema_version: 1
id: "iss-2612131807454316"
slug: "changedbetween-in-internal-core-lint"
severity: "nitpick"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/receiptcarry.go"
remedy: "Word the error with both sides it compared (comparing <from> with <to>), and have a test that makes git diff fail on a chain step's pair and asserts the refusal names that step's commit, not HEAD."
---

changedBetween in internal/core/lint/receiptcarry.go words its git diff failure as comparing <from> with HEAD whatever its to argument is. The receipt writer of iss-2612130843500460 calls it for each step of the fix chain, comparing a commit with its first parent, so a git failure mid-chain names HEAD as the other side when the comparison was with that step's commit, sending whoever reads the refusal to the wrong pair of commits.
