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
remedy: "When the away mode is set, record the names of the home folder's top-level entries that are real directories at that moment (Lstat mode; links and plain files left out, since programs make and remove short-lived files there), names only, never their contents, kept in abcd's own away record beside a mark that the list was laid; at each stop check while away, list the home folder again in one bounded directory read that never follows a link, and treat any recorded directory now missing, and a list the record says was laid but that cannot be read, as the same alarm the sentinel raises, naming what is missing. The alarm, like the sentinel's, leads the agent's reason on a stop the away check holds and is the person's system message otherwise; it deletes nothing. A false alarm needs a program or the person to remove or rename one of those directories while away."
---

While the person is away the stop check watches one sentinel file in abcd's own folder for a delete in the home directory, so a delete that removes a whole top-level entry of the home folder without reaching abcd's folder (on 17 Dec a review agent removed ~/.config whole and the delete was stopped after a few seconds) goes unseen until the person finds it. Moving the sentinel into the home folder itself was declined (dcn-2612201912254529).
