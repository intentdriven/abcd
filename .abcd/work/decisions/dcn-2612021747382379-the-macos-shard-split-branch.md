---
id: dcn-2612021747382379
slug: the-macos-shard-split-branch
date: 2026-12-02
---
2026-12-02 — The macOS shard split (branch macshard-1202, iss-2612021244212147) lands before the 3 Dec 01:00 weekly cut only if a ci.yml run dispatched on its branch after the v0.18.0 tag passes every macOS shard, and its preflight passes, by 23:30 GMT; otherwise it lands after the cut, and the cut runs on the four-shard layout. Grounds: the split's concurrency setting (queue: max) is documented by GitHub but no hosted run has exercised it, pull requests and merge-queue entries skip the macOS suite, so the first run of the new layout would otherwise be the cut itself, and a refused key fails every suite run at start; the split saves time (about 40 minutes a cut), it fixes no defect a cut needs. The dispatch waits for the tag because v0.18.0's re-run shards need the same five macOS runners; the repository is public, so the run costs nothing. Reverse: land the split without the dispatched run, or hold it past the cut whatever the run says.
