---
schema_version: 1
id: "iss-2701020456116003"
slug: "use-write-offers-a-denylisted-model"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "review of the provider setup"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/oracle/connect.go"
remedy: "Have the writers pass the denylist in force where they run to the refusal, as the provider setup does."
---

A use or limit write can be refused with a hand edit the checkout's denylist rejects. The write reads the machine's file alone, so its refusal of a route to an unlisted model offers to list the model without knowing what the checkout the command ran in refuses. It needs a file already left in that state by hand and a checkout whose own route hides it. Removing or repointing the route, offered beside it, works.
