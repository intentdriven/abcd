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
resolution: "Fixed on main before this capture, first released in v0.18.3. The 15:11 start ran v0.18.2, which turned off no account-synced plugin and refused every plugin not the harness's own in the generic words. a6fd8e2824 turns off every plugin synced into the login at each walled launch, read again just before it, and 201295d714 with 1f907d1047 name one still loaded as synced (PR #2040); b89d83de1a, in the same release, reads only the person's own settings on each launch. The drive started cleanly on v0.18.3 at 15:14, and a test now feeds a plugin synced after the drive's first launch and passes on main"
impact: internal
---

abcd drain --drive refuses to start: its first live launch loaded an account-synced plugin, and the plugins check named it as not the harness's own. This is the generic refusal, not the synced one, so the plugin's reported source did not end in @synced. The same login started a drive at 10:29. The account's synced set changed at 15:09, and the 15:11 start was refused before anything started or was reserved. Harness 2.1.340.
