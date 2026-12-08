---
id: dcn-2612041953393809
slug: abcd-capture-list-with-a-status-or
date: 2026-12-04
---
2026-12-04 — abcd capture list with a status or severity filter lists every matching issue, one row each in derived-priority order within 52 columns: the id, the severity, the slug cut to fit, [blocked-by ...] and [uncommitted] whole, and the first line of the body in grey under it; the bare board stays a summary. abcd capture list --skipped, given alone, lists each record the reader refused with its path, layer and error, and the skipped-records warning names it. abcd capture --show reading lists the outstanding reading items, which neither abcd lint nor abcd lint docs names. Grounds: the ruthless review of cliout-1204 at aad2f49 found that the list printed counts only, dropped the blocked-by and uncommitted markers and the skipped roster, and pointed the reading counts at abcd lint, which runs repolint and never reads the reading ledger; the body's first line stays because itd-4's list criterion asks for a one-line summary. To reverse: draw a status filter as the severity breakdown again and remove --skipped and --show reading, pointing the warnings back at the JSON.
