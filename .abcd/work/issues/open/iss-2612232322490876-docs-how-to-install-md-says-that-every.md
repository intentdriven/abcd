---
schema_version: 1
id: "iss-2612232322490876"
slug: "docs-how-to-install-md-says-that-every"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/history.md"
remedy: "Change the words, not the scan. In both pages and the package comment say what is masked (secrets of a known form, home paths, network addresses) and what is not (a password or token without one), that the store stays on this computer, and to read a transcript before passing it on. Name the optional gitleaks scan in the guide too. Let `history reconstruct` end with one such line. Count names apart from secrets. Test: tie the sentence to `TestCaptureStoresUnanchoredEntropyVerbatim`, so it cannot promise more."
---

`docs/how-to/install.md` says that every stored transcript is redacted on write: `no live secret and no absolute home path survives into a record`. `commands/history.md` says the same. abcd masks secrets whose form it knows, such as a GitHub token or an AWS access key id. A value with no known form is stored as written: a password in a database address, `DB_PASSWORD=...`, an AWS secret access key, a bearer token. That is decided: iss-96 was closed with the ruling that such a secret is stored as written, and a test holds it. The pages promise more than the ruling. The screens do not help: `history capture` reports `redacted: secrets=2`, and `history reconstruct`, whose page says that its file is meant to be handed to an agent, does not say that anything can remain. The count also takes in names, mail addresses and user names. Seen with invented values. The page has said so since v0.1.0, the guide since v0.8.0.
