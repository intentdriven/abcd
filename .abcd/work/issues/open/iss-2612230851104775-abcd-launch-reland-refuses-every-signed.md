---
schema_version: 1
id: "iss-2612230851104775"
slug: "abcd-launch-reland-refuses-every-signed"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/scaffold/templates/dependency-reauthor.sh.tmpl"
remedy: "Use git show --no-show-signature at both calls in the script template, which also covers a hand run and CI. Test: with a signed head commit and log.showSignature=true, the check answers in bound."
---

abcd launch reland refuses every signed dependency bot bump for a person who has log.showSignature turned on, and the message blames the pull request. runScript in internal/core/launch/reland/bound.go runs the re-author script in the person's checkout without overriding that setting. The script reads the commit's author with git show, and the signature check lines then come ahead of the name. The comparison with the bot's name fails and the script reports the pull request as outside its bound. This was read from the code and from git's documented behaviour; no test was run. It needs that uncommon setting and a signed commit.
