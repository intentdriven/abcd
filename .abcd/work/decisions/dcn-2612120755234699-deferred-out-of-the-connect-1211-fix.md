---
id: dcn-2612120755234699
slug: deferred-out-of-the-connect-1211-fix
date: 2026-12-12
on_auto: true
---
2026-12-12 — Deferred out of the connect-1211 fix round: taking back an ahoy connect setup (ESC at the uses step, then further) removes a route the uses step had pointed at the provider, but does not put back the route it overwrote, so a route the person had pointed at another provider is lost (the ruthless review of f169b2efe, note 2, internal/core/oracle/uses.go UndoConnect). Reason: restoring needs each route's earlier value carried out of SetUses, a new field in its JSON result, and kept across the several answers one run can give, a change to the core's result shape larger than this round's two fixes. The loss needs a person who already routed a use elsewhere to go back past the verification; the run's own cancel note does not claim the route was kept. Lift it by carrying the earlier values in the uses result and restoring them in UndoConnect, with a test that a route to another provider survives the take-back.
