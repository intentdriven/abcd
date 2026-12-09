---
id: dcn-2612082313165988
slug: a-drive-start-that-finds-the-checkout
date: 2026-12-08
on_auto: true
---
2026-12-08 — A drive start that finds the checkout held by a drive paused in another window now refuses with a registered code, drain/drive-paused, at exit 3. A probe in TestRaisedByIsWhatTheVerbsRaise exercises it. Before, the refusal was a bare exitError literal outside the constructors, which the literal test refuses. The plain refusal for a drive that holds the checkout while still running stays uncoded in drain_drive.go, which the exemption list still names; coding it is a separate change. To reverse: build the refusal through exitWith with no code once the exemption allows it, and retire the code.
