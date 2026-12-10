---
schema_version: 1
id: "iss-2612090324565967"
slug: "the-antigravity-plugin-draft"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "planning itd-22 on 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-2612090324119649-a-team-that-works-in-google-s.md"
remedy: "Once itd-2612081252093459 is on the default branch, run abcd intent edge itd-2612090324119649 --blocked-by itd-2612081252093459, drop the prose-only note under the draft's Typed Links, check that every prose citation of itd-2612081252093459 in the itd-22 records (dcn-2612090322585526, dcn-2612090323588436, the per-host drafts) still names the record as it landed, and resolve this issue in the same change (dcn-2612090323588436)."
resolution: "itd-2612081252093459 reached the default branch as a planned intent; the Antigravity plugin draft now records it as blocked_by, its prose-only note is dropped, and the itd-22 records citing it name it as it landed"
impact: internal
---

The Antigravity plugin draft itd-2612090324119649 depends on the Antigravity runner intent itd-2612081252093459, but that intent is in review on an open pull request and not yet on the default branch, so abcd intent edge refuses it as a blocked_by target and the dependency is stated only in the draft's text.
