---
schema_version: 1
id: "iss-2701011407122985"
slug: "comment-misstates-the-earlier-timing"
severity: "nitpick"
category: "documentation"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrix_walk_test.go"
remedy: "Reword the comment to say that one of the three tests took the fastest of five, and give that test its floor of five if it is to keep it; a comment-only change needs no new test."
---

The comment on minPassRounds says that three rounds give each line the least of three runs, as before the lines were timed in turn (internal/core/guard/labmatrix_walk_test.go, lines 269 to 273). One of the tests it serves, TestManyUnquotedNameCdsReadTheLineOnce, took the fastest of five before that change. A builder who trusts the comment believes that no test lost rounds then.
