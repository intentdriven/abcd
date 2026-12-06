---
id: dcn-2612051143117151
slug: the-brief-session-page-s-exported-glide
date: 2026-12-05
---
2026-12-05 — The brief session page's exported glide function trusts the duration its caller passes. abcd ships the fog branch with it as it stands, and adds the guard (a finite, positive duration, or else an instant jump) in the session settings panel change, which next touches scroll speed. Grounds: the security review of the fog's second round at ac63a78d3 found every caller today passes a value from the clamped speed table, so no route reaches a bad duration. Folding the guard in now would reset a pair that has passed. Reverse by adding the guard to the fog branch before it lands, if a new caller appears first.
