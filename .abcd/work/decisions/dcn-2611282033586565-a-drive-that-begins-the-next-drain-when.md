---
id: dcn-2611282033586565
slug: a-drive-that-begins-the-next-drain-when
date: 2026-11-28
---
2026-11-28 — A drive that begins the next drain when one ends (spc-2611251810508418 step 4) takes six choices the spec left open. First, --max is the drive's own cap on lanes opened across every drain it works, with none by default, since a drive is bounded by its --until end and the per-lane estimate. Second, a drain in progress that carries its own cap is driven to that cap, and the drive counts only the lanes it opens itself, not lanes it takes up. Third, skips last for the whole drive. Fourth, no release is taken between two drains. Fifth, the archive copy of an ended state is made for any new drain, not only one a drive begins. Sixth, iss-2611060809475573, about the cap of a drain in progress, is left open though the change makes it moot, because it lies outside this lane's reservation; it is closed in its own change. Each is reversed by restoring the earlier behaviour in drive_series.go and terminal.go: a default cap, the refusal of a differing --max, a skip list reset per drain, a release check between drains, or an archive copy made only for a drive's drains.
