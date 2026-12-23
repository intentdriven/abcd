---
schema_version: 1
id: "iss-2612230245046822"
slug: "when-a-person-s-opencode-settings-deny-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/opencode_grant.go"
remedy: "In grants, first advise giving the role to another runner. Then name the folder with the home folder shortened, as granted does, say whether it holds the brief or the receipt, and say that it changes with each run, so that allowing this one folder will not help the next run. Change the refusal in granted, a few lines on, in the same way: it still gives the old advice first. Do not print a rule to paste, and do not suggest a wider one: it would open the files of other runs too. Test: the refusal for a denied folder names it."
---

When a person's opencode settings deny a folder outside the project that abcd needs, abcd refuses the run and tells them to allow that folder there, but does not say which folder. It is the run's own folder, so it is also a different one each time. The second refusal of this kind, a few lines on in core/runner/opencode_grant.go, does name the folder. Only opencode 1 gets this far (iss-2612230146311881).
