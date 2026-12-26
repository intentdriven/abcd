---
schema_version: 1
id: "iss-2612250858594013"
slug: "the-short-help-of-abcd-land"
severity: "minor"
category: "observation"
source: "impl-review"
found_during: "review of the checks-before-merge branch"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/verbhelp.go"
remedy: "Add a personFlagPhrases entry for abcd land --ignore-checks that says what it arms past and that it is the act of the person alone."
---

The short help of abcd land --ignore-checks does not say that the flag is the act of the person alone. The command help cuts the flag usage at its first semicolon, and internal/surface/cli/verbhelp.go holds a hand-written phrase in personFlagPhrases for abcd land --approve but none for --ignore-checks. The flag arrived with the change for iss-2612231314447367.
