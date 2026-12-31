---
schema_version: 1
id: "iss-2612301623399757"
slug: "install-page-much-shorter-with"
severity: "minor"
category: "documentation"
source: "user-observation"
found_during: "review of the install page, 2026-12-30"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/how-to/install.md"
remedy: "Proposed by the technical facilitator: make the page one short page for the common way, in a few numbered steps that each say where to type, what to type and what then appears, with a screenshot for a step where it helps, followed by a few lines each for the terminal way, updating, removing and what to do when it does not work, held to a length limit by a check. Move everything else to pages of its own behind links, losing nothing on consent, on what is written to the computer or on uninstalling. Give each picture a text for readers who cannot see it, show no personal data in it (no name, home path or account), and make it so that it can be taken again when a screen changes. Move the tests and .abcd/site.json that read the page with the text. Proof: someone who has never used abcd follows the page to a working install without help."
---

The install page is too long and too hard for someone who only wants to install abcd: review it, make it much shorter and clearer, and add screenshots that help people who are not experts

Measured in `docs/how-to/install.md` on `main` at 02c2810d29:

- The page is 1,055 lines and 10,564 words long and has no picture. Its one image tag is an example inside a code block.
- Installing the plugin takes two commands, which stand at the top of the `## Plugin` section. That section is about 300 lines long (5-307), and most of the rest of it is about the download and its cache, the hooks, signatures, file permissions and which folder abcd trusts.
- The first sentence offers three ways (plugin, binary, building) and does not say which suits whom. The page uses the words agent harness, binary, marketplace and scope without saying what any of them means.
- Beside the install commands, nothing says where to type them (in the agent's session or in a terminal), what appears when they have worked, or what to do next.
- Much of the page is about something other than installing: abcd's own folder, the status line, session names, where transcripts are kept, content filters, what adopting a repository commits, the README parts, live brief sessions, and a `## Build` section of contributor commands.
- No main heading covers updating abcd or removing it. The one instruction about removing abcd sits inside the status line section, and no line says how to remove the plugin itself.

What holds the page today, for whoever builds this:

- `internal/core/launch/installguide_test.go`: the page, and `README.md`, carry the marketplace add, plugin install and `/plugin update abcd` lines.
- `internal/core/site/installsurface_test.go`: the page's two release-download command blocks are exactly the plain and the hardened form, each added flag has a bullet, and the home page's install tabs are built from the headings under `## CLI`. `internal/core/site/installoneliner_run_test.go` runs the two blocks.
- `internal/core/lint/preflightgates_test.go`: the page names every preflight gate, in its `## Build` section. If that section moves, the test's list of files moves with it.
- `internal/abcdhome/repair_surfaces_test.go`: the page carries the folder repair command byte for byte.
- `internal/surface/cli/bootstrap_test.go`: the page gives the one-time PATH setup in its quoted form, says what the plugin root is, and names the route that needs none.
- `.abcd/site.json` composes the home page's install chapter from this page with the `install` layout. It reads the headings `Plugin`, `CLI` and `Afterwards` by name, and the site build fails without `## CLI`.
- adr-47 decision 2: every picture is a committed asset under `docs/assets/img/`, referenced from a docs page. iss-2608220750024303 holds the open point on whether that decision covers alternative text.

Related records:

- iss-2612251105227588 asks for the status line, the README parts and live brief sessions to get pages of their own. That is one part of this record, which holds the whole. Whoever ships this resolves that one too and gives the credit it asks for.
- iss-2612231730099785: the update line on the page is not a command the host documents, and the first test above pins it.
- iss-2612232247277538: the adoption section describes private visibility only. The fix goes wherever that section goes.
- iss-216 asks for a getting-started page and waits on whether install instructions may name a host.
- iss-2610151422164851, iss-2610251557417359, iss-2610251557502327, iss-2610252214325849 and the drafts itd-2611112036188716 and itd-2611112307407617 point into the page by line number and need re-aiming once lines move. Other open issues name the page without a line number; their fixes go wherever the text they concern goes.

Open, for the product thinker to decide: may this page name the host program? User-facing prose is kept host-agnostic by docs-lint, and the page makes one exception today, on the line that gives the version the plugin needs. A reader who is not an expert needs to know which program to open, and a screenshot of it shows the name in any case.
