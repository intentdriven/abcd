---
id: dcn-2612222340043907
slug: review-findings-on-the-owed-pin-read
date: 2026-12-22
door: two-way
risk: low
reverse: "Read the four files in one cat-file --batch, or keep the answer keyed on origin/HEAD's commit and the release tags; raise maxPinCandidates in internal/core/claim/pinowed.go; ask for the tags by exact name with cat-file --batch-check in place of for-each-ref"
files: ["internal/core/claim/pinowed.go"]
on_auto: true
---
2026-12-22 — Three review findings on the owed-pin read (iss-2612222305158750) are kept as they are. First, in a repository that publishes a plugin archive the read starts four or five git processes at every prompt, also after the line was shown in that session: 30 runs of all five took 36 ms at the median, 42 ms at the ninetieth percentile and 115 ms at most, on 16 cores at a load of 19 to 27, inside the third of the prompt's remaining time it may take, and a read that runs out loses only its own line. Second, twenty dated and untagged headings later than every tagged release leave the tagged ones unasked: writing them takes a change on the default branch, whose author could as easily edit the catalogue itself, so a larger count buys nothing. Third, tens of thousands of refs pushed below the name of a release dated and not yet tagged can run the tag listing out of its share, which leaves an owed line for an earlier release unsaid: it costs that line alone, it keeps the real tag from being pushed, which is loud, and it takes tens of thousands of refs where a few hundred used to do. Asking for each name exactly (git cat-file --batch-check on the full names) would close it in as many processes, and is the change to make if it is ever seen. Batching the reads, or keeping the answer per fetched head, is the change to make if the cost is ever seen at a prompt.
