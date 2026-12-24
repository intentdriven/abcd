---
schema_version: 1
id: "iss-2612222330329969"
slug: "a-launch-waits-for-its-child-process-to"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/proc.go"
remedy: "Export the bounded start from procgroup so it takes the launch's context, and use it for both starts. On a stalled start close the parent's pipe ends, end the supervisor and answer as a launch that never began, which the dispatch already handles. Prove each with procgroup.StallStartsForTest, as dcn-2612030404540158 asks; until then add both starts to that decision's list."
---

A launch waits for its child process to start with no time limit. launcher.run (runner/proc.go) and procgroup.Supervise call the start directly and read the timeout, the context and the spending stop only after it returns. A child that never reaches exec, which held a test for 70 minutes on 2 December, hangs the lane until someone ends it by hand, and a stop typed meanwhile is not seen. The bounded start written for that incident is used only by procgroup's RunToEOF, and neither of these starts is on dcn-2612030404540158's list of deferred ones. The supervisor's backstop does not cover a child stuck before it joins the supervisor's group.

## Further cases, added 2026-12-23

Three more starts wait in the same way: the hidden tests of a code copy (matrix/hiddenrun.go), the local model server (matrix/localserver.go) and the preflight of an unattended drive (procgroup.RunLed). While the first one hangs, its copy keeps its lane and its hold on the spending limit, so other paid lanes wait too, and Ctrl-C does not end the launch. The lock held around the model server's start is not the cause: only a time limit on the start helps.

Give RunLed a context, and use the exported start at all three. After a stalled start, neither matrix caller may close the files it handed to the child, because the stuck start may still use them; both close them today. Direct starts stand at other places as well, so list them all before calling this done. iss-2612222354166763 changes the drive's preflight call too, so build the two together. Found by the review of the commits of 7 to 20 December 2026.
