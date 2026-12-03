---
id: dcn-2612022143498544
slug: the-transcript-store-s-staging-directory
date: 2026-12-02
---
2026-12-02 — The transcript store's staging directory is opened by its path; only the progress and parts directories below it are opened by the walk from it, fsutil.OpenRealDirIn. Grounds: the staging directory is where the resumable-redaction helpers start, handed to them as a path after history.Resolve and stagingDirReal proved the store chain level by level from its boundary (the checkout's root or the caller's home), and the walk takes its base as given; walking to it as well means threading that boundary through every caller of openParts and openProgress, a wider change than this one. The limit this leaves: a level at or above the staging directory that changes after that proof is not judged again when the walk below it opens. Reverse: pass the store's boundary and the staging directory's path below it to openParts and openProgress, and walk from the boundary.
