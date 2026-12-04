---
schema_version: 1
id: "iss-2612021704499060"
slug: "abcd-update-news-tells-the-person-that"
severity: "major"
category: "process"
source: "user-observation"
found_during: "update news after the v0.17.1 update"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/update.md"
remedy: "For each change that needs the person, the news carries a one-line action written for the person and a check abcd runs against the machine and repository; the line says needs you only when the check finds something to do, names the file or command, and otherwise reports it as already fine here."
resolution: "update news checks each needs-you change against this machine and repository and says needs you only where the check finds something to do"
impact: fix
resolved_by:
  commit: "995631c381829ff22bfce3a19f221bc6df0d688c"
---

abcd update news tells the person that releases carry changes that need them to act, but names only record ids and a pointer to --full, whose entries are whole changelog paragraphs written for agents. The person cannot tell from it what to do, or whether anything applies to their machine at all. On 2 December the two such items for v0.17.0 needed nothing from the person here: the renamed model classes appear in neither configuration file, and the verdict-shape change concerns review files agents write. The news line should say, per item, the one thing the person does, and check this machine and repository first, so an item that does not apply is not presented as needing them.
