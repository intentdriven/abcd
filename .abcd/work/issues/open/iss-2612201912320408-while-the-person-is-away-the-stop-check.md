---
schema_version: 1
id: "iss-2612201912320408"
slug: "while-the-person-is-away-the-stop-check"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "away queue audit, 20 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "the away mode's home-folder sentinel (internal/core/autonomy)"
remedy: "When the away mode is set, record the names of the home folder's top-level entries (names only, never their contents, kept in abcd's own away record); at each stop check while away, list the home folder again and treat any recorded entry now missing as the same alarm the sentinel raises, naming the missing entries. The listing is one directory read, bounded, and never follows a link."
---

While the person is away the stop check watches one sentinel file in abcd's own folder for a delete in the home directory, so a delete that removes a whole top-level entry of the home folder without reaching abcd's folder (on 17 Dec a review agent removed ~/.config whole and the delete was stopped after a few seconds) goes unseen until the person finds it. Moving the sentinel into the home folder itself was declined (dcn-2612201912254529).
