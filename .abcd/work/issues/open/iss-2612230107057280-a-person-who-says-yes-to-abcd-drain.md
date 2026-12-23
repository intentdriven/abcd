---
schema_version: 1
id: "iss-2612230107057280"
slug: "a-person-who-says-yes-to-abcd-drain"
severity: "minor"
category: "inconsistency"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/start.go"
remedy: "In drivescreen/start.go, add a few words to a line that is already there, such as that it takes new releases and that --no-self-update stops it, and only when the program can replace itself. That keeps the start within the seven lines its intent allows. Print the same words with --yes. The other way is to change the help, the page and the decision to say that the yes covers what ? lists; that would weaken a promise about consent, so it needs a ruling first."
---

A person who says yes to abcd drain --drive is not told on that screen that the drive checks for new releases every hour and replaces its own program with a newer one. The help says the drive does this on the yes that names it, and adr-2611062149324491 says the start names it in one line so that the yes is an explicit agreement. The short start, in place since 3 December 2026, has no such line; it is only behind the ? key and in the log. With --yes it is never shown.
