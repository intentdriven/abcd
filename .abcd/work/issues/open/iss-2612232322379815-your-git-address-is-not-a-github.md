---
schema_version: 1
id: "iss-2612232322379815"
slug: "your-git-address-is-not-a-github"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/holder.go"
remedy: "End the refusal with `or set reservation.github_username in ~/.abcd.noindex/config.json` where git's identity is a person's; for a machine's identity that setting is not read, so say nothing of it there. Give `reserve` the code `reserve/unknown-holder` for this case, as `--holder` has, and name the setting in that code's explanation. Correct the sentence in `commands/announce.md` that the user need change nothing. That a name is needed stays as decided."
---

Your git address is not a GitHub no-reply address and `gh` is not signed in, for example because the project is on another git host. `abcd reserve`, `abcd announce` and `abcd build` then refuse: `could not work out whose GitHub account this session uses` (`internal/core/claim/holder.go:276`). One setting lifts it: `reservation.github_username` in `~/.abcd.noindex/config.json`. The refusal does not name it, and neither does `abcd explain reserve/unknown-holder`. `reserve` also points to another explanation, about record ids and footprints. The command page for `reserve` does name the setting. Until v0.15.0 the refusal named it as well; since v0.16.0 it does not. An agent that is refused works without a reservation, so a colleague cannot see what it has taken. Seen with two people on one shared repository.
