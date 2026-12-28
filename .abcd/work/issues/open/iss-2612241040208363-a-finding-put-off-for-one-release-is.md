---
schema_version: 1
id: "iss-2612241040208363"
slug: "a-finding-put-off-for-one-release-is"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "retrospective of 24 December 2026 on dangerous events"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/findings.go"
remedy: "Give a finding a field that says what it can do, `can_harm`: `outside-files` (destroy files outside its own folder), `computer` (stop the computer), `work` (lose somebody's work) or `none`, written by `abcd capture` and held by record-lint. An open finding with one of the first three holds the cut again when its reason names an older release than the newest, whether it is new or old, and such a reason is renewed only by a decision record that names the finding, not by one line. Every other finding stays the standing backlog as today, since a gate that blocked on the whole backlog would be switched off. Invariant 34 and adr-2612111049468239 keep the putting off of a critical, and of a major in category `security`, for the person (not built yet: itd-2612111051111897), so for such a finding the refusal must not lead a session to write the reason. Set the field on the open major findings in the same change, since a finding without it passes as today. Record-lint refuses a new `major` or `critical` that lacks the field, with a test for it, failing first. AGENTS.md and both command pages say what is true for each kind. Tests, failing first: a major with such a field, put off past the last release but one, refuses the cut; the same naming the newest release passes; one without the field passes as today."
deferred_after: v0.19.2
deferral_reason: "Put off for v0.19.3 under dcn-2612271228313835. This deferral is exposed to the very fault recorded here: after v0.19.3 the release check will not ask about this finding or the other five again by itself."
---

A finding put off for one release is never asked about again. The release cut's findings gate passes over every record that stood in the ledger at the newest release tag before it reads `deferred_after` (`GuardFindings` and `backlog` in `internal/core/changelog/findings.go`), so a reason given for one release counts for good. AGENTS.md, commands/launch.md, commands/capture.md and the code's own comment on the two deferral fields say that it lapses with the next release. Counted on the default branch on 24 December 2026: of 100 open major findings, 75 name a release before v0.19.1 and 25 name v0.19.1, and the next cut asks about none of them; among them is the test that can overwrite a person's git configuration (iss-2612232316506102). Two other records concern the same gate and not this fault: iss-2611050840341934 and iss-2612231314347261. Any project that cuts releases with abcd has the same.

## Deferral 2026-12-27

Deferred past v0.19.2: Put off for v0.19.3 under dcn-2612271228313835. This deferral is exposed to the very fault recorded here: after v0.19.3 the release check will not ask about this finding or the other five again by itself.
