---
schema_version: 1
id: "iss-2612230109231012"
slug: "while-a-release-is-held-abcd-still-sends"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/copies/notice.go"
remedy: "Have abcd update and abcd update --check record a hold they meet, as release-mark is kept under ~/.abcd.noindex (the held release, the release the catalogue names, when it was read), and remove it when they find nothing held; have the one notice the session-start line, the board, ahoy and --version share say, while that record names the newest installed release and is under a day old, that the release waits for its plugin catalogue and abcd update levels the copy once it is out, in place of the plain step; an older, absent or unreadable record changes nothing; tests draw a held, a cleared, a stale and an unreadable record on each surface, and that the hook reaches no network."
refines: [iss-2610241228359748]
resolution: "abcd update and update --check record a release whose plugin catalogue is behind it in ~/.abcd.noindex/release-held and remove the record once the catalogue names the release or is past it; for a day, while it names the newest release installed or a later one and no plugin copy from abcd's marketplace stands at it, the session-start line, the board, ahoy and --version say the binary on the command path and the plugin copies from abcd's marketplace wait for the catalogue, say how long ago it was read and that abcd update --check looks again, in place of naming abcd update as the step; update --check reads the catalogue again where only the binary on the command path is behind and a hold is on record; any other record changes nothing, and the hook reaches no network"
impact: fix
resolved_by:
  commit: "257bb3f09f67e952375139560ddb0d3628571645"
---

While a release is held, abcd still sends the person to abcd update. A release whose plugin catalogue does not name it yet is held by abcd update, correctly, and the plugin copy stays behind the binary. The session-start line, the board, ahoy and abcd --version all compare the installed copies alone, so each says the plugin is behind and to run abcd update, which cannot level it until the catalogue names the release: the person runs it, reads that it is held, and is told to run it again at the next session. v0.19.1 was in that state from 17 to 23 Dec 2026 on every machine whose abcd was already v0.19.1; v0.19.0 knows no hold, so a machine on 0.19.0 was not held. The hold is known only while abcd update runs, since the hooks reach no network, and nothing keeps it. Found by the dev account while the v0.19.1 pin was landing.
