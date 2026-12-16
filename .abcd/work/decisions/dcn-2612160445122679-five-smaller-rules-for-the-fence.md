---
id: dcn-2612160445122679
slug: five-smaller-rules-for-the-fence
date: 2026-12-16
door: two-way
risk: low
reverse: "Record a decision that replaces this one, and change the sandbox spec's steps that cite it."
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"]
on_auto: true
---
2026-12-16 — Five smaller rules for the fence (itd-2610161621364075), from the second review of its plan. (1) The trial launch also tries a write that must fail inside a folder it may write, since that is the kind of rule that keeps the git pointers and a profile's settings out of reach. (2) The system folders a launch may read are named one by one, and `/Library` and the package manager's prefix are narrowed to the parts that hold programs. (3) The short temporary folder has a random name and mode 0700, is made by one mkdir that fails where the name is taken, and holds an owner file the launch cannot write, which names the run, the process and its start time, so a later cleanup removes only what no live process owns. (4) The bound on the socket's folder keeps one byte back on macOS as on Linux: 81, for a home of up to 48 bytes. A 104-byte path was bound there by a plain Node program, never by the fence itself; a test at the exact bound may raise it. (5) A login file needs a link count of one, and the hard-link look covers every folder a launch may write, a profile's among them. dcn-2612160516266552 narrows rules 1 and 2.
