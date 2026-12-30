---
schema_version: 1
id: "iss-2612301518431885"
slug: "inbox-promote-leaves-a-broken-address"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "promoting an inbox report into the ledger"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/report/inbox.go"
remedy: "In captureRequest, withhold a whole address or owner/name reference that names the sender instead of rewriting part of it: leave it out of the evidence, say that an address naming the sender was withheld and is in the report under its id, use a phrase that cannot read as an address where prose held one, and keep every other address as written. Test: promote a report from sender acme-secret whose evidence and prose hold https://github.com/acme-owner/acme-secret/pull/92, acme-owner/acme-secret and one unrelated address; the capture holds neither name nor owner and no address with the stand-in words in it, says one was withheld beside the report id, and keeps the unrelated address unchanged. Test too a sender named for a common word, such as cli: the address naming it is withheld whole, and the word stays where prose uses it as a word."
---

inbox promote leaves a broken address where it withholds the sender name

`abcd inbox promote` keeps the sending repository name out of the issue it files. `captureRequest` in `internal/core/report/inbox.go` runs `nameScrubber` over the title, the prose, the proposed remedy, the abcd version, the surface and each evidence entry. Where the name ends a forge address (`host/owner/name`), the match drops the owner with the name, keeps the host, writes the words `a managed repository` in their place and leaves the rest of the address. An evidence address of the form `https://host/owner/name/pull/N` is therefore filed as `https://host/a managed repository/pull/N`, which holds spaces, leads nowhere and has to be repaired by hand.

Withholding the name is intended. A promotion is a record abcd writes by itself, so the promise of itd-2609221656361680 binds it (dcn-2612301541276950): it carries the root-commit key and a generic description, and no sender name. Breaking an address is no part of that. Keeping the address at promotion because the repository is public would go against the promise and would need a visibility lookup, so the remedy withholds it whole.

Seen twice: iss-2612301355231932 was filed with such an address and repaired by hand before it was committed, and iss-2610180913341869 still holds `https://github.com/a managed repository/pull/1`. The latter also shows a bare `owner/name` reference keeping its owner: with no host in front, the match takes the name alone.

`TestACommonWordNameIsNotScrubbedAsAWord` in `internal/core/report/inbox_test.go` expects the stand-in words inside a scrubbed forge address, so the fix changes that expectation. `TestNameScrubberCatchesSpellingVariants` in the same file expects them in scrubbed addresses too, so the fix may change it as well.

iss-2609240133237651 asks a neighbouring question about the same function, whether a common-word name may stay in the prose. It does not cover the broken address.
