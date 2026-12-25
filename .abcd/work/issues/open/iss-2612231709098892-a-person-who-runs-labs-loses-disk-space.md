---
schema_version: 1
id: "iss-2612231709098892"
slug: "a-person-who-runs-labs-loses-disk-space"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lab/mint.go"
remedy: "First show each snapshot's size in `abcd lab --list` and name the stage in bare `abcd lab`, deleting nothing. Then `abcd lab discard <lab-id>` archives only what lies beyond the pin (all history if the pin is unreachable) and deletes only after proof: the right lab, over and not in use; nothing outside the commits; every commit carried; the archive read back into an empty repository, as `git bundle verify` is not enough. Rename the tree and look again before removing. Anything unreadable keeps everything. Keep what the work-binary gate reads there; record that dcn-2608310000000013 is narrowed. Test, seen failing first: the size is listed; an untracked file refuses; a commit reads back."
---

A person who runs labs loses disk space with each `abcd lab mint`, and no abcd command shows it or gives it back. Mint makes a full clone of the repository in the lab's `snapshot/` folder. The lab's `INTENTION.md` and itd-2609251624540864 say to archive it as a bundle and delete the live tree, but no verb does that: `DiscardExperiment` refuses a lab a person minted, and the guard refuses an agent the delete by hand. Measured on one computer on 23 December 2026: 45 of 48 labs still had their snapshot, 6.2 GB with shared files counted once, about 5 GB of it checked-out files. `abcd sweep` does not cover the lab store. The lab home and its documents are meant to stay, and no work is lost. The rest was read in the code; no test was run.
