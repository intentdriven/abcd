---
schema_version: 1
id: "iss-2612231233349086"
slug: "abcd-embargo-says-0-advisories-held"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/embargo_summary.go"
remedy: "Have Status also return the advisories with no verdict, those with no severity (State.Pending) and those judged otherwise but not closed. Count them as held, in their own groups, each with abcd embargo --list beneath, the one command the summary may name, and list their ids there. Where there is no free place, say that this repository has no embargo store of its own. Update commands/embargo.md and brief 37; leave embargo queue reading Ready alone. Test, failing first: in internal/core/embargo and internal/surface/cli, a store holding one advisory with no verdict and one with no severity counts 2, not 0."
---

abcd embargo says 0 advisories held while private advisories wait in the store for a verdict, so a person or agent who looks later can leave a report unanswered. The summary (embargoSummary) adds up three lists, and Status fills them only with advisories judged a vulnerability and neither closed nor published. One with no verdict, one with no severity on GitHub, and one judged otherwise but not yet closed are counted nowhere, and --list and --json leave them out too. The command page states that narrower scope for the list, but the label speaks of all that is held. Nothing is published or lost, abcd embargo check still holds those waiting for a verdict, and intake names a new one as it brings it in. Separately, where other copies of the project have taken every place for its store, abcd says there is no embargo store on this machine; that line is older than the reviewed commits. The wrong count arrived within them: the old line named its three states one by one. In releases since v0.18.3. Read in the code, no test run.
