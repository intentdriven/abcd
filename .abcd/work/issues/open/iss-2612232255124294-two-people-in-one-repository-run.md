---
schema_version: 1
id: "iss-2612232255124294"
slug: "two-people-in-one-repository-run"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/marker.go"
remedy: "Where `meta.setup_version` and the running abcd are both release tags and the recorded one is newer, report a differing block as written by a newer abcd, with the advice to update, and leave the file alone. Do not count it as something `ahoy install` closes. A missing block is still planted, and a build that is not a release behaves as today. Releases already out cannot be repaired. Test both directions, and that an older recorded version still updates the block."
---

Two people in one repository run different releases. `classifyMarker` (`internal/core/ahoy/marker.go:98`) knows two answers for a block that is present: equal to this program's text, or outdated. A block written by a newer release is therefore outdated, `abcd ahoy` advises `abcd ahoy install`, and the install writes the older text. At a terminal its question does not say that the text goes backwards. The setup version beside it in `.abcd/config.json` is protected and stays at the newer release. Committed, the newer abcd calls the block outdated in turn, and the file goes back and forth. Seen with two builds: 11 older lines in, 9 newer ones out. The cost is an unwanted commit, a possible conflict and, until it is put back, older rules for every agent there. Nothing is lost for good. v0.18.2 to v0.19.1 share one block and v0.19.2 has another, so two people on either side of that release meet this now. The behaviour dates from v0.1.0.
