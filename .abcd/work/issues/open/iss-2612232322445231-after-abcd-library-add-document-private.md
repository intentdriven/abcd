---
schema_version: 1
id: "iss-2612232322445231"
slug: "after-abcd-library-add-document-private"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/surface/next.go"
remedy: "Give `abcd library add` its next step by the class of the source: `abcd library sync-banlist` for a private one, and for a public one a step that stays inside the corpus, such as `abcd library ledger`, or none with the reason. Let the text and the `--json` result take it from one place. Regenerate the explain facts, the command page and the reference. Test, seen to fail first: the `next_steps` of a private add names `sync-banlist` and no ingest, and text and JSON name the same command."
---

After `abcd library add <document> --private --json` the result's `next_steps` holds one command, `abcd library ingest <path-or-https-url>`, `to distil the source into cited memory pages`. Ingest writes into the project's `.abcd/memory/`, which may be committed. `commands/library.md` says the opposite: nothing moves a corpus document into the memory store, and after a private source comes `abcd library sync-banlist`. The command's own text output names `sync-banlist` too. `abcd explain library add`, the generated part of `commands/library.md` and `docs/reference/cli/commands/library.json` repeat the wrong step. The table in `internal/core/surface/next.go` has one entry for both classes of source. An agent that follows the machine's answer is sent against the page's rule. The printed line alone is refused, because it needs pages the agent writes first. That ingest does not ask whether a source is private is itd-2610141646467500 and not part of this issue. In releases since v0.18.0. Seen with an invented source.
