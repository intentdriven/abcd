---
id: dcn-2612021754185609
slug: a-device-someone-else-shares-into-the
date: 2026-12-02
---
2026-12-02 — A device someone else shares into the person's Tailscale network does not open the dashboard (itd-2610032150577708, its first open question; spc-2610040741034208 step 1, TestASharedInNodeIsRefused): the gate refuses it at the connection and sends it no byte, keeping the safe default of dcn-2610050000000002. Decided while the product thinker is away, and theirs to reverse. Grounds: decision 4 lets in the person's own devices; a shared-in device belongs to the person who shared it and appears in the tailnet as theirs, so letting it in would show the project to that person; and refusing it takes away nothing the person asked for. Reverse: let a shared-in node through the gate in step 1 and drop TestASharedInNodeIsRefused, which shows the project to whoever shared the device.
