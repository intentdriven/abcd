---
schema_version: 1
id: "iss-2612261013118203"
slug: "bare-capture-list-names-four-of-its-nine"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "running the ledger listing bare, 26 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Name every flag that satisfies the filter requirement in the refusal, wrapped within 52 columns, with a CLI test that holds the names to the command flags and the width to summary.MaxWidth; the closing code line is shared by every coded refusal and is out of this scope."
---

Run with no filter, `abcd capture list` answers in three lines and exits 2. The first says which ledger and branch it read. The second asks for a filter and names four: --open, --resolved, --wontfix, --all. The third says once more that a needed flag is absent, and its only new content is two `abcd explain` commands. The second and third lines are 76 and 122 columns wide, past the 52 that summaries are held to (MaxWidth in internal/surface/cli/summary/summary.go), and the first grows with the path of the checkout. The list of filters is also short: `abcd capture list --help` shows --skipped and four severity flags (--critical, --major, --minor, --nitpick) besides, and each of those is accepted on its own (checked by run for --nitpick and --skipped; the rest read in the listing code of internal/surface/cli/cli.go).
