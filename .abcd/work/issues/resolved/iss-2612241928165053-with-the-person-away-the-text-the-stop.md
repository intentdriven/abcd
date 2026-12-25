---
schema_version: 1
id: "iss-2612241928165053"
slug: "with-the-person-away-the-text-the-stop"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/holders.go"
remedy: "Say other sessions' and live drives' holdings as one sentence with a count and no ids or branch names; give a repeat over an unchanged owed set only the count, the next item with its act and the row's tail; bound the first text in bytes, cutting whole notes and saying how many were left out."
resolution: "What other sessions and drives hold is counted, with no session id and no branch name. A hold over a set already given whole gives only the count, the next item with its act and at most one closing sentence. The first text is held to 2000 bytes, and what is left out for length is counted in parts."
impact: fix
resolved_by:
  commit: "ec7ffcea17800e237cae7fa6fe9084bd6d3bacd0"
---

With the person away, the text the stop check holds a turn with is several thousand characters long (about 7,900 in one session on 24 December 2026, where it came back 167 times). It lists every other live session by its full id with the branches each holds, lists the same ids again in the shared-checkout note, repeats every note and the list of other owed items on a stop where nothing has changed, and has no bound on its whole length. Each copy is read again by the model on every later turn, so the length costs tokens for as long as the session lasts.
