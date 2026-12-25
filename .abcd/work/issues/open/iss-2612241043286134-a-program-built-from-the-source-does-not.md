---
schema_version: 1
id: "iss-2612241043286134"
slug: "a-program-built-from-the-source-does-not"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, tenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/abcd.sh"
remedy: "Have the script write the commit into the program at link time and show it in `--version`, marked when the tree had changes if that can be told at a cost worth paying; the script avoids `git status` on every call, and a commit in the program means a relink after each commit, so measure both. Test, failing first: a build of a stand-in checkout names its commit in `--version`."
---

A program built from the source does not say which commit it is. `scripts/abcd.sh` builds with `-buildvcs=false` on purpose, and go stamps no commit in a linked worktree either, so `abcd --version` of such a build says `abcd dev`, vintage unknown. On 24 December 2026 answers of a kept build were written down as those of v0.19.1, although it was built from a newer commit. Asking both published programs again took 325 seconds (measured) and finding it out about 20 minutes (estimate); no answer differed. Only those who build abcd from its source meet this.
