---
schema_version: 1
id: "iss-2612301023553860"
slug: "the-codex-probe-s-log-names-the-version"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
remedy: "Record the executable's digest in the probe log, ask the version again after the last launch, and hold the digest against the executable at each launch or name in the log that it is not held."
---

The codex probe's log names the version codex reports, with no fingerprint of the executable it ran, and the version is not asked again after the last launch. A log admits a version, whichever executable reports it.
