---
schema_version: 1
id: "iss-2612140939200804"
slug: "make-preflight-passed-drivestop-1213-on"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "run preflight's go test stages with git told to use configured identity only (GIT_CONFIG_COUNT with user.useConfigOnly=true and no global config), so a fixture that commits without setting an identity fails locally as it does on CI"
---

make preflight passed drivestop-1213 on macOS while CI's ubuntu suite failed three drive tests, because a fixture clone committed with no author identity: git on macOS makes one up from the account and host name, a Linux runner refuses, so the local gate cannot see a test that relies on an ambient git identity
