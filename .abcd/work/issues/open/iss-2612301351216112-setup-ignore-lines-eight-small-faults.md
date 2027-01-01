---
schema_version: 1
id: "iss-2612301351216112"
slug: "setup-ignore-lines-eight-small-faults"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reviews of the ignore-line change, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/gitignore.go:254"
remedy: "Take each in turn with a test: say which re-included files a rewrite hides; name a second block and clear it; time the preview on a large ignored folder and bound or announce it; count only a line setup can tell is its own towards narrow; read the ignore answer through the bounded runner; say in the hint to run setup again; put a tracked ignore file that is not on disk into the throwaway tree from the index; end a lone carriage return with a line feed alone."
---

Eight small faults in how setup writes and judges the ignore lines. They came in with the change for iss-223, which v0.19.4 ships; the first is also what v0.19.3 does.

1. A rewrite puts abcd's block after the person's ! lines, so files those lines had brought back are hidden again, and neither the question nor the report says so (internal/core/ahoy/gitignore.go, rewrittenIgnore).
2. Two abcd blocks that hold the full line are reported as drift that an unattended run never clears, and nothing names the second block.
3. The preview makes one empty file for each ignored file, up to three times on a terminal run, with nothing on the screen; an interrupt leaves the tree in the temporary folder. Not timed: whether a very large ignored folder makes this slow is unconfirmed.
4. A line for the local folder above the block counts towards a narrow block, whoever wrote it and whatever ! line follows the block, so the line /.abcd/ is not offered again.
5. The ignore question runs under a deadline and reads git's answer with the plain Output call, so on a heavily loaded computer a finished answer can be reported as a failure: a gap where there is none, and an install that ends partial (internal/gitutil/gitignore.go, IgnoredInTree).
6. After a deadline has passed, the hint sends the person to .gitignore and does not say that running setup again may be all it takes.
7. An ignore file that git reads from its index and that is not on the disk (a sparse checkout, a skip-worktree mark) is not in the throwaway tree, so setup says nothing where git lists the files of the local folder.
8. In a file with CRLF line ends whose last line ends in a lone carriage return, the line end added after it leaves two, and git reads one as part of the person's last pattern.
