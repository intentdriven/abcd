---
schema_version: 1
id: "iss-2612231711395455"
slug: "a-person-who-compares-models-with-abcd"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/review.go"
remedy: "Hand a try to a reviewer only when every changed file outside `.abcd` and `.git` can be shown. Set any other try apart as not reviewed, with the reason, before the two error checks in `reviewRequests` (`handback.go`) and in `seed.go`; the screen and the report already print that list. This also ends the refusal of a whole task's reviews in `abcd lab matrix review` where one copy changed source files alone. Correct the sentence in the request, and name the kinds of file in `commands/experiment.md` and `commands/lab.md`. Files that git ignores must not count. Letting a reviewer read source in every language is a later step with a decision of its own. Test, seen failing first: a copy that changes `app.py` and `README.md` stands under not reviewed; one that changes a Go file and a record is still reviewed."
---

A person who compares models with `abcd experiment` or `abcd lab matrix` in a project that is not written in Go pays for reviews that never saw the code, and is told that no defect was found. The reviewer of a try gets only the changed files that the cold readings' table admits: Go, Markdown, JSON, YAML, TOML, `go.mod`, `go.sum` and Makefile, each up to 1 MiB (`assembleReview` in `internal/core/matrix/review.go`). The request says that it holds each file the change touches. If a README or `package.json` changed beside the code, the try counts as reviewed, and the last screen shows it under `no defect found in`. The files left out stand only in a manifest that nothing reads. dcn-2611210126063796 chose to leave them out, not to stay silent about it. The pass counts and the ranking are right. In `abcd lab matrix` since v0.17.1; `abcd experiment` is in no release yet. Read in the code; no test was run.
