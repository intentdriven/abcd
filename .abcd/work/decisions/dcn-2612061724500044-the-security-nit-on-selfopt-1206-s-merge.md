---
id: dcn-2612061724500044
slug: the-security-nit-on-selfopt-1206-s-merge
date: 2026-12-06
---
2026-12-06 — The security nit on selfopt-1206's merge head 7942810dd (the launch --dry-run --list blockers line joins ids with comma and semicolon before sanitising, so a crafted untracked ledger file name can read as several ids on that one line) is deferred to the post-cut leftover bundle. Grounds: in-line spoofing only, it needs working-tree write access, --show blockers and --json list the id whole, and the reviewed parent behaved the same. Fix: list ids one per row in --list too, or refuse a ledger file name whose id carries a separator. Reverse by fixing on selfopt before its preflight.
