---
schema_version: 1
id: "iss-2612051423424458"
slug: "the-preflight-receipt-script-s-mint"
severity: "nitpick"
category: "bug"
source: "user-observation"
found_during: "landing review of racegate-hold-1205"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/preflight-receipt.sh"
remedy: "Give mint the same check still has: print the recorded head only when it is 40 or 64 lowercase hex characters, and otherwise say the recorded state was not a head."
---

The preflight receipt script's mint sub-command still prints the first twelve characters of the recorded head without checking its shape when the head moved during the run, the same print the race-gate hold fix closed in still. The state comes from the caller's own command line, so nothing outside the account reaches it, but the resolved issue reads as though the script never prints an unvalidated head.
