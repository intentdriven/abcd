---
id: dcn-2611290117381858
slug: a-hand-back-note-a-drain-removes-loop
date: 2026-11-29
---
2026-11-29 — A hand-back note a drain removes (loop.removeHandBackNote) is read again and compared byte for byte before it is removed, and the window between that reading and the remove is accepted rather than closed: a drive in another checkout of the repository that renames a newer note for the same issue into the store in that window has it removed unread. Grounds: the two calls are adjacent, the case needs a drive handing back an issue while a typed drain in another checkout of the same repository takes in or clears that issue's note at the same moment, the hand-back is still published on origin as its reservation's tombstone and still shown in every drain's summary, so only the local note is lost and the next hand-back of the issue writes it again, and the command page already says that no lock covers two checkouts and that a later note can be removed unread. Reverse: in loop.removeHandBackNote, rename the note to a name of the remover's own first, compare that file's bytes, and remove it only when they match, linking it back without replacing otherwise.
