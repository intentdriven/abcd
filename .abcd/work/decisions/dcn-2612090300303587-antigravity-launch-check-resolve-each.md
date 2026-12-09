---
id: dcn-2612090300303587
slug: antigravity-launch-check-resolve-each
date: 2026-12-09
on_auto: true
---
2026-12-09 — Antigravity launch check: resolve each relative rule-file include both against the including file's folder and against the tree root, and refuse the launch if either resolution lands outside the tree. Grounds: agy's docs give no resolution rule for includes and resolve their JSON path field against the repository root, so a nested file's ../x could pass a folder-relative check while agy reads above the tree. Reverse: drop the root resolution once the live gate observes which base agy uses.
