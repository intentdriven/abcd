---
id: dcn-2612251644181725
slug: the-warning-about-an-unpublished-private
date: 2026-12-25
door: two-way
risk: low
reverse: "warn only while no release holds the fix, in spc-2612251258288381 and internal/core/embargo"
files: [".abcd/development/specs/open/spc-2612251258288381-every-commit-and-pull-request-abcd.md"]
on_auto: true
---
2026-12-25 — abcd warns about a private fix for as long as its advisory is open, neither published nor closed. Criterion 9 of itd-2612161516007424 asks for less, a warning while the fix has no release. The wider rule includes all of that on purpose, because putting out a release does not make the report behind it public.
