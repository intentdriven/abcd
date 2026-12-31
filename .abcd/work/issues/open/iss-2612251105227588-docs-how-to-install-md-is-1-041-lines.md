---
schema_version: 1
id: "iss-2612251105227588"
slug: "docs-how-to-install-md-is-1-041-lines"
severity: "minor"
category: "documentation"
source: "user-observation"
found_during: "record review of 2026-12-25"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/how-to/install.md"
remedy: "Give each of the three (status line, README parts, live brief sessions) its own page and leave a link at the old spot. Nothing about consent or uninstalling may be lost, and no host tool may be named. Then look at the open issues that point into this page by line number (all of them point above line 373 today) and correct any whose lines shift."
reported_in: ["https://github.com/intentdriven/abcd/issues/2142"]
---

`docs/how-to/install.md` is 1,041 lines long. Three subjects of their own sit inside the install page: the status line (373-494), the README parts abcd keeps current (813-961) and live brief sessions (962-1017). iss-216 asks for a getting-started page, which is a different page. Reported in https://github.com/intentdriven/abcd/issues/2142. Please credit whoever reported this in the same change that fixes it.

iss-2612301623399757 holds the whole of the page's length and clarity; this record is its narrower case, so the change that ships that one resolves this one too.
