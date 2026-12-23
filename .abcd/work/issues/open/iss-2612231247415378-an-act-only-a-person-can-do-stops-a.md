---
schema_version: 1
id: "iss-2612231247415378"
slug: "an-act-only-a-person-can-do-stops-a"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/02-constraints/03-invariants.md"
remedy: "List every act only a person can do in one place, and give each a way in the dashboard (itd-2610032150577708, with acting from the page, itd-2610040740122709)."
---

An act that only a person can do, at a terminal or by a yes of their own, stops a project whose people never use a terminal: the technical facilitator is on auto and the only person is a product thinker. Known cases: a change of .abcd/config.json, which is left to a person by a rule that agents follow, not by a refusal of every agent (dcn-2612231246173990); the ruling on a serious security finding past a release (brief invariant 34, not yet enforced by the binary, since it binds as itd-2612111051111897 is built); the yes that closes an embargoed advisory, which commands/embargo.md asks of the person in the session; and marking a decision reviewed (abcd decide --reviewed), which is typed at a terminal. On 23 December 2026 a person typed three commands of their own for one agreed settings change. In the planned dashboard (itd-2610032150577708) reviewing a decision is not done from the page, and the draft that adds acting from it (itd-2610040740122709) covers rewriting the brief and approving intents, none of these acts. Graded minor: the rule on the settings file is decided, and that decision names when it is looked at again.
