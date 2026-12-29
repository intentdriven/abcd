---
schema_version: 1
id: "iss-2612251139352344"
slug: "the-text-abcd-embargo-drafts-for-closing"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "friction round 21 of 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/embargo/closing.go"
remedy: "Say in the --reason help, in commands/embargo.md and in the triage dry run that the reason is sent to the reporter as part of the closing text. At intake, keep with the advisory the forge login of the account that opened it, and leave the thanks out of a draft where that is the account gh is signed in as. Tests: the dry run's sentence; a draft for an own advisory without the thanks, and one for another account with it."
---

The text abcd embargo drafts for closing an advisory has two faults. For the not-a-vulnerability and public-track verdicts it carries the --reason text word for word, and neither the flag's help nor the dry run says that the reporter will read it, so a reason written for the private record ends up in the text. And every draft opens by thanking the reporter for a private report, also where the advisory was opened by the project itself.
