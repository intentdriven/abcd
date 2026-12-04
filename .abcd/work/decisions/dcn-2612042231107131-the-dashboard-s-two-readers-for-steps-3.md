---
id: dcn-2612042231107131
slug: the-dashboard-s-two-readers-for-steps-3
date: 2026-12-04
---
2026-12-04 — The dashboard's two readers for steps 3 and 4 (the status line's last payloads, statusline.readLastPayloads over rules.ReadFillRecords, and the newest preview's pre-flight report, launch.readLatestPreview) land unexported, and the share-alone fill writer becomes the test seam rules.WriteFillForTest. Grounds: the reach audit in precheck refuses an exported core function no production code outside its package reaches, and its baseline may only shrink; the readers have no caller until step 11 draws the tiles. Step 11 exports each reader in the change that calls it, a one-word rename. To reverse: export them now and wire a caller in the same change.
