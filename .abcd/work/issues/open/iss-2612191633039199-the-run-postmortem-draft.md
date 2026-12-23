---
schema_version: 1
id: "iss-2612191633039199"
slug: "the-run-postmortem-draft"
severity: "minor"
category: "observation"
source: "review-followup"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-2611221049176607-after-every-unattended-run-abcd-writes.md"
remedy: "At planning, add no-pending-step to the settle rule, name drain.json with its stop as the source, write one postmortem per settle with a superseding note, let a hand-back proceed when its bundle fails and record it, accept an existing bundle whose header matches the tip, archive at most once per lane, redact and sanitise the crash postmortem and mark a failed attempt, name the config key, and reword the deep-read sentence."
---

The run postmortem draft itd-2611221049176607 carries minor gaps its fourth review round found, left for its planning or build after the round cap. A build run's settle rule ignores a pending spec step, so a stepped spec could settle between steps. The source of a drain's settle is drain.json with its stop set, since the ended-drain copy exists only once a new drain overwrites it, and a drain overwritten without a drive move keeps no copy. A held lane released after a settle may settle the run again, and the text does not say whether a second postmortem is written. A failed bundle save on a receipt hand-back has no stated outcome, while discard refuses on it. A bundle left by a refused branch delete makes every retry refuse on the existing file. Each retried removal after a successful archive writes another archive entry. The crash postmortem is not said to pass the redactor and terminal sanitising, and a failed write leaves no marker, so each start pays the 30 seconds again. The scope list omits the dropped-step retirement, which the shared removal hook covers anyway. The machine-config key for the deep-read count is unnamed. The Why This Matters wording that the postmortem names no change sits beside a deep read that names one.
