---
schema_version: 1
id: "iss-2612231730099785"
slug: "a-person-with-the-abcd-plugin-who-wants"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/how-to/install.md"
remedy: "Words only, in the five places, giving the two ways the host documents: in a session, open `/plugin`, choose abcd on the Installed tab, then Update now; or in a terminal, `claude plugin update abcd@abcd-marketplace`. Then start a new session. Keep the constant's opening words, `take a plugin update in the host`, and change its copy in `staleusage_test.go`. In the same change, reword the refresh reason on the two pages; the refresh stays. Leave records of the past. Test, seen failing first: `installguide_test.go` asks both guides for the shell form and refuses `/plugin update abcd`, leading slash included."
---

A person with the abcd plugin who wants a newer release is told to type `/plugin update abcd` in a session. The host's documentation lists no such command there and says to run `update` in a shell; the help inside the installed host lists none either. The five places: `README.md`, `docs/how-to/install.md` (a line to copy), `docs/how-to/upgrade-to-v0.13.0.md`, `RemedyPluginUpdate` in internal/core/update/update.go (the plugin-root refusal's remedy) and the brief glossary's `version.md`. `TestInstallGuideDocumentsTheInstallAndUpdatePath` pins the words. Not known: what the host does when the line is typed. `commands/update.md` and `docs/how-to/install.md` also give a stale marketplace copy as the reason for abcd's refresh, which 13 December does not bear out: the default branch's catalogue still named v0.18.3 (iss-2612131157019899); iss-2612131308578377 gave the stale copy as the cause.
