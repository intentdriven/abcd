---
schema_version: 1
id: "iss-2612231709122916"
slug: "a-session-that-resumes-after-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/render.go"
remedy: "End a cut list with, for example, `3 open and 302 closed items left out; abcd checklist --state working and --state waiting list the open ones, --list all`, so that a session need not read hundreds of ids to find three. Count the new line's bytes in `size`, or the text can pass its budget. Correct the other texts to name `--list` for ids and `show <id>` or `--json` for every field, and fix iss-2612230003549735 in the same change. Only wording changes. Test, seen failing first: a list over budget with an open item cut gives both counts, the named commands print every id left out, and the text stays within budget."
---

A session that resumes after a compaction can miss open work, because a cut checklist in its session-start text ends by saying that `abcd checklist` shows all items. The bare command gives counts by state and at most three ids, then points to `--list`. `omission` and `renderIntro` (internal/core/checklist/render.go) still promise what it stopped doing, and the one count of items left out joins open and closed ones, so nothing says that open work was cut. The help of `abcd checklist show` and the refusal for an unknown id make the same untrue promise. `hook_checklist.go:137` has the same kind of fault: it says that the bare command tells why the list could not be read. `--json` is complete. One such cut was seen on 23 December 2026; the rest was read in the code, and no test was run.
