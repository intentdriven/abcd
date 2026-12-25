---
schema_version: 1
id: "iss-2612232324175960"
slug: "abcd-shortens-a-long-text-at-the-last"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/intent/create.go"
remedy: "In both places cut at a space only where that keeps at least half of the room, and otherwise inside the text between two whole characters. Keep the ellipsis in the lists and the heading without one, as its test pins it. Let `deriveTitle` also end a sentence at the full stop, exclamation mark and question mark of Japanese and Chinese. Test, seen failing first: a long Japanese sentence after `CSV` fills the heading and the list row; an English sentence is cut as today."
---

abcd shortens a long text at the last space that fits, however early that space is. Japanese and Chinese are written without spaces. `abcd intent` with `CSV` and then one long Japanese sentence creates a record whose heading is `# CSV`: `deriveTitle` in `internal/core/intent/create.go` (line 166) finds no sentence end it knows and cuts the first 60 characters at the only space. The sentence stays under `Press Release`, but the page of the intent says `CSV`, with no sign that text is missing. The lists have the same fault by another route (`fitWords` in `internal/surface/cli/summary/summary.go`, line 1030): `abcd decide --list`, `abcd capture list --open` and the page of an issue or a decision show `CSV…`. `abcd intent --title` avoids the first. Seen. By reading only: an English text with a long web address after one short word is cut the same way. The heading since v0.10.0, the lists since v0.18.2.
