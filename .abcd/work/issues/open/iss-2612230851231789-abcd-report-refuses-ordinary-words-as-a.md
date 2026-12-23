---
schema_version: 1
id: "iss-2612230851231789"
slug: "abcd-report-refuses-ordinary-words-as-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/report/report.go"
remedy: "Match file: only where a path follows it, as file:/, file:~/, file:../ or a drive letter such as file:C:\\, so that file URLs and these forms are still refused and words are not. A word boundary alone is not enough: 'config file: not read' would still be refused. Test: a title with 'Makefile:', one with 'config file: not read' and the pointer Makefile:42 are accepted, and file:///x and file:C:\\x are still refused."
---

abcd report refuses ordinary words as a filesystem location: any field holding Dockerfile:, Makefile:, profile: or the word file before a colon is rejected and nothing is filed. The pattern pathRe in report.go matches file: with no boundary before it and nothing required after it, so it matches the end of any word ending in file followed by a colon. This applies to the title, surface, remedy and every evidence pointer, including one such as Makefile:42. The message says the field names a path on a machine, although it names none. This was found by reading the pattern; a copy of it run on sample strings agreed. It happens whenever such a word is followed by a colon.
