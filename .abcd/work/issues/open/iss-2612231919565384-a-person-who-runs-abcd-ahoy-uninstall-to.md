---
schema_version: 1
id: "iss-2612231919565384"
slug: "a-person-who-runs-abcd-ahoy-uninstall-to"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/apply.go"
remedy: "Now, without a decision: the help, receipt and `commands/ahoy.md` say the command, status line, shell line and tools go for every repository of the account. The receipt names other registered checkouts that still exist, as at least those, and says how to reinstall. Whether to ask first, or split the verb, needs a decision. The bare verb must go on removing the command: the install guide says to run it before removing abcd, and otherwise that person would keep a command they believe gone, and a status line running it. Test, failing first: with two registered checkouts, the receipt names the other."
---

A person who runs `abcd ahoy uninstall` to take abcd out of one repository loses the `abcd` command, the status line, the shell `PATH` line and the installed tools for the whole account. Another clone set up with `ahoy install --outbound` then prints SKIPPED at every commit, and the message goes in unchecked. The help says `from this repository`, `Uninstall` asks nothing, and the receipt names no other repository. The removals are chosen (the command page; adr-2610050711287503 for the status line, adr-2610241022330872 for the shell line); the fault is the stated reach. First releases: v0.1.0 (the command), v0.15.0 (the commit check). Seen in a throwaway home; no test was run. Neighbours: iss-2610241228359748 (uninstalling the shared copy is open), iss-2610251559136898 (the same help sentence, for what it leaves out).
