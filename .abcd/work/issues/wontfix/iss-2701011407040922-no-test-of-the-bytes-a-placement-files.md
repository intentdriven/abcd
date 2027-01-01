---
schema_version: 1
id: "iss-2701011407040922"
slug: "no-test-of-the-bytes-a-placement-files"
severity: "nitpick"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/pending_test.go"
remedy: "Have that test read the staged file in the store of the newer directory and compare it with the newer bytes; see it fail when placement stages anything else."
wontfix_reason: "The behaviour it calls unheld is held. TestHookSessionEndReStageKeepsNewerBytes (internal/surface/cli/hook_session_end_test.go) ends one session twice with different bytes, lets the next session start place it, and reads the stored record back for a marker on the newer copy's last line, so a stale copy or one cut short fails it. TestHookSessionEndRedactsOnThisPath reads stored content back along the same path."
---

No test reads back what a placement filed, so a placed transcript holding other bytes than its pending copy would pass. TestPlacePendingDoesNotFileARestagedCopyByTheOlderCopysDirectory checks only which store took the session that ended again (internal/core/history/pending_test.go:260-263), and the other placement tests check session names. What could break unseen is that the newest text of a session, and not a stale or cut copy, reaches its store.

## Grounds

- declined: The behaviour it calls unheld is held. TestHookSessionEndReStageKeepsNewerBytes (internal/surface/cli/hook_session_end_test.go) ends one session twice with different bytes, lets the next session start place it, and reads the stored record back for a marker on the newer copy's last line, so a stale copy or one cut short fails it. TestHookSessionEndRedactsOnThisPath reads stored content back along the same path.
