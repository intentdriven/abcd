---
id: dcn-2612260116371886
slug: two-kinds-of-build-from-source-carry-a
date: 2026-12-26
door: two-way
risk: low
reverse: "In the version stamp, give a clean build at the tag its count and commit. For a build with no public remote, first settle which commit may be named, and for a shallow clone that cannot count, which figure may be printed. Then drop the scope condition."
files: [".abcd/development/intents/planned/itd-2612161516007424-every-commit-and-pull-request-abcd.md", ".abcd/development/specs/open/spc-2612251258288381-every-commit-and-pull-request-abcd.md"]
on_auto: true
---
2026-12-26 — Three kinds of build from source carry a shorter version label, and there the plan in spc-2612251258288381 stands. A clean build exactly at a release tag names the release alone. A build with no public remote set up names the release with -local. Standing clean on the tag makes no difference to the second case, because without that remote nobody can tell what has been published. A shallow clone gets the same -local form if it cannot work out how many commits follow the tag; if it knows for sure that the number is zero, it is named as a full clone would be. Criterion 12 of itd-2612161516007424 and dcn-2612251128177365 give release, count and commit for every build from source; these cases are the exception, and the intent holds them as a scope condition (cond-2612260116312740). Grounds: a clean build made right at the tag holds exactly what the release holds, so its count would be zero and its commit would only repeat the tag's. Without a public remote there is no way to tell which commits are public, so none is safe to name, since it could point to a security repair that has not been published yet. A shallow clone that cannot tell how many commits there are gets no figure either, because whatever number it printed might be wrong.
