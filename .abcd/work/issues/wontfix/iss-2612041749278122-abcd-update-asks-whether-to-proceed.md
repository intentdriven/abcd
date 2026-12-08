---
schema_version: 1
id: "iss-2612041749278122"
slug: "abcd-update-asks-whether-to-proceed"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "person ran abcd update on 4 Dec 2026 with v0.18.1 installed"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Compare the installed binary with the resolved release before asking: when they match, say it is up to date in one line and exit 0 without a question; ask to proceed only when the release is newer (and name both versions in the question)."
wontfix_reason: "duplicate of iss-2611101258315374, filed again on 4 Dec"
duplicates: [iss-2611101258315374]
---

abcd update asks whether to proceed before it knows if anything newer exists: with v0.18.1 installed and v0.18.1 the latest release, it prints 'resolved latest release: v0.18.1 — proceed? [y/N]', and only after a yes says the binary is already current. The question offers a download that would not happen.

## Grounds

- declined: duplicate of iss-2611101258315374, filed again on 4 Dec
