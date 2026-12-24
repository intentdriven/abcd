---
schema_version: 1
id: "iss-2612231914219939"
slug: "a-person-running-abcd-build-or-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reviewsheet/findings.go"
remedy: "1. In the cap's three holding tests (nested item, bullet after the section, hidden bullet), treat an item opening with `**` or a backtick, whose marked text ends in `:<number>`, as a finding, whatever its characters; the hand-back says abcd does not read a character in the name. 2. Keep leading underscores, unless underscores also close the location (`__a.go:1__`). Tests, failing first: a bracketed [critical] bullet nested under a minor one, or after that heading, holds; `_layouts/default.html:12` keeps its underscore; with `_data/nav.yml` and `data/nav.yml` both present, a finding in the first is filed there. A later step of its own records those other names: widening the reader alone makes the loop refuse its saved state."
---

A person running `abcd build` or `abcd drain` can lose a review finding, even a critical one, as the lane lands, or get a finished lane handed back with an untrue reason. `ReadFindings` strips a path's leading underscore (`_layouts/default.html` becomes `layouts/default.html`) and does not read a path with brackets, a space, a dollar sign or an umlaut. At the fix-round cap, beside a readable minor finding, such a finding is filed nowhere when indented under another, or after a heading that ended the section, against dcn-2612021257543635. Where both `_x/a` and `x/a` exist, the issue names the wrong file. First releases: v0.17.0 (reading), v0.18.1 (cap). The patterns, copied, were run; the loop was only read. No case is known.

Added 24 December 2026, from a comparison of all the open records with each other: iss-2612231933540788 refuses a passing review that lists a serious finding, and reads it with ReadFindings, which misses these paths too. Put the wider match of step 1 in one function beside ReadFindings, so that check can use it as well. Leave ReadFindings itself as it is. Test: a SHIP return with a [critical] bullet on a bracketed path is refused.
