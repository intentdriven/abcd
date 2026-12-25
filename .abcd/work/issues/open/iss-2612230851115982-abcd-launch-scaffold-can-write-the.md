---
schema_version: 1
id: "iss-2612230851115982"
slug: "abcd-launch-scaffold-can-write-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/scaffold/scaffold.go"
remedy: "Ask the forge for the default branch first, as site setup does. Where neither the forge nor origin/HEAD answers, keep the checked-out branch but say in the report that it is a guess, and how to set origin/HEAD (git remote set-head origin --auto). Test: scaffold on a feature branch with no origin/HEAD and no forge answer reports the guess; with a forge answer it writes that branch."
---

abcd launch scaffold can write the checked-out feature branch into the release workflows as the default branch. deriveBranch in scaffold.go reads origin/HEAD and, when that is absent, takes the checked-out branch, without asking the forge. The value becomes the push trigger of auto-release.yml and the identity checked in release.yml. After the merge to the real default branch, no release would start and nothing would say why. The report names the branch but does not mark it as a guess. This was found by reading; no test was run. It is uncommon: clone sets origin/HEAD, and newer git sets it on a fetch. Related: iss-2609260927214634 fixed the same derivation for site setup only.

Added 24 December 2026: two more ways in, read, not tried. After a rename on the forge an old clone's `origin/HEAD` keeps the old name, so the forge's answer must win, and without one the report must call the name unconfirmed. With git's reftable format `.git/HEAD` always reads `refs/heads/.invalid`, which becomes the branch: ask `git symbolic-ref`. Test both.

## Note, 25 December 2026

Neither of two cases has been tried: a checkout owned by another account, and any of these routes against a real forge (reported by the builder). The repair is on main (4022db8003). Still owed after the repair: a test with a git stand-in that refuses the checkout as another account's, and one run against a throwaway repository on a forge, made by the person or with their yes, its result noted here.
