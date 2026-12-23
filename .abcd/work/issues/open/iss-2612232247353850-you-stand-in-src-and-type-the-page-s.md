---
schema_version: 1
id: "iss-2612232247353850"
slug: "you-stand-in-src-and-type-the-page-s"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/pack.go"
remedy: "Compare the destination with the root of the source's checkout too. Refuse an `embark` target that lies inside a checkout and is not its root, and name the root. Let `probe`, `plan` and `pack` of a sub-folder go on, since one package of a larger repository is honest, but say that the records at the root are not in it, and ask before such a pack replaces a lifeboat of the whole repository. A folder without git stays allowed. Test first: the example in a sub-folder writes nothing."
---

You stand in `src/` and type the page's example, `abcd disembark pack . ../lifeboat`. abcd takes `src/` for the repository (`internal/surface/cli/cli.go:1273`). The check that keeps a lifeboat out of its source compares with that folder only (`destinationGate`, `internal/core/lifeboat/pack.go:264`), so the lifeboat lands inside your repository, untracked, though the page says that the source is never written. It holds none of the decisions and issues at the root; the report says `packed lifeboat for src`, exit 0. Over an earlier full lifeboat with no later steps in it, the same call replaces it without a question: 15 files became 7. `abcd embark from <lifeboat>` in a sub-folder writes `.abcd/` and `AGENTS.md` there; `abcd capture` then counts 0 open issues and says that records below the root reach no gate. Nothing is lost for good: pack again from the root, or move the files. `abcd capture`, `decide` and `intent` already find the root. In releases since v0.2.0.
