---
schema_version: 1
id: "iss-2612240110427757"
slug: "nothing-shows-that-the-remedies-of-two"
severity: "minor"
category: "future-work-seed"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
related_issues: ["iss-2612231150006766"]
remedy: "When an issue is taken up, list the open issues that name the same file, and later the same function, with their remedies, beside its brief; a test takes up an issue whose file another open one names and finds that one listed."
---

Nothing shows that the remedies of two open issues touch each other. On 23 and 24 December 2026, 428 new issues (counted) were read against each other by hand: no two were the same, about 30 remedies touched another one, and some would have undone each other. It took about two hours of agents' time (estimate) and scripts written for it. A reservation keeps two runs off one file and shows neither of them the other remedy. Any project that files many issues in a short time and has different agents fix them meets this.
