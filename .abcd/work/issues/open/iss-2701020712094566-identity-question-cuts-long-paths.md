---
schema_version: 1
id: "iss-2701020712094566"
slug: "identity-question-cuts-long-paths"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "setup repairs, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/identity_mentions.go"
remedy: "Have IdentityMentionsInFull give the whole list whenever a shown name was cut as well as when files were left out; a test with one long path expects it whole in the explanation."
---

Setup's identity question cuts long file paths where one to three tracked files name the identity file, and asking for the explanation does not give them whole. identityMentionsAsked in internal/core/ahoy/identity_mentions.go shortens each name to 60 characters, and IdentityMentionsInFull returns nothing unless there are more files than the question names. Read from the code, not run.
