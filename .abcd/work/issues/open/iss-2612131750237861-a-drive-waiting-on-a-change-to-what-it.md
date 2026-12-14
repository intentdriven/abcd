---
schema_version: 1
id: "iss-2612131750237861"
slug: "a-drive-waiting-on-a-change-to-what-it"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "fixing iss-2612131638030281"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal.go"
remedy: "Add a key on the drive's screen, shown only while the drive waits on a change to what it holds (holdAtPass), that takes the hold as it now reads (readRemoteIdentityUnder under the drive's salt, confirmed on the board as a stop is) as the drive's own, says on a line what was accepted, and lets the drive go on; a drive that reads no keys keeps the three ways on it names now."
---

A drive waiting on a change to what it holds (a hook or a held setting that origin's tip does not account for) offers no way to accept the change where it waits. Since iss-2612131638030281 the drive no longer ends on such a change: it takes in hooks that stand as origin's tip holds them, and waits on anything else, naming the change and the ways on (put it back, land it through the default branch, or stop the drive and start it again). The person who has looked at the change and trusts it still has to stop the drive and start it again to accept it. Decision dcn-2612131721200224 rules that the accept is a key on the drive's own screen, never a file or a command, since anything a lane's agent can write or run could clear the check that holds that agent. The key lives in internal/surface/cli/drain_drive.go and the drive screen (drivescreen), which another account's work held when iss-2612131638030281 was fixed, so it was split out here.
