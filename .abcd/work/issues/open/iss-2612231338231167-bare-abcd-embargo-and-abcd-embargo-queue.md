---
schema_version: 1
id: "iss-2612231338231167"
slug: "bare-abcd-embargo-and-abcd-embargo-queue"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/embargo/status.go"
remedy: "In `Status`, where the repository declares the plugin archive and the catalogue on the default branch, as last fetched, names an older release, list the advisory as waiting, not ready, because the queue and an agent on auto act on ready. Reason: v1.1.0 holds the fix, but plugin updates still give v1.0.0; run `abcd launch pin --tag v1.1.0` and land it. An unreadable catalogue also waits, with that reason. Head that list 'Waiting'. `abcd embargo publish --release` stays as it is. Record a decision that refines dcn-2612161202217130 in the same change, because publishing on auto then waits for the catalogue too. Build it together with the board line iss-2612231338048718, sharing its catalogue reader. Until then: land `abcd launch pin`, check the catalogue on origin's default branch, then publish. Test: a fix first in published v1.1.0, the default branch's catalogue at v1.0.0, is waiting."
---

Bare `abcd embargo` and `abcd embargo queue` call an advisory ready to publish as soon as a published release holds its fix, although plugin updates may still give the release before. With v1.1.0 published and `.claude-plugin/marketplace.json` still naming v1.0.0, the host's plugin update installs v1.0.0, and, for abcd's own releases, a current `abcd update` holds v1.1.0 back. `Status` (`internal/core/embargo/status.go`) asks `firstReleaseHoldingAll` and never reads the catalogue. Yet the bare command's Run line is the publish command, the queue keeps a publish step for the person, and on auto the facilitator publishes by itself once a release with the fix is out (dcn-2612161202217130). It concerns only a repository that declares `publishes_plugin_archive`, between a release and the landed `abcd launch pin`. Related: iss-2612231338048718, iss-2611221400190610. Older than the commits of 7 to 20 December 2026; out since v0.18.2. Read in the code; no test was run.

Added 24 December 2026: Split the catalogue read out of `readPinOwed` (`internal/core/claim/pinowed.go`) and use that. `readPinOwed` itself answers nothing both for a current and for an unreadable catalogue. Compare the release the catalogue names with the first release that holds the fix, so that a newer release still without its pin does not hold this advisory.
