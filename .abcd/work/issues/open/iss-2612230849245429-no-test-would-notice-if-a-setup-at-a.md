---
schema_version: 1
id: "iss-2612230849245429"
slug: "no-test-would-notice-if-a-setup-at-a"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/credential/saved_test.go"
remedy: "In the same test, write a keychain item for that name into the fake keychain before the assertion. Test: the assertion then fails when Saved also looks in the keychain for a name held in the abcd home."
---

No test would notice if a setup at a terminal began to offer a leftover keychain item for a credential name that the abcd home already holds. The behaviour is correct today: credential.Saved in internal/core/credential/store.go answers nothing for such a name. TestSavedFindsTheKeychainItemALeftoverSetupHolds stores a value in the abcd home and expects Saved to find none, but puts no keychain item under that name. A lookup that ignored where the name is held would also find nothing, so the assertion cannot fail. The connect tests replace Saved with a stand-in. A saved value is only offered, and is used only if the person picks it. This was found by reading.
