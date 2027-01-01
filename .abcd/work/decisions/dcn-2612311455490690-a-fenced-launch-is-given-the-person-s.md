---
id: dcn-2612311455490690
slug: a-fenced-launch-is-given-the-person-s
date: 2026-12-31
rule_texts: none
on_auto: true
---
2026-12-31 — A fenced launch is given the person's environment by the same allow-list a walled launch is: the search path, home and account names, shell, terminal, time zone, locale and temporary folder, the certificate settings and the Go build's settings. A launch that signs in with the person's key, print mode on no profile, is also given ANTHROPIC_API_KEY, the one sign-in variable it cannot work without; no other sign-in variable is on the list. A certificate setting is passed on only where every file or folder it names is one that every fenced launch may read, the system's own; otherwise it is left out, and the list of what a launch may read is not widened for it. On macOS a fenced launch's SSL_CERT_FILE is the system's certificate file. A fenced run or interview says once, by name and never with a value, which of the person's variables its agents are not given or are given with another value, the temporary folder aside, so that a build that needs one is told which. Where the person's environment names another address for that key, in ANTHROPIC_BASE_URL, the fenced launch is refused and nothing is started, since abcd does not yet give a fenced launch another address. Reverse by adding a name to the list, or by giving a fenced launch the environment whole again.
