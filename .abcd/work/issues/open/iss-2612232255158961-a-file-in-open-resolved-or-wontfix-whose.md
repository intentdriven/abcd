---
schema_version: 1
id: "iss-2612232255158961"
slug: "a-file-in-open-resolved-or-wontfix-whose"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/issuerecord/read.go"
remedy: "When a Markdown file in a status folder has no record name but its frontmatter carries an issue id, count it as skipped, with the layer `filename` and the name it should have. A README or a plain note stays silent. Test with a renamed record, a README and a note without frontmatter."
---

A file in `open/`, `resolved/` or `wontfix/` whose name does not begin with `iss-` and a digit is taken for a stray note and passed over (`internal/core/issuerecord/read.go`, `judgeName`). That is intended for a README. But a record somebody renamed to `umlauts.md`, or to `iss-umlauts.md`, still carries its id in the frontmatter, and it is passed over too: `abcd capture` counts one open issue fewer, `abcd capture list --skipped` says `no record skipped`, and `abcd lint` finds nothing. All of this was seen. It is rare, git shows the rename in the diff, and giving the file its old name back repairs it. The present rule dates from v0.11.1.
