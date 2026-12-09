---
id: dcn-2612092117521242
slug: the-class-map-ships-one-table-per-vendor
date: 2026-12-09
---
2026-12-09 — The class map ships one table per vendor that maps each class (research, top, default, small) to that vendor's model alias rather than a pinned id (for Anthropic research is fable, top opus, default sonnet, small haiku), the host resolving the alias to its current model; the machine file names the vendor and may override any class. An optional, explicitly invoked lookup checks the aliases against the vendor's published model list and says when one no longer resolves or a newer model has replaced its target; it never runs on its own (adr-38). This revises decision 9 of itd-2611101419006280 (no bundled models for other vendors), whose reason, names that go stale unseen, aliases and the lookup answer; the bundled Anthropic ids had already gone stale (claude-fable-5, claude-haiku-4-5). Grounds: the person chose aliases per vendor with an optional freshness lookup on 2026-12-09. Reverse: return to the single-vendor id map and machine-only mapping.
