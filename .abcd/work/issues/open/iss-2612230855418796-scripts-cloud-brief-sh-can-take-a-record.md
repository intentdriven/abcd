---
schema_version: 1
id: "iss-2612230855418796"
slug: "scripts-cloud-brief-sh-can-take-a-record"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/cloud/default-branch.sh"
remedy: "In default-branch.sh ask the remote first (git ls-remote --symref origin HEAD), as abcd land does, and use the local ref only when the remote does not answer. When the two names differ, use the remote's and say so on stderr. Once a release holds the fix, set the advisory's patched version to it. Test: with the remote's default branch moved off the branch that holds the record, brief.sh refuses with it is not public yet and names the current default branch."
---

scripts/cloud/brief.sh can take a record as public that is not on the repository's current default branch. default-branch.sh uses the checkout's own origin/HEAD whenever it is set and asks the remote only when it is not, and a plain git fetch does not move that ref. After the default branch has been changed on the forge, the check reads the old branch, and send.sh hands the same old name to the launch. It needs a default branch changed after the clone, so it is uncommon. Found by reading the code. The published advisory GHSA-x7r6-mgrq-j7gm holds a reproduction, and no release holds a fix. Related: iss-2610161831078335 fixed the same cause in abcd land.

The fault would not exist without abcd: the script, and its check that a record is public, are abcd's own.

Added 24 December 2026, from a comparison of all the open records with each other: `scripts/cloud/hand-back.sh` calls `default-branch.sh` twice and throws its error output away. The new line that the two names differ would not be seen there. Let those two calls show it, and test that the line appears.
