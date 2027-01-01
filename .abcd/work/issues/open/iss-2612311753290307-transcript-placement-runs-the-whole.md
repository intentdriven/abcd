---
schema_version: 1
id: "iss-2612311753290307"
slug: "transcript-placement-runs-the-whole"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "release review against v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_session_end.go"
remedy: "Ask git for the root commit directly, keeping the difference between no repository and a failed answer; a test places two copies from one directory and sees no setup survey."
---

At session start, placing transcripts left by ended sessions runs the whole setup survey once for every waiting copy. resolveCwdRepo (internal/surface/cli/hook_session_end.go:137) calls ahoy.Detect (:141) to learn only the root commit, and history.PlacePending calls it for each copy (internal/core/history/pending.go:303, placeTarget at :427). 25 copies from one managed repository cost 25 surveys, including 25 temporary trees for the local-folder check, estimated at more than half a second while the prompt waits. Read from the code, not run. The same loop's staging lookup is filed beside this as a cost of its own, since either can be repaired without the other.
