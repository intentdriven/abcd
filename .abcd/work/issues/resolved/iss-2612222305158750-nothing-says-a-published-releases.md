---
schema_version: 1
id: "iss-2612222305158750"
slug: "nothing-says-a-published-releases"
severity: "major"
category: "process"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/status_notes.go"
remedy: "In a repository whose version-location contract declares publishes_plugin_archive, have abcd status and the prompt's STATUS block compare, from what is already fetched, the newest release tag on the default branch with the release the plugin catalogue there names, and while the tag is later say so in one line in every session, naming both releases and abcd launch pin; say nothing where no plugin archive is published, the catalogue is current, or it names no release; tests draw the behind, current and undeclared cases."
resolution: "abcd status and the prompt STATUS block now say, in every session, when the newest release the default branch dates and a tag names is later than the release the plugin catalogue there names, with the command that moves it; the missed v0.19.1 pin lands as a change of its own."
impact: additive
resolved_by:
  commit: "350c96100c96"
---

Nothing says that a published release's plugin catalogue pin is still owed. Moving .claude-plugin/marketplace.json to a new release is a step of its own after the cut (abcd launch pin, then a pull request), and the only thing that names it is the cut's own next steps. v0.19.1 was tagged at 08:02Z on 17 Dec 2026 and its pin was never run: the cutting account had lost its forge sign-in an hour earlier, and the cut was called done at the tag. For five days every plugin copy stayed on v0.19.0. On a machine whose abcd was already v0.19.1, abcd update held the plugin copy there, correctly; v0.19.0 knows no hold, so a machine on 0.19.0 was not held. Meanwhile no session, status block or gate in the repository said that a step was missing. A person found it by running abcd update. The state is readable offline in any checkout that has fetched: the newest release tag on the default branch is later than the release the catalogue on that branch names.
