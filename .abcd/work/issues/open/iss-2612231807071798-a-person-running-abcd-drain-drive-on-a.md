---
schema_version: 1
id: "iss-2612231807071798"
slug: "a-person-running-abcd-drain-drive-on-a"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_disk_trim.go"
remedy: "In `TrimForFloor`, before the claim, compare the cache's path with the stage's home that `ABCD_STAGE_HOME` names. A cache in a preflight folder beside that home is the preflight's own: claim nothing and say `the drive's preflight has a cache of its own`. No new variable is needed; the gate refuses as now. Once the drive itself holds a lane for a low disk, have it call the same trim once from its own process, whose environment names the person's cache. Test, seen failing first: with `GOCACHE` in such a folder, the trim leaves no mark and says why; with the person's cache it claims the mark and trims."
---

A person running `abcd drain --drive` on a low disk gets no space back from the load gate's trim of the Go build cache, and for an hour no other run or lane start of the account trims either. The drive starts its preflight, gate included, with `GOCACHE` set to a new folder of that preflight's own (`PreflightEnv`). So `TrimForFloor` works on that cache, and `runTrimStep` claims the hourly mark first. The person's cache, which could be over its limit, is left alone. The effect seen is small: four trims at the floor in this computer's logs freed 1.0 to 5.9 GiB and none cleared the floor, and the last found 55 GiB under a 100 GiB limit. The gate a lane's stage uses for its own tests is not affected. Read in the code; no test was run.
