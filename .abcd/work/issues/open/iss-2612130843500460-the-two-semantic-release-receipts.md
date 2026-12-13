---
schema_version: 1
id: "iss-2612130843500460"
slug: "the-two-semantic-release-receipts"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "v0.19.0 release cut retrospective"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/work/reviews"
remedy: "Add a verb under launch that writes both receipts for the roll commit from the reviewers' returns and the fix commits, computing the manifest hash, policy and carriedFrom itself, so the cut only supplies the returns and launch receipts checks what abcd wrote"
---

The two semantic release receipts (docs-currency-reviewer.json and iss35-brief-surface-crosscheck.json under .abcd/work/reviews/<roll sha>/) are assembled by hand at every cut: the VSA fields, the policy prompt hash, the manifest hash computed with shasum, each failing finding with its disposition, and carriedFrom when the roll is redone; in the v0.19.0 cut they were rebuilt by hand after each re-roll, and launch receipts only checks them afterwards.
