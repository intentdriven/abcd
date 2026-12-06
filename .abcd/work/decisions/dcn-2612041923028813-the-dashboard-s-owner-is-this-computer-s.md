---
id: dcn-2612041923028813
slug: the-dashboard-s-owner-is-this-computer-s
date: 2026-12-04
---
2026-12-04 — The dashboard's owner is this computer's own Tailscale user as the status Tailscale reports when the dashboard starts: its numeric user id, read once by start and handed to the server over the config pipe, kept for the run. A device is the owner's only when the lookup's user profile id equals it; a tagged computer, a status or lookup naming no readable id, or a node whose own user field contradicts its profile makes no device the owner's, and this computer itself, a tagged node and a node shared in are never the owner's. The server marks each device it records as the owner's or not, and dashboard status reads that mark without asking Tailscale, and says when this computer's user could not be read. Grounds: decision 94 and D22 need the check to fail closed and never rest on a login name; reading once at start keeps every lookup to the one command the gate already runs. To reverse: have the server read the status on each owner check instead, or drop the owner_known line from status; a Tailscale account switch while it runs needs a stop and start until then.
