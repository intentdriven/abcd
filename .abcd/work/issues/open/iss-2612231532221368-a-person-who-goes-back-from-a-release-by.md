---
schema_version: 1
id: "iss-2612231532221368"
slug: "a-person-who-goes-back-from-a-release-by"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_update.go"
remedy: "In all five lines of `driveKeptNote` and `driveGoBack` that say to run the drive again, offer `abcd drain --drive --no-self-update` as a choice, since the line also prints for faults that are not the release's: without the flag the next drive takes `<to>` again while it is the latest; drop the flag once a newer release is out. Keep naming the kept copy. Say the same in `commands/drain.md`. Add no new input to the decision on a swap. Test, seen failing first: after a failure past the first move on a release, running the printed command against an origin whose latest is that release leaves the old one installed."
---

A person who goes back from a release by the line `abcd drain --drive` prints can get that release again from the next drive. `driveKeptNote` and `driveGoBack` say to restore the old version, by the kept copy or `abcd update <from>`, and then run `abcd drain --drive` again. A new drive refuses no release from memory (`newDriveUpdate`), so after its first move it takes the one just left while that is still the latest. adr-2611062149324491 holds a go-back for the rest of one run only. It takes a release that passes the drive's checks and fails later. Where the release cannot start at all, the drive goes back by itself again, at a smaller cost. Read in the code; not seen, and no test was run.

Added 24 December 2026, from a comparison of all the open records with each other: These lines also lose the drive's end, profile and lane cap (iss-2612231532198939). Take the command from DriveResumeCommand, with --no-self-update as an option of it. Pass only the lanes left; where that is not known, say the cap begins again, and never print --max 0. Test: after a failed move, the printed line keeps --until, --profile and what is left of --max.
