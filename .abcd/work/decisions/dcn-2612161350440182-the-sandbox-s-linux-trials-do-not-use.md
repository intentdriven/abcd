---
id: dcn-2612161350440182
slug: the-sandbox-s-linux-trials-do-not-use
date: 2026-12-16
on_auto: true
---
2026-12-16 — The sandbox's Linux trials do not use Docker. The product thinker finds it more than this needs (2026-12-16); the fence stays Anthropic's open-source sandbox runtime, as already decided, and Docker was only a way to reach a Linux system from a Mac. The trials run on a hosted Linux machine, or on one the person owns, when the sandbox build resumes; until then the Linux rows of step 1 of spc-2610161751056096 stand as not run. To undo: run the same rows in a container that permits user namespaces, recording what that container had to allow.
