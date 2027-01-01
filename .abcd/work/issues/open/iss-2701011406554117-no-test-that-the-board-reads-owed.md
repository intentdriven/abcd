---
schema_version: 1
id: "iss-2701011406554117"
slug: "no-test-that-the-board-reads-owed"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/board_retrospectives_test.go"
remedy: "Add a test that runs bare abcd --json in a managed fixture holding a tagged release that shipped an intent and expects retrospectives_owed; see it fail with the assignment removed."
---

No test would fail if bare abcd stopped saying which retrospectives are owed. The board test fills the list by hand and checks only how it is drawn, while the call that fills it sits in the board command (internal/surface/cli/cli.go, boardRetrospectives). Losing that call would leave every test green and the owed retrospectives unsaid again.
