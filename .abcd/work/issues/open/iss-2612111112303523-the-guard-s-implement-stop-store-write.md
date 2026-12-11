---
schema_version: 1
id: "iss-2612111112303523"
slug: "the-guard-s-implement-stop-store-write"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "removing a reviewer's stray empty folder"
origin: researcher-authored
production_mode: hand-written
remedy: "Limit the change to the over-refusal of an empty stray folder: a removal target whose last component is .abcd.noindex, that is empty and is not the account's own home folder (resolved as the allow-store rule resolves its directories with inAnyFolded in internal/core/guard/allowonce.go, not by name as the facilitator-store rule matches its file), is allowed; a target that is missing, or that the guard cannot read to show it is empty, stays refused. Two rules refuse that target by the same test, isHomeFolder, which compares the last component alone: implement-stop-store-write (stopStoreUse in internal/core/guard/allowonce.go) and facilitator-store-write (facilitatorStoreUse in internal/core/guard/facilitatorstore.go); change both, or the second still refuses the removal. Keep every by-name match as it stands: the stop file and the person's stop directory stay refused wherever they stand, since the shared folder is the person's choice, and the home stop file, the shared-folder setting and the person's settings file stay refused directly in any folder of that name. Add tests that removing an empty .abcd.noindex folder under a temporary directory is allowed under both rules, that removing a missing or unreadable one is still refused, that removing the account's own home folder is still refused, and that writing or removing the stop file, the stop directory and the shared-folder setting outside the home folder is still refused."
---

The guard's implement-stop-store-write rule refused the removal of a stray empty .abcd.noindex folder that a reviewer agent made by mistake under the host tool's temporary directory, as if removing it lifted a stop, and facilitator-store-write refuses the same removal by the same test: both refuse a removal target whose last component is .abcd.noindex, wherever it stands, rather than only the account's own home folder (isHomeFolder compares the last component alone, so removing an ordinary file inside such a folder under a temporary directory is not refused, while a person's stop file and stop directory are refused by name anywhere, and the home stop file, the shared-folder setting and the settings file directly inside any folder of that name). A stray empty folder of that name elsewhere cannot be removed by an agent, and its refusal names the wrong act.
