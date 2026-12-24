---
schema_version: 1
id: "iss-2612230849023507"
slug: "when-an-incoming-commit-turns-a-file"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/checkoutff.go"
remedy: "In ffReadAround treat syscall.ENOTDIR as a missing file, as the submodule reader already does. A tracked link leading outside the checkout, replaced by a folder, may fail the same read with another error; treat that as missing for such a link only. Test: add a clean file-to-folder change, and that symlink-to-folder change, to the fast-forward's table of cases that must move."
---

When an incoming commit turns a file into a folder of the same name, a drive cannot fast-forward a clean checkout: it refuses to start, or ends between lanes, with 'not a directory'. Just before the merge, ffReadAround (checkoutff.go) runs Lstat on every path the commits add and tolerates only a missing file. For a new path a/b while file a still stands, the error is a different one, so git is never asked to merge. The message tells the person to check git status and settle it, although nothing was changed. Every later start refuses until they fast-forward by hand. This commit shape is rare. A test showed the error, and a plain fast-forward merge of the same checkout succeeded. The symlink-to-folder case was not tested.
