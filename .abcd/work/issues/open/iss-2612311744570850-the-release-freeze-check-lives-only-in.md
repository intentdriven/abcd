---
schema_version: 1
id: "iss-2612311744570850"
slug: "the-release-freeze-check-lives-only-in"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ship.go"
remedy: "Have release.Ingest judge the freeze itself and take the refreeze reason as input. Test: a core ingest after a noted freeze and a later commit is refused, and is written when a reason is given."
---

The freeze check of a release is made by the command line's front door alone. judgeShipFreeze in ship.go refuses a cut past a noted freeze, and the core's release.Ingest, which writes the release, has no knowledge of it, so a caller of the core writes a release that the command would refuse. No second front door exists, so nothing is wrong today; the MCP door of itd-113 would have to repeat the check or pass a frozen cut. dcn-2612030358585337 names moving the gate into the ingest as the other way.
