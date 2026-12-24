---
schema_version: 1
id: "iss-2612230124190544"
slug: "records-only-preflight-counts-narrow"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "autonomous build session 23 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/precheck-audits/main.go"
remedy: "Note each narrow gate wait on the run's clock, so that it counts into waited as the load gate's and race gate's waits do."
---

In a records-only make preflight, time spent waiting at the narrow load gate is counted as check time, and the run prints waited 0s, so its checked in figure overstates the check. The figure is the whole run's time less the wait notes on the run's clock (scripts/preflight-receipt.sh:351-392). The load gate's wait is noted only when preflight-stages is a goal (Makefile:744-746), which the records-only rule (Makefile:607-614) never starts, and its other notes come from the race gate and the test stages, which it does not run. Its eval lanes (Makefile:693) and test lines (Makefile:613) wait at the narrow gate, through commands cmd/precheck-audits builds (main.go:486-493) and runs with the clock removed from their environment (main.go:750), and nothing notes that wait. The receipt then records the same figures as time checked and time waited (preflight-receipt.sh:416-435). The script's own comment (scripts/preflight-receipt.sh:343-344) says the records-only rule's run waited for nothing, which the narrow gate makes untrue; the remedy should correct that comment too. Confirmed by reading the code; no preflight was run to reproduce it.

## Note, 24 December 2026, twelfth round

On 24 December two branches that changed records only each waited over 40 minutes at the narrow gate for tests of about a minute (reported), in the queue the builders' tests stood in, which was 7 to 24 long from 13:57 to 14:37.
