# Release 0.19.0 (2026-12-13)

A person sets abcd up in a repository in one short sitting, and it finishes. Setup asks only the questions whose answers it cannot work out for itself, one screen at a time, each in a line with `?` for the whole explanation; it does what each answer allows at once, shows plainly what it changed, and ends either with abcd fully working (its command on the PATH, the status line wired, the commit identity right) or with a numbered list of what still needs the person, each with why, and the one step to take next. Running it again from a source checkout works the same way as from a release. (itd-2610240823055889)

A person whose organisation hands out Vertex AI keys, not Gemini API keys, connects abcd to Gemini with the key they already have. They run `abcd ahoy connect` for a Vertex provider, naming their Google Cloud project and the Gemini model, paste the key once into the keychain, and abcd checks it with one small call to Vertex AI before it writes anything. From then on the judgements and cold-reading roles the person routes to that provider call Gemini on Vertex AI with that key, which goes to Google's Vertex address and nowhere else; the drain's builder and reviewers keep running in their own agent harness, which this key does not reach. (itd-2612081243126597)

The line-by-line record of this release is its section in CHANGELOG.md.
