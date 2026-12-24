---
schema_version: 1
id: "iss-2612232247281357"
slug: "docs-explanation-process-md-begins-with"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/explanation/process.md"
remedy: "In `process.md` and as the first step of the relay guide, say: the brief is the folder `.abcd/development/brief/`; begin with one Markdown file holding a title and a few lines; commit it and bring it to the default branch. Say that this needs a repository in which git does not ignore `.abcd/`. Name the brief in the `README.md` that set-up writes into `.abcd/development/`. Words only."
---

`docs/explanation/process.md` begins with `It starts with the brief`, but neither it, the README nor the guides under `docs/` say that the brief is the folder `.abcd/development/brief/`, or that one Markdown file there is enough for a live session. The set-up creates no such folder and does not mention it. `docs/how-to/run-a-brief-session-relay.md` takes a team through a GitHub App and a relay without naming a brief as a condition. The session page looks for it on the default branch only when the host opens a session (`loadBrief` in `internal/surface/session/web/session.js`), and then says that the repository has no brief there. That sentence names the folder, so there is a way on. The relay guide is in releases since v0.16.0. Read in the pages and the code; a live session was not run.
