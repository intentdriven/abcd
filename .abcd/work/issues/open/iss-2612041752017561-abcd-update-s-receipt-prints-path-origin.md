---
schema_version: 1
id: "iss-2612041752017561"
slug: "abcd-update-s-receipt-prints-path-origin"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Make every plain update output follow the CLI style: an empty line, the title 'abcd update', an empty line, then the body within 52 columns, one fact per line with its context on a grey line beneath (a green tick, a bold version, the sub-line dim; no colour when piped or under NO_COLOR). Up to date reads 'Up to date: v0.18.1' over 'verified'; a swap reads 'Updated to v0.18.1' over 'from v0.18.0 · verified'; a newer release asks 'Update v0.18.0 to v0.18.1? [y/N]' under the title block. The download progress is transient on a terminal and absent elsewhere. Path, origin, digest and attestation move to --json, unchanged, and to --verbose."
---

abcd update's receipt prints path, origin, digest and attestation on five lines where one line and a grey sub-line say what the person needs
