---
id: dcn-2612031129057555
slug: a-docs-lint-config-larger-than-the
date: 2026-12-03
---
2026-12-03 — A docs-lint config larger than the banlist's read limit (256 KiB, maxStoreBytes in internal/core/banlist/banlist.go) and within ahoy's (1 MiB, maxAhoyFileBytes in internal/core/ahoy/store.go) passes the read classifyPublicFamily makes in internal/core/ahoy/banlist_scaffold.go and is then refused by banlist.ListPublic, so ahoy classifies it unusable rather than unreadable. The code is left as it is, because the unusable gap's wording still holds for such a file, which does not read as one JSON document with one top-level banned_tokens array of readable entries, and abcd banlist list --public, which the gap's remedy names, refuses it as unreadable, naming the file though not its size. To reverse: have classifyPublicFamily read the config through the banlist's own guarded reader, at the banlist's limit, so a file the banlist cannot read is classified unreadable.
