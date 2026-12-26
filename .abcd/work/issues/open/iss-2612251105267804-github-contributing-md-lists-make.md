---
schema_version: 1
id: "iss-2612251105267804"
slug: "github-contributing-md-lists-make"
severity: "minor"
category: "documentation"
source: "user-observation"
found_during: "record review of 2026-12-25"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/CONTRIBUTING.md"
remedy: "Have .github/CONTRIBUTING.md state if a contributor from outside needs a complete `make preflight` run ahead of a pull request, and explain the purpose of `make precheck`."
reported_in: ["https://github.com/intentdriven/abcd/issues/2142"]
---

`.github/CONTRIBUTING.md` describes the hosted checks and the merge queue's tests (lines 24-35) and lists `make preflight` under its local gates. It leaves open if someone from outside the project has to get a complete preflight through before they raise a pull request, and `make precheck` goes unmentioned. iss-2612181337523001 is a neighbour on pull requests from first-time authors. Reported in https://github.com/intentdriven/abcd/issues/2142. Please credit whoever reported this in the same change that fixes it.
