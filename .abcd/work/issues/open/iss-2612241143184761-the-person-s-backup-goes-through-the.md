---
schema_version: 1
id: "iss-2612241143184761"
slug: "the-person-s-backup-goes-through-the"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eleventh round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/preflightcheckout.go"
remedy: "When abcd makes a folder only to hold a throw-away copy (a preflight checkout, and any copy it comes to make for reviews or tests), mark it as not to be backed up: on macOS the folder's own exclusion mark, which needs no administrator (`tmutil addexclusion <folder>`). Cargo does this for its target folder and also writes a `CACHEDIR.TAG` file there, which other backup programs read (read in its source: `src/compiler/layout.rs` and `crates/cargo-util/src/paths.rs`). Never mark the whole of abcd's home: worktrees with unfinished work and private records lie there and must be backed up. The mark gives back no local space, since the hourly local snapshots hold the whole disk, excluded folders too. Test, failing first: a stand-in preflight checkout carries the mark, and abcd's home and a worktree do not."
---

The person's backup goes through the throw-away copies of a repository that abcd's work makes. abcd makes its preflight checkouts under its home folder, and sessions put review and test copies there, as this repository's rules ask; nothing marks any of them as not to be backed up. On 24 December 2026 a Time Machine backup of 53,842,862 files stood at 3 per cent with about eight hours to go, `backupd` using one core and `fseventsd` 0.6 of one, and `tmutil isexcluded` said that abcd's home is included. The 838 old whole copies of one account alone held 12,732,919 files, almost a quarter of the files of the backup. It costs hours of backup and room on the backup disk, and adds to the load that keeps the test gate shut. Any project on a computer with a backup has the same.
