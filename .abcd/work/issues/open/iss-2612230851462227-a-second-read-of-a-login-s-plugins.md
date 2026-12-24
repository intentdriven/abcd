---
schema_version: 1
id: "iss-2612230851462227"
slug: "a-second-read-of-a-login-s-plugins"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/synced_plugins_test.go"
remedy: "In the test, plant a set of other names below the cap before calling Settings, and keep the check past the cap after it. Test: only acct-read of the synced names is off, which fails if Settings prefers a fresh non-empty syncedPlugins(s.Profile.Dir)."
---

A session could start to build its settings from a second read of the login's plugins without any test failing. It works today; only the test is missing. TestASessionBuildsItsSettingsFromTheListItRead (synced_plugins_test.go) says the settings never come from a second read of the login, but it calls Session.Settings only before the login gains plugins. A plain second read does fail it. One that takes a fresh non-empty list, and otherwise falls back to the list the start read, would pass. Past the cap that fallback still turns the list off, so the gap is small. It was found by reading the code.
