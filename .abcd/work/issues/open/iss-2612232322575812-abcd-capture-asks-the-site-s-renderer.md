---
schema_version: 1
id: "iss-2612232322575812"
slug: "abcd-capture-asks-the-site-s-renderer"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/intent/create.go"
remedy: "Let `abcd intent` refuse what the renderer refuses, with the words `capture` uses. The site package imports the intent package, so register the check from the command line's start-up, as is done for the record lint. Let `abcd lint` offer `abcd lint site --project` where the settings are a project site's. Let `abcd lint site` say when the pages it reads are older than the record. Test: such an intent is refused and nothing is written; the offered command runs and names the fault."
---

`abcd capture` asks the site's renderer about a text before it writes the issue. `abcd intent` does not (`internal/core/intent/create.go`). A web project writes such text in ordinary sentences: `abcd intent "The form has an <input> for the customer name"` creates the draft, while `capture` refuses the same words and says how to write them. After that `abcd site build --project` stops with `unsupported markdown construct` and names the file and line. `abcd lint` shows one error under `Site` and says `Run abcd lint site`. That command refuses and asks for `--project`. With `--project` it reads the pages built earlier and says `every gate passes`, although a new build fails. `abcd lint --json` does carry the reason. Seen in two small projects. The two commands differ since v0.16.0. A site without `--project` is not stopped unless the project declares its record stores.
