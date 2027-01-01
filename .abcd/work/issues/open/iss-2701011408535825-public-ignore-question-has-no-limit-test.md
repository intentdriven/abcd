---
schema_version: 1
id: "iss-2701011408535825"
slug: "public-ignore-question-has-no-limit-test"
severity: "nitpick"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/setup_questions_limits_test.go"
remedy: "Build the tallest form for both visibilities, the public one with a tracked record, and hold each to the limits; see it fail with the public opening lengthened."
---

The test that holds the tallest form of the question about the /.abcd/ line to the limits of the window builds the private form only (internal/core/ahoy/setup_questions_limits_test.go:246-265). The public form opens with a longer sentence (ignoreLineQuestion in ignore_line.go), so it could pass the row limit unseen and be cut off in front of the person.
