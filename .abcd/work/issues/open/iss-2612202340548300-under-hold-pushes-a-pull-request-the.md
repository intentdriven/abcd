---
schema_version: 1
id: "iss-2612202340548300"
slug: "under-hold-pushes-a-pull-request-the"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "review-of-stophold-1220"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Judge mergedLocally against the base branch's live tip read from the forge (the target of the pull request's baseRef, which the listing's fields do not carry, or a bounded ls-remote of the base branch) rather than the default branch as last fetched; keep the conflict item owed when the local head does not hold that tip or the tip cannot be read; and test a base tip ahead of the last fetch, and a base tip the local merge holds while the listing's baseRefOid is older. The pull request's baseRefOid will not do: it is not the base branch's live tip and can be older than it."
---

The check that sets aside the forge's conflict once a branch has merged its base locally (mergedLocally) judges that merge against the default branch as last fetched, which can be older than the base the forge holds. Under --hold-pushes the item can then be handed back, so the stop check stops counting it on a reading the forge's base may contradict. The person cannot rely on the hand-back to say so: its conflict note is not always stored (iss-2612202340522092).
