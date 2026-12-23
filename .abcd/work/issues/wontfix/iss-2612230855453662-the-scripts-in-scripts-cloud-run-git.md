---
schema_version: 1
id: "iss-2612230855453662"
slug: "the-scripts-in-scripts-cloud-run-git"
severity: "major"
category: "security"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/cloud/brief.sh"
remedy: "Pinning these settings is ruled out, since a security fix does not change how a repository reaches its remote. Within that rule the scripts can say so when such a setting is present, before their first git call that reaches the remote. If the person rules that it is not a fault of abcd and wants no notice, close it because the same settings run without abcd, and withdraw the advisory or say on its page that no change will come."
decision_needed: "Is GHSA-6qfc-4w8q-9mrr a fault of abcd? The reviewers of December say no, because the person's own git fetch runs the same program. If it is not, should the scripts still give a notice before the finding is closed? Closing it, lowering it and changing the advisory are the person's acts."
wontfix_reason: "Not a fault of abcd: the same git settings run on the person's own fetch or push with no abcd involved."
---

The scripts in scripts/cloud run git fetch, git ls-remote and git push with whatever transport settings the checkout's own git configuration names, so a program named there runs when a script does. Someone who can already write that configuration is needed. The published advisory GHSA-6qfc-4w8q-9mrr describes it, and no release holds a change. It is the same cause as iss-2610111600044238, which was closed for two reasons: the settings run without abcd too, and abcd's run tripwire stops that probe when they change during a run. Only the first reason holds here, because nothing watches the scripts in scripts/cloud. A notice when such a setting is present would change nothing about how the repository works, so it is what abcd could still add.

The forge rates the advisory high, which makes this record major. Both reviewers of December found that it is not abcd's vulnerability: the same settings run on the person's own git fetch or push in that checkout with no abcd involved, and pinning them in these scripts alone would remove nothing an attacker can do. It stays open because only the person may close it (invariant 34). Until then the advisory's page goes on showing a finding with no fixed version.

## Grounds

- declined: Not a fault of abcd: the same git settings run on the person's own fetch or push with no abcd involved.
