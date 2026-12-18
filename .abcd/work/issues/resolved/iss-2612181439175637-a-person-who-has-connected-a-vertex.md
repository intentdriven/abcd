---
schema_version: 1
id: "iss-2612181439175637"
slug: "a-person-who-has-connected-a-vertex"
severity: "major"
category: "observation"
source: "manual-test"
found_during: "the person's Vertex priority, 18 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/oracle/dispatch.go"
remedy: "add abcd land review <provider>: it sends the branch's diff against the default branch, its commit messages and the touched files' contents, scanned and blanked first, in one call through the oracle seam (Dispatch/Call, so the key goes only to the block's fixed address in its header); it checks the answer names the head and a SHIP or FIX FIRST verdict, and writes a review return that land --record-review accepts, naming provider, model and tokens"
resolution: "abcd land review <provider> sends the branch's commits, diff and touched files, scanned and blanked first, in one call through the oracle seam, and writes a return that land --record-review accepts, naming provider, model and tokens"
impact: additive
resolved_by:
  commit: "69db37b8b8258b596cec93d75de310f0be2fd59b"
---

A person who has connected a Vertex account (or any provider block) cannot have that provider review a change: a landing's two review returns can only come from Claude agents, so every review spends Claude tokens. The person ruled on 18 Dec that Gemini on Vertex should review now, as a one-shot reviewer, ahead of the opencode route (itd-2612161413391767), so that builds on Sonnet can be reviewed by Opus and Gemini.
