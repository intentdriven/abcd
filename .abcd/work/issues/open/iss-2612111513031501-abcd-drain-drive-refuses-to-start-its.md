---
schema_version: 1
id: "iss-2612111513031501"
slug: "abcd-drain-drive-refuses-to-start-its"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Read the synced set from the login at the moment of each launch, including plugins the harness syncs during that launch, turn every one off, and recognise a synced plugin by its install record in the login, not only by a source suffix; a test feeds a start-up report whose synced plugin carries the new source form"
---

abcd drain --drive refuses to start: its first live launch loaded an account-synced plugin, and the plugins check named it as not the harness's own. This is the generic refusal, not the synced one, so the plugin's reported source did not end in @synced. The same login started a drive at 10:29. The account's synced set changed at 15:09, and the 15:11 start was refused before anything started or was reserved. Harness 2.1.340.
