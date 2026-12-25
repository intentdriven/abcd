---
schema_version: 1
id: "iss-2612162322554242"
slug: "with-abcd-s-own-dependency-re-author"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "depbot-1216 build, 16 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal"
remedy: "Add a pin-sync check that compares the scaffolded template's action pins with the workflows this repository runs and fails when they differ, naming the pins to move, so a dependabot bump here is followed by a template bump in the same change."
refines: [iss-209]
related_intents: [itd-2612241036548918]
---

With abcd's own dependency re-author route retired, nothing moves the action pins in the re-author template abcd scaffolds into managed repositories when dependabot bumps those actions here, so the template's pins now drift until someone moves them by hand.
