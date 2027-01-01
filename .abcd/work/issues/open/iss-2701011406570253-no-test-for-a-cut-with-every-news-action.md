---
schema_version: 1
id: "iss-2701011406570253"
slug: "no-test-for-a-cut-with-every-news-action"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/newsactions_test.go"
remedy: "Make the gap lookup in checkNewsActions replaceable by a test, cut with the check applying and no gaps, and expect the cut written; the test must fail when the early return for no gaps is removed."
---

No test cuts a release where the update-news check applies and every breaking change has its action. The tests hold the refusal, and a repository the check does not apply to (internal/core/release/newsactions_test.go), so a checkNewsActions that refused with no gap at all would pass them. Each release of abcd with a breaking change would then be stopped with nothing a person could add to get through.
