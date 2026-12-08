---
schema_version: 1
id: "iss-2612041639271356"
slug: "a-username-form-release-reservation"
severity: "minor"
category: "security"
source: "user-observation"
found_during: "embargo triage: moved to the public track"
origin: researcher-authored
production_mode: hand-written
remedy: "Take a username-form reservation's holder from the account of the forge token in use, never from the checkout's git user.email, and say so on the reserve page."
---

A username-form release reservation takes the checkout's git user.email as the holder's GitHub login, so an older username-form hold can name someone other than the account that made it.
