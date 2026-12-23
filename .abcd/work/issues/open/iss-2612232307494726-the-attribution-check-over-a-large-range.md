---
schema_version: 1
id: "iss-2612232307494726"
slug: "the-attribution-check-over-a-large-range"
severity: "nitpick"
category: "tech-debt"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fifth round"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/check-attribution.sh"
remedy: "Read the identities and messages of the whole range once and start the outbound checker once for all of them; time it over a range of several hundred commits before and after."
---

The attribution check over a large range is slow. On 23 December 2026 `scripts/check-attribution.sh commits` over 460 commits took more than three minutes on a loaded machine, where `scripts/check-issue-resolution.sh` took about ten seconds. The script runs several `git show` calls and the outbound checker once for each commit (read in the script). This is about abcd's own gate script.
