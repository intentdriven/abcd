---
id: dcn-2612021848514114
slug: until-v0-18-0-is-tagged-nothing-merges
date: 2026-12-02
---
2026-12-02 — Until v0.18.0 is tagged, nothing merges to main, the cutting copy's own landings included; and if the re-run's shard 4 (release run 46918854971, attempt 2) times out again, the shard split (macshard-1202) is the first change to merge after it, before #1965 or any other. Grounds: auto-release runs on every push to main and queues behind the live run without cancelling it (cancel-in-progress false), so a merge during the re-run is harmless only while the re-run passes; if it fails, the first merge after it starts a release of v0.18.0 on whatever layout main then holds, and on four shards the loop package's shard passes its 150-minute test timeout (124 minutes on 29 Nov, over 150 on 2 Dec) while holding four of the account's five macOS runners. Arming the runner re-run fix (#1965) now would save minutes if the re-run passes and cost about two and a half hours if it fails. Reverse: arm #1965 from the cutting copy, which land allows through its own hold.
