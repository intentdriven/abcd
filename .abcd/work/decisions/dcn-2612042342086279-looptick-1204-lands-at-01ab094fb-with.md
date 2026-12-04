---
id: dcn-2612042342086279
slug: looptick-1204-lands-at-01ab094fb-with
date: 2026-12-04
---
2026-12-04 — looptick-1204 lands at 01ab094fb with two review findings deferred to the follow-up branch that adds the cache eviction test: internal/gitutil/repokey.go:126 (low) keys on resolved paths and owner uids rather than the identity of the git directory, so a listing won by a same-account swap of .git between the two key reads outlives the swap; trackedkept.go:92 (nitpick) detects a split index by the shared file's presence rather than the index's link extension. Grounds: the security review found no consumer that turns a wrong listing into a read or a write, the race needs a same-account writer, and moving the frozen head would void its receipt and queued preflight. The follow-up keys on the git directory's device and inode and refuses a key when the index carries a link extension. Reverse by folding both into looptick-1204 before it lands, at the cost of a new full pair and preflight.
