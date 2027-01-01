---
schema_version: 1
id: "iss-2612311744502329"
slug: "the-board-names-the-manifest-version-as"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/board.go"
remedy: "Show the binary's version wherever the answering copy is named, and the manifest's beside it where the two differ. Test: a plugin root with an older manifest and a newer binary shows the binary's version on the board and in `abcd --version`, with the manifest's named beside it."
---

Where a plugin's binary is newer than its manifest, the status board and `abcd --version` name the manifest's version as the one in use. boardInUse and copyLine read the copy's Version, the manifest's, and ignore BinaryVersion, which only `--version --json` shows. The bootstrap takes the newest release whatever the manifest says (iss-2611251828533623), so the state is ordinary, and a person or their report then names a release that is not running. iss-2612230851195626 holds the update step the same state is given, not the version shown.
