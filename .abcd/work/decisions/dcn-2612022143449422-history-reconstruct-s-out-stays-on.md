---
id: dcn-2612022143449422
slug: history-reconstruct-s-out-stays-on
date: 2026-12-02
---
2026-12-02 — history reconstruct's --out stays on fsutil.OpenRealDir rather than the walk from a root, fsutil.OpenRealDirIn. Grounds: --out is an operand the person names, taken as given outside a checkout and proved level by level from each enclosing checkout's root inside one (gitutil.ProveOperandDir), so there is no single root the walk could start from. OpenRealDir still refuses a link at the leaf and holds its handle to the directory its own lstat saw. The limit this leaves: a level above the leaf that changes after the operand's proof and before the open is not judged again at the open. Reverse: inside a checkout, open --out by a walk from the innermost enclosing checkout's root, and keep OpenRealDir only for an operand outside every checkout.
