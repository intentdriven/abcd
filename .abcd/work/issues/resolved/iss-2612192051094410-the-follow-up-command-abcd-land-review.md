---
schema_version: 1
id: "iss-2612192051094410"
slug: "the-follow-up-command-abcd-land-review"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "gemrev-1218 round-4 review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Print the path unredacted inside the quotes, or print ~ outside the quotes followed by the quoted rest, and test it with a return under a home-like folder."
resolution: "the next command of abcd land review leaves the ~/ of a return under the home folder outside the quotes, so the pasted line runs"
impact: fix
resolved_by:
  commit: "176e22dd70"
---

The follow-up command abcd land review prints (gemrev-1218) passes the return's path through fsutil.RedactHome and then single-quotes it, so a default return under the home folder is printed as a quoted path starting with ~, which neither the shell nor ReadGuarded expands; pasting the printed line exits 2 with cannot be read. The failure is loud and records no wrong receipt; the test uses only a /tmp path.
