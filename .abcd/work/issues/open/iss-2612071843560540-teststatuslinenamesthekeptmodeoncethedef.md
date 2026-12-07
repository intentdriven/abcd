---
schema_version: 1
id: "iss-2612071843560540"
slug: "teststatuslinenamesthekeptmodeoncethedef"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "preflight of driveclose-1207"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/statusline_merging_test.go"
remedy: "Find what starts the extra gits under load first, by logging each git start's caller in the test; then either hold that background read out of the counted window or count only the starts the moved tip itself causes"
---

TestStatuslineNamesTheKeptModeOnceTheDefaultBranchMoved failed once inside a whole preflight at load about 11: over a moved tip the row started 3 git processes, where the test wants the count unchanged from before the move (`after != before`), and the count before was 0 in that run (the failure read: started 3 gits, want 0). The same test passed three of three runs alone through the narrow load gate. The likely cause, not yet proven, is a read the status line makes in the background that lands inside the window the test counts under load.
