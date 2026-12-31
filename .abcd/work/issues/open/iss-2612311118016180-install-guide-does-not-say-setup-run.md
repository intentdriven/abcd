---
schema_version: 1
id: "iss-2612311118016180"
slug: "install-guide-does-not-say-setup-run"
severity: "nitpick"
category: "inconsistency"
source: "impl-review"
found_during: "review of the ignore-line change, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/how-to/install.md:857"
remedy: "The sentence should say that it is a setup run that adds the line, as the two sentences on what each and every later setup run does already say for their parts of the same guide."
---

The install guide says that where git would not ignore the private folder of abcd, setup adds the one line that does, and does not say that the line comes with a setup run the reader starts. The same guide names the setup run where it says what a later run does.
