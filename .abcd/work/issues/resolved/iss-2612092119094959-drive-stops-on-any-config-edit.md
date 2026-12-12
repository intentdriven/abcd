---
schema_version: 1
id: "iss-2612092119094959"
slug: "drive-stops-on-any-config-edit"
severity: "major"
category: "inconsistency"
source: "user-observation"
found_during: "drain --drive ended after the person edited models.classes, 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Hold the drive to its own promise: compare only the parts read once for the drive (runner settings, provider blocks, the denylist and the other declaration files), so an edit of models.classes, models.effort or review keys is taken at the next run start without a stop; when a held part does change, finish or park the lane in hand at its next stage boundary before ending, and name the changed key in the stop line."
resolution: "A drive now compares the machine's config.json member by member, every top-level member but models (the class map and the effort) and review (the review set), which are taken at the next run start and stop nothing (dcn-2612100004130262, revising dcn-2612092123283539; the exception accepted in dcn-2612100207502352); an edit of any other member, facilitator.mode and land.* included, stops the drive before its next stage, and the stop line names every key that changed, quoted, up to five and then how many more. The lane in hand is left in progress with its run and branch kept, and the next start takes it up and drives it to its end (internal/core/implement/loop/terminal_wall_resume_test.go). Each run a drive starts asks again whether its reviewers can launch; one that cannot is refused before the run writes or reserves anything of its own, and the drain's move stops on it, the judgement's reservation released, so the drive ends naming the model and no other issue is reserved or judged. A run that starts on a review set other than the one the drive's question showed says how in its record, and a drive that re-executes itself onto a newer release carries that set across the move, so the comparison holds through it. The other declaration files are still compared whole."
impact: fix
---

A drive stops outright, mid-lane, when any byte of ~/.abcd.noindex/config.json changes, although its own plan screen tells the person that the class map and the review set are read again as each run starts (internal/surface/cli/drain_drive.go, the settings row, iss-2611110527425474). The wall check hashes the whole file (personDeclarations and declaredNow in internal/core/runner/wall.go) and refuses before the next stage, so on 2026-12-09 an edit of models.classes, the very key the screen says is re-read, ended a drive with 2h14m of implement work in hand, and the stop names the file but not the key that changed.
