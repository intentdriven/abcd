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
remedy: "When the away mode is set, record in abcd's own away record the names of the home folder's top-level entries that are real directories at that moment (Lstat mode; links and plain files left out, since programs make and remove short-lived files there), names only, never their contents, and at most a fixed number of them, the rest not watched and the record saying so; at each stop check while away, Lstat each recorded name and treat one that is now absent, or no longer a directory, as the same alarm the sentinel raises, naming what is missing; a read that fails for any reason other than absence is no alarm, and a lost or unreadable away record ends this check as it ends the sentinel's. The alarm, like the sentinel's, leads the agent's reason on a stop the away check holds and is the person's system message otherwise; it deletes nothing. A false alarm needs a program or the person to remove or rename one of those directories while away."
---

While the person is away the stop check watches one sentinel file in abcd's own folder for a delete in the home directory, so a delete that removes a whole top-level entry of the home folder without reaching abcd's folder (on 17 Dec a review agent removed ~/.config whole and the delete was stopped after a few seconds) goes unseen until the person finds it. Moving the sentinel into the home folder itself was declined (dcn-2612201912254529).
