---
id: dcn-2612030049218475
slug: abcd-launch-receipts-refuses-a-release
date: 2026-12-03
---
2026-12-03 — abcd launch receipts refuses a release whose commits past the one its receipts name change a path a required gate reads, by the read sets the receipt carry holds each gate to, naming the paths and the carry; the release job's derivation (record-lint --derive-content-sha) is left as it is. Grounds: the release job's released commit is the merge-queue batch tip, which can carry co-batched commits past the release's own merge (iss-355), so holding the receipts to it there would refuse correct releases, while on the release branch before the merge every commit past the reviewed one is the cutter's own. Reverse: drop the comparison from the local check, or move it into the derivation once the release job can name the release's own merge commit.
