---
schema_version: 1
id: "iss-2612081104517463"
slug: "under-away-mode-the-stop-hook-kept"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
remedy: "Have the stop hook read a live preflight on the branch's head (the gate's occupancy for that worktree) as the item moving, and say it waits on the preflight, releasing the stop with a scheduled wake rather than demanding another item"
---

Under away mode the stop hook kept refusing to release a turn for an unpushed branch (drivemodel-1208) whose make preflight was live and held at the load gate behind another account's race stage for over 50 minutes: the push cannot be made before the receipt, yet the hook said the set had not moved and a wake no longer releases the stop, so the session spent turns finding other items to move instead of waiting on the gate
