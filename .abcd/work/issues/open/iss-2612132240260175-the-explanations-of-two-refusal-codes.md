---
schema_version: 1
id: "iss-2612132240260175"
slug: "the-explanations-of-two-refusal-codes"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/refusal"
remedy: "Reword both explanations so each says the class it covers (invalid-return: a --return-json that cannot be named or read; receipts-refused: any return or release state the writer refuses, the line naming which) rather than listing causes, and add a test that every raise site of each code falls inside its explanation's class; codes keep their names, since shipped codes are not renamed."
---

The explanations of two refusal codes added for abcd launch receipts write (internal/core/refusal/codes_launch.go, branch receipts-1213) read narrower than the cases that raise them: launch/receipts-refused reads as a closed list yet is also raised for a release workflow that arms no semantic gate, a manifest promptHash mismatch and too many commits after --read; and launch/invalid-return covers only how a return is named and read, while a return with invalid content (a floating judge, an unknown key, a bad disposition) carries launch/receipts-refused, which the name invites a reader to expect under invalid-return. The refusal line itself names the cause in each case.
