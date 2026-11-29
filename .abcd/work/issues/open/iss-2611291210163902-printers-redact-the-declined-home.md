---
schema_version: 1
id: "iss-2611291210163902"
slug: "printers-redact-the-declined-home"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "security review of branch tildetree-1129"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Fix it once in the shared redaction rather than per printer: when the account database names a home and HOME is one gitutil.HomeInsideWorkingTree declines, redact against the account home alone (as gitutil.ShownTree does), and match a home spelling only where it starts a path, not right after a ~; prove it with a test that drives abcd reserve --holder, and one for the machine-layer note, with HOME set to a checkout outside the account home."
---

Every printer that runs fsutil.RedactHome over a whole message after it is composed redacts HOME, and there are several hundred such calls (`git grep "RedactHome(" -- internal`). The two that carry a declined HOME's note are named here: the machine layer's note, printed by noteLine in internal/surface/cli/embark_lessons.go and noteMachineHome in internal/surface/cli/reserve.go; and the holder id's refusal, which abcd reserve prints itself at internal/surface/cli/reserve.go:542, :546 and :570, the claim package redacts again at internal/core/claim/claim.go:143, and every other verb prints through the CLI error scrub scrubPaths in internal/surface/cli/cli.go.

When HOME is set to a checkout outside the account's own home, a note that names that checkout by its true path (gitutil.ShownTree) still prints it as ~, where ~ in the note means the account's home. The error scrub also replaces the working directory with `.` before it redacts HOME, so a session run inside that checkout prints the refusal as "at .". Both shapes predate gitutil.ShownTree.

One shape is new with gitutil.ShownTree: when HOME is a path outside the account's home that resolves to a checkout inside it or to a directory below one, and one of HOME's spellings is also the rest of the tree's path after the account's home (HOME spelled `/co` for a tree at `~/co`), ShownTree shows the tree as `~/co`, and the printer's HOME pass then matches HOME's spelling right after the ~, because ~ does not count as a path character, so the line reads ~~, a shape no printer gave before. Where no spelling of HOME matches that rest, the line reads `~/<name>` as it should.

Nothing is read, written or leaked, and the refusal still fails closed; only the displayed path misleads.
