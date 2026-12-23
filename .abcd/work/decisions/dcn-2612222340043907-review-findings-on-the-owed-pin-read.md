---
id: dcn-2612222340043907
slug: review-findings-on-the-owed-pin-read
date: 2026-12-22
door: two-way
risk: low
reverse: "Read the four files in one cat-file --batch, or keep the answer keyed on origin/HEAD's commit and the release tags; raise maxPinCandidates in internal/core/claim/pinowed.go; ask merge-base whether the default branch holds the one tag about to be named"
files: ["internal/core/claim/pinowed.go"]
on_auto: true
---
2026-12-22 — Four review findings on the owed-pin read (iss-2612222305158750) are kept as they are. First, in a repository that publishes a plugin archive the read starts four git processes at every prompt, and usually six while a pin is owed, also after the line was shown in that session: 30 runs of all six took 86 ms at the median, 123 ms at the ninetieth percentile and 160 ms at most, on 16 cores at a load of about 25, inside the third of the prompt's remaining time it may take, and a read that runs out loses only its own line. Second, twenty dated and untagged headings later than every tagged release leave the tagged ones unasked: writing them takes a change on the default branch, whose author could as easily edit the catalogue itself, so a larger count buys nothing. Third, a tag is taken to name a release by its own name, wherever it points: someone who may push tags can have a release that is dated and still being cut said to be tagged, for as long as the cut lasts. The line then asks for the pin once the release is published, and `abcd launch pin` checks what is published against a render of the tagged tree, so the line changes nothing about what can be pinned; placing the tag on the branch would take the history walk this read was rid of. Fourth, a tag that git finds under a release's name and stores under another (refs/tags/refs/tags/v1.11.0, or V1.11.0 where the file system ignores case) no longer names that release, but costs one more git process at each prompt while the release is being cut; it can take only this line, at a prompt that is short of time. Batching the reads, or keeping the answer per fetched head, is the change to make if the cost is ever seen at a prompt.
