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
resolution: "abcd update's plain output is the CLI's short form: the title, Current and a checking line the answer replaces, then one line and a grey line beneath; the download progress is erased when it ends, and path, origin, digest and signer move to --verbose with --json unchanged"
impact: fix
resolved_by:
  commit: "2518e927c1ec53ea72f8952af33a4ae3fdf283b8"
---

abcd update's receipt prints path, origin, digest and attestation on five lines where one line and a grey sub-line say what the person needs

## Grounds

- pursued: a piped swap's stdout is exactly the title, checking line, Current line and two-line receipt, with no progress byte, and --json keeps origin, target_path, digest, old_version, new_version, ownership and action; the old five-line receipt or a lost --json field would show it wrong (TestUpdatePipedPrintsNoProgress, TestUpdateReceiptIsTheShortForm, TestUpdateCheckNamesTheNextStep)
