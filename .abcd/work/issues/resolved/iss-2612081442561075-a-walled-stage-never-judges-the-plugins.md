---
schema_version: 1
id: "iss-2612081442561075"
slug: "a-walled-stage-never-judges-the-plugins"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "security review of the account-synced plugins fix, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/claude.go"
remedy: "Judge the plugins named in each walled stage's start-up report as the proof does, and fail the stage closed on one that is not the harness's own, naming an account-synced one as such"
resolution: "Each walled stage now judges the plugins its own start-up report names through the same check the proof uses, however the launch ended, and fails as refused on one that is not the harness's own, naming an account-synced one as synced from the account; the launch also refuses to start when the login names more than 256 synced plugins, past what its settings turn off by name"
impact: fix
---

A walled stage never judges the plugins its own launch reports loading: the plugins check runs only in the drive's live proof and the session proof, and a stage's output is read for its model and version alone, so a plugin synced into the drive login from the account after the proof could load into a stage and shape its work unjudged, bypassing the plugins wall
