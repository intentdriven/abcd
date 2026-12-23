---
schema_version: 1
id: "iss-2612230020228909"
slug: "the-script-that-keeps-armed-pull"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/pr-keep-current.sh"
remedy: "Pass --limit 1000 to that listing, and print a line when it comes back full, counted before the armed ones are picked out. Test in pr_keep_current_test.go with a stand-in gh that fails the listing when it is given no limit."
---

The script that keeps armed pull requests up to date silently skips some when more than 30 are open. scripts/pr-keep-current.sh asks gh for the open pull requests without a limit, gh then returns the newest 30, and the script picks the armed ones out of those. An armed pull request further down is never brought up to date, and with --watch the script can stop and say that none is armed. The older ones are also the likeliest to be behind.
