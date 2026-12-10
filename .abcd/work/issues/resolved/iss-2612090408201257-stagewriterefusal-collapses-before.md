---
schema_version: 1
id: "iss-2612090408201257"
slug: "stagewriterefusal-collapses-before"
severity: "major"
category: "security"
source: "plan-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/stagewrites.go"
remedy: "judge the link-resolved form, walked component by component as the kernel walks it, as well as the collapsed one, and refuse where either leaves the allowed directories or where the two name different files, with a test that builds its path by joining strings and fails first"
resolution: "StageWriteRefusal and the approver's critical-removal check now also judge the path walked as the kernel walks it, a .. after a link stepping up from where the link leads, and the stage write refuses where the collapsed and walked forms name different files (dcn-2612091916257170)"
impact: fix
---

StageWriteRefusal collapses .. before resolving links, so a path through an in-tree link to the tree root then .. judges inside the tree while the kernel reaches outside

The gap, confirmed by reading: `StageWriteRefusal` (internal/core/guard/stagewrites.go) takes `filepath.Clean` of the path and judges that and `fsutil.RealExistingPath` of it, so the protected-name check, the gate-file check and the declared-record check all read the collapsed form, though its own comment promises that the path as written is judged too. With `a/b/c/l` a link to the tree root, `<tree>/a/b/c/l/../../../../x` is judged as `<tree>/x`.

The host condition: the gap is reachable only if the host's file tool opens the path as written, handing the kernel the link and then the `..`. A host that collapses the path first opens the very path that was judged, and nothing is reachable. Which the host does is unobserved; `major` is the worst case.

The probe that settles it: in a scratch folder whose `d/l` is a link to `..`, ask the host's file tool to write `<folder>/d/l/../probe.txt`, and see whether the file appears in `d/` (the path collapsed) or beside the folder (the path walked as written).

Two faces. In the tree, the nearer one: a link then `..` that lands on a protected name, or on a gate record the work does not declare, is judged under another name; the host's own allow rule covers the whole tree, so this guard is the only wall there. Outside the tree: the kernel's walk climbs above the tree while the guard judges a path inside it; this also needs the host's own path allow rule to miss the path.

The tests do not see it: every path in internal/core/guard/stage_test.go is built with `filepath.Join`, which cleans, so the test that fails first must build its path by joining strings.

`internal/core/guard/approve.go:664-666` also joins and cleans an operand before judging it; the fix looks there too.

The remedy refuses where the two forms name different files, as dcn-2612090408373982 words it, never where they merely differ as text, which would refuse every write under a linked parent folder.
