---
schema_version: 1
id: "iss-2612311104014984"
slug: "a-build-could-not-give-one-of-its-two"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "the v0.19.4 release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/connected_review.go"
remedy: "add the person's own oracle.connected_review setting, which gives one of a build's two reviews to a connected Vertex provider that abcd sends the change to itself"
resolution: "steps 1 to 7 of spc-2612281014127771: oracle.connected_review, with the build's step sending the review to a Vertex provider and holding it to the weekly figure"
impact: additive
---

A build could not give one of its two reviews to a connected model. In v0.19.3 a person could have a connected provider, a Gemini model on Vertex AI among them, review a branch by running abcd land review by hand, but no setting pointed a build's code or security review at one.
From v0.19.4 a person can point one of them at a Gemini model on Vertex AI. They connect the provider at a terminal with abcd ahoy connect <provider> --api vertex, which takes the key and asks what may be spent in a week. In their own ~/.abcd.noindex/config.json they then list the provider in oracle.bundled_context_providers and set oracle.connected_review: role (code or security), provider and model, with place (first or second) where the role runs two reviewers. A step of the build (abcd implement step) then sends that review itself and files the verdict.
Limits today. The provider must be a vertex one with a key, a weekly figure, a place on that list, and a model that it lists and abcd's price table prices; for another kind of provider the setting is not yet in use and the host reviews. The model takes one reviewer's place, and is sent the change and not the repository. Where each role runs one reviewer, a build refuses to start with the connected model on one role and Codex on the other. abcd drain --drive sends no connected review, and an automatic planning run starts as it would with no setting. The weekly figure holds a build's connected review and no other call: a hand-started abcd land review is held to no figure.
The intent itd-2612241131523235 stays planned and its spec spc-2612281014127771 stays open for step 8, a keyless model on the person's own computer.
