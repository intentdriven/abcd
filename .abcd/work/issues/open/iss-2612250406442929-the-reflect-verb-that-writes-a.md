---
schema_version: 1
id: "iss-2612250406442929"
slug: "the-reflect-verb-that-writes-a"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "build of iss-2612232149566399 step 1"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/reflect.go"
remedy: "Pass each of the seven writers through the record writers guard with a row of its own in the table of the folders each verb writes, and leave embark its exemption from the agent rule."
---

Seven writers put records in place without passing the record writers guard:

- the reflect verb, which writes a retrospective under .abcd/development/retrospectives (internal/surface/cli/reflect.go);
- the launch receipts verb, which writes receipts under .abcd/work/reviews and moves them when it carries them forward (internal/surface/cli/launch_receipts_write.go, internal/surface/cli/launch_receipts.go);
- launch ship, whose ingest rewrites target_release in planned intents and moves a replaced release page into .abcd/development/releases (internal/core/release/ingest.go);
- embark from, which writes decision records, issues, intents, specs and retrospectives into a target repository (internal/core/lifeboat/embark.go);
- docs fidelity with --apply or --autonomous, which rewrites brief chapters and .abcd/work/brief-review-flags.json (internal/core/docfidelity/apply.go);
- identity init, which writes the identity block into .abcd/development/IDENTITY.md unless another file is named (internal/core/positioning/init.go);
- setup, where accepting the drain rule puts an accepted decision record in .abcd/development/decisions/adrs/ (internal/core/ahoy/drain_rule.go).

Where git ignores .abcd/ they write in a linked worktree a record no commit can carry back, and none of them is held to the rules of a main checkout. Embark is exempt from the agent rule by decision (dcn-2612111810228277), which does not speak to ignored records. commands/build.md, commands/drain.md, commands/embark.md, commands/launch.md and the embark brief page speak of every record writer, or every other one, as refusing an agent's session in a main checkout, which the writers here other than embark make untrue.

The list was drawn from the verbs that write under .abcd/development and .abcd/work. Verbs that write configuration, generated files, memory notes or local state are not counted.
