---
schema_version: 1
id: "iss-2612301935310948"
slug: "a-launch-of-the-codex-probe-that-reaches"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "the Codex probe, scripts/probe-codex.sh, which is not on the default branch yet"
remedy: "Where one of the two added launches does not run to an end, judge its partial run with the others, record the approval item as not shown naming the time limit, and go on to the remaining launches, so a log that admits nothing is still written; a stop by the person still ends the probe. Test with the stand-in, seen failing first."
---

A launch of the Codex probe that reaches its time limit ends the whole probe with no probe log, the finished launches included. The probe behind `scripts/probe-codex.sh` (`internal/core/runner/codex_probe.go`) makes three launches and up to two more, each bounded by 15 minutes. `probeSignedIn` returns at the first launch that did not run to an end, before any item is judged, so `cmd/codex-probe` writes no log and exits 2. The raw events of the launches made, the cut one included, are still kept in the local tier of the checkout by `WriteCodexProbeEvents` where they can be screened; what is lost is every verdict. The two added launches serve only to show a refused request for more rights, so a time limit in one of them also discards what the first launch showed for the other items and keeps the second and third launches from running. The probe is not on the default branch yet: it comes with the Codex reviewer of itd-2612090324132384 (branch `codexstep2f-1230`). Found by reading; no probe was run.
