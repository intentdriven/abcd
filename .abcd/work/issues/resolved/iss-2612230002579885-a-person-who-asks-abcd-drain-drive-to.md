---
schema_version: 1
id: "iss-2612230002579885"
slug: "a-person-who-asks-abcd-drain-drive-to"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal.go"
remedy: "In limited(), after each wait and before a probe is launched, return when the stop after the lane has been asked and no lane is in progress (t.waitCut() && t.asking()). The main loop then ends the drive as it already does elsewhere. A sturdier form has sleep report that the request cut it short, so a later loop cannot repeat this. Test a bounded drive with a limited judge, a reset a day away, and the request made during the first wait: it must end with at most one probe."
resolution: "A rate-limit wait with the stop after the lane asked and no lane in progress now ends at once with no probe, and the drive ends after its lane. The hold read after a fast-forward, which was read again with no wait under the same ask, ends the drive too."
impact: fix
resolved_by:
  commit: "21353e702c"
---

A person who asks abcd drain --drive to stop after the lane can set off back-to-back claude launches instead of ending the drive. It happens on a drive with an end time, when the drain's judge has met the subscription's rate limit, no lane is in progress, and the reset is more than four hours away or not named. The request makes every wait return at once, but the rate-limit wait (limited, in loop/terminal.go) never checks for it, so each pass launches another probe of the limit, which is refused, and starts again. It goes on until a probe gets through, the named reset comes within four hours, the drive's end time arrives, or the person stops it at once. With no reset named it ends after eight hours while the probes are refused, and after three probes when they get no answer at all. Each probe is a real process and adds ledger entries. A test of the loop with a stand-in clock and judge shows it: with the request made before or during the wait, the drive launched 40 probes with no wait between them, until the test's own cap ended it. The same drive without the request launched 17 probes over 81 waits. Introduced by c8e2aa4b4e, which is in v0.18.3, v0.19.0 and v0.19.1.
