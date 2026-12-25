---
schema_version: 1
id: "iss-2612232247277538"
slug: "docs-how-to-install-md-describes-what"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/how-to/install.md"
remedy: "Add one paragraph to that section: what `private` and `public` each keep out of git, that `public` leaves the records of a repository which already commits `.abcd/` in git, and which to choose when the records should be shared. Limit the sentence on `.abcd/docs-lint.json` to the cases where it is written. Words only. Write it together with iss-2612232149566399, which changes where an agent's records go in such a repository, so that it is written once."
---

`docs/how-to/install.md` describes what adopting a repository commits as if every repository were set to private. It calls `.abcd/development/` and `.abcd/work/` the shared tiers and says that a repository without `.abcd/docs-lint.json` gets one, so the documentation check runs from the start (lines 723 to 753). With `--visibility public`, in a repository that does not commit `.abcd/` yet, git is told to ignore the whole folder. Issues and decisions then reach no clone, the settings file is not written, and `abcd lint docs` stops with `config not found`. The guide names `--visibility public` once, as the setting behind the forge badges (line 833), and says nothing of this. The owner of an open-source project may well choose it because the project is public. The sentence on the settings file is in releases since v0.14.0. Seen in a throwaway repository.
