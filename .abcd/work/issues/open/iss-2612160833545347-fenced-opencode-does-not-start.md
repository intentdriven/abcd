---
schema_version: 1
id: "iss-2612160833545347"
slug: "fenced-opencode-does-not-start"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "In step 19, write a .gitignore beside the launch's opencode.json, give the launch a HOME of its own so ~/.opencode is never looked for, put the organisation's configuration file on the read list where it exists, its folder only if opencode does not start with the file alone, and both ai.opencode.managed.plist paths too, refuse the launch where one of them exists and cannot be read, and have the guide say what the launch can then read."
---

Three folders stop opencode 1.18.31 from starting under the spec's policy: the launch's configuration folder where it is read-only and holds no .gitignore, a ~/.opencode that is there and refused, which opencode's own installer leaves, and an organisation's configuration folder that is there and refused (/Library/Application Support/opencode on macOS, /etc/opencode on Linux; a stand-in folder was used). Whether opencode starts with the organisation's file alone readable was not tried.

An organisation's settings can also come as managed preferences, /Library/Managed Preferences/<account>/ai.opencode.managed.plist and then /Library/Managed Preferences/ai.opencode.managed.plist. By the program's own text it skips one that is missing or cannot be converted and says nothing, so a refused one would not stop opencode: it would start without the organisation's rules. That was read and not run.

What the launch can read there is more than a rule: every provider, key, gateway address and server the organisation wrote in it, and those apply inside the fence. Nothing is built yet.
