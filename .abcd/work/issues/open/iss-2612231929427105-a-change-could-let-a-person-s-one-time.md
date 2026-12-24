---
schema_version: 1
id: "iss-2612231929427105"
slug: "a-change-could-let-a-person-s-one-time"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/guard.go"
remedy: "In `guard_allow_test.go`, with the unprovable-delete stub and an allow recorded for the exact line, add two cases: an unattended call with a line on which the host asks a person, and a call whose working directory's rules add a blocker. Each is denied and the allow stays unused. Watch each fail with its line removed. Do not replace `allowable` with the joined decision's `AllowableOnce` as it stands: `guard.Strictest` keeps the session's decision on a tie, so it can answer yes where the working directory's block allows none."
---

A change could let a person's one-time allow (`abcd guard allow`) pass, in a session nobody attends, a line on which the host asks a person, leaving the call waiting for hours, with the tests still passing. In the hook, `allowable = false` after `guard.WithHostHeld` stops this. The finder took it out and the host-held, guard hook and allow tests passed. `TestHostHeldKeepsARegistryBlock` checks `AllowableOnce`, which the hook does not read after that join. By reading, a second line is untested in the same way: it keeps an allow from passing a block that only the working directory's rules add. The behaviour is right today and the first line is in v0.19.1. An allow lasts ten minutes, for one exact line.
