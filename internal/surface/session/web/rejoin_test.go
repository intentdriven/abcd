package web

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/session"
)

// iss-2612230851076274: a member's edits on their way when the connection
// dropped were never sent again, so the relay's log lacked them and every
// later edit of that page waited, unseen, on the other pages. These tests run
// the page's own send and receive code over the vendored Yjs, against a relay
// that orders its messages as the real one does.

// bundleImport imports names from the vendored bundle, copied where node
// reads it as a module.
func bundleImport(t *testing.T, names string) string {
	t.Helper()
	raw, err := assets.ReadFile("vendor/collab.js")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "collab.mjs")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return `import { ` + names + ` } from "` + (&url.URL{Scheme: "file", Path: path}).String() + "\";\n"
}

// syncFunctions are the functions of session.js a page of the harness runs.
var syncFunctions = []string{
	"socketOpen", "sendJSON", "sendBinary", "openSocket", "afterOpen", "proceed", "socketClosed",
	"receive", "forgedUpdate", "admitUpdate", "noteRefused", "settlePending", "noteUnattributed",
	"onJoined", "onSynced", "becomeMember", "onRoster", "onError", "plainError", "creditedTo",
	"keepRejoin", "forgetRejoin", "keepRecent", "resendRecent", "sendUnheld", "sendMerged",
	"clocksOf", "carried",
}

// syncState are the names of session.js's top-level declarations a page of the
// harness keeps as its own.
var syncState = []string{
	"held", "rosterSeen", "unattributed", "refusedFrom", "ws", "retries", "retryTimer", "outbox",
	"unheld", "replayed", "replayDone", "recentUpdates", "resendTimer", "RESEND_WINDOW", "quietClose",
}

// relayHarness is two or more pages and one relay. A page's socket can be made
// to lose what it sends, as a connection that has dropped unnoticed does.
func relayHarness(t *testing.T) string {
	t.Helper()
	js := pageScript(t)
	var page strings.Builder
	for _, name := range syncState {
		page.WriteString(regexp.MustCompile(`(?m)^(?:let|const) `+name+` = .*$`).FindString(js) + "\n")
	}
	for _, fn := range syncFunctions {
		// A function the page does not have is left out, so a test fails on
		// what the page does, not on the harness.
		if regexp.MustCompile(`(?m)^(?:async )?function ` + fn + `\(`).MatchString(js) {
			page.WriteString(functionBody(t, js, fn) + "\n")
		}
	}
	onUpdate := regexp.MustCompile(`(?ms)^doc\.on\("update", \(update, origin\) => \{$.*?^\}\);$`).FindString(js)
	if onUpdate == "" {
		t.Fatal("session.js has no update handler")
	}
	page.WriteString(onUpdate + "\n")
	var consts strings.Builder
	for _, c := range []string{"TAG_UPDATE", "TAG_AWARENESS", "TAG_ATTRIBUTED", "TAG_ATTRIBUTED_AWARENESS", "MAX_MESSAGE", "REJOIN_RE", "KEY_REJOIN", "NAME_RE"} {
		consts.WriteString(regexp.MustCompile(`(?m)^const `+c+` = .*$`).FindString(js) + "\n")
	}
	return bundleImport(t, "Y") + consts.String() + `
const LIMIT = ` + strconv.Itoa(session.New(session.Options{}).Limits().MaxMessageBytes) + `;
const queue = [];
function pump() { while (queue.length) queue.shift()(); }
const relay = { log: [], seats: new Map(), conns: new Set(), authors: {}, credits: {}, num: 0, oversize: 0 };
function toPage(sock, data) { queue.push(() => { if (sock.readyState === 1) sock.onmessage({ data }); }); }
function say(sock, msg) { toPage(sock, JSON.stringify(msg)); }
function roster() {
  const participants = [...relay.conns].map((s) => ({ id: "p" + s.seat.num, role: "member", login: s.seat.login }));
  for (const s of relay.conns) say(s, { type: "roster", participants, authors: { ...relay.authors }, clients: { ...relay.credits } });
}
function admitted(sock) {
  relay.conns.add(sock);
  say(sock, { type: "joined", id: "p" + sock.seat.num, role: "member", rejoin: sock.seat.token });
  for (const entry of relay.log) toPage(sock, entry.slice().buffer);
  say(sock, { type: "synced" });
  roster();
}
function relayReceive(sock, data) {
  if (typeof data === "string") {
    const msg = JSON.parse(data);
    if (msg.type === "join") {
      const num = ++relay.num;
      sock.seat = { num, login: msg.name, token: String(num).repeat(22) };
      relay.seats.set(sock.seat.token, sock.seat);
      admitted(sock);
    } else if (msg.type === "rejoin") {
      sock.seat = relay.seats.get(msg.token);
      admitted(sock);
    } else if (msg.type === "register") {
      relay.credits[String(msg.client)] = sock.seat.login;
      roster();
    }
    return;
  }
  // The real relay reads no message over its limit: the connection ends.
  if (data.length > LIMIT) { relay.oversize++; sock.drop(); return; }
  const entry = new Uint8Array(data.length + 4);
  entry[0] = TAG_ATTRIBUTED;
  new DataView(entry.buffer).setUint32(1, sock.seat.num);
  entry.set(data.subarray(1), 5);
  relay.log.push(entry);
  if (!relay.authors[String(sock.seat.num)]) { relay.authors[String(sock.seat.num)] = sock.seat.login; roster(); }
  for (const s of relay.conns) if (s !== sock) toPage(s, entry.slice().buffer);
}
class WebSocket {
  static OPEN = 1;
  constructor() { this.readyState = 1; this.lossy = false; queue.push(() => this.onopen()); }
  send(data) { if (this.lossy) return; const sent = typeof data === "string" ? data : data.slice(); queue.push(() => relayReceive(this, sent)); }
  drop() {
    if (this.readyState !== 1) return;
    this.readyState = 3;
    relay.conns.delete(this);
    queue.push(() => this.onclose({ code: 1006, reason: "" }));
  }
  close() { this.drop(); }
}

function makePage(name) {
  const doc = new Y.Doc({ gc: false });
  const FROM_RELAY = Symbol("relay");
  const WORDS = new Proxy({}, { get: (_, k) => String(k) });
  const session = { relay: "http://relay.invalid", code: "ABC123", name, login: "", role: "", inRoom: false, synced: false,
    everJoined: false, over: false, seeding: false, rejoining: false, verifying: false, roster: [], credits: {}, authors: {} };
  const route = { slug: "acme/brief" };
  const sessionStorage = { setItem() {}, removeItem() {} };
  const warnings = [], timers = [];
  const setTimeout = (f) => timers.push(f);
  const clearTimeout = () => {};
  const warn = (text) => warnings.push(text);
  const toast = warn;
  let rejoinToken = "", githubToken = "", suggestionInFlight = null, suggestTimer = 0, currentPath = "";
  const guestAwareness = new Map();
  const relayCleared = () => true, relayTokenCleared = () => false;
  const setStatus = () => {}, renderAll = () => {}, renderStart = () => {}, renderTop = () => {}, renderSide = () => {};
  const openFile = () => {}, trackDeletions = () => {}, shareAwareness = () => {}, watchMeta = () => {}, endSession = () => {}, admitAwareness = () => {};
` + page.String() + `
  const text = () => doc.getText("t");
  openSocket();
  return {
    warnings,
    socket: () => ws,
    // back runs the page's waiting timers, the reconnect among them.
    back: () => { for (const f of timers.splice(0)) f(); pump(); },
    type: (s) => { text().insert(text().length, s); pump(); },
    erase: (from, n) => { text().delete(from, n); pump(); },
    text: () => text().toString(),
    clientID: doc.clientID,
    state: () => Y.getState(doc.store, doc.clientID),
  };
}
// logged is how many clocks of one client the relay's log holds, counted once
// per entry that carries them.
function logged(client) {
  let n = 0;
  for (const entry of relay.log) {
    for (const s of Y.decodeUpdate(entry.slice(5)).structs) if (s.id.client === client && s.constructor !== Y.Skip) n += s.length;
  }
  return n;
}
`
}

// A member's updates lost with a dropped connection, a deletion and one made
// while disconnected among them, reach the others once the page is back, and
// what the relay already held is not logged again.
func TestAPageBackOnItsConnectionSendsWhatTheReplayLacked(t *testing.T) {
	script := relayHarness(t) + `
const out = {};
const a = makePage("alice"); pump();
const b = makePage("bob"); pump();
a.type("kept. ");
a.socket().lossy = true;
a.type("lost. ");
a.erase(0, 1);
out.before = b.text();
a.socket().drop(); pump();
a.type("offline. ");
a.back();
a.type("again.");
out.a = a.text();
out.b = b.text();
out.logged = logged(a.clientID);
out.state = a.state();
const entries = relay.log.length;
a.socket().drop(); pump();
a.back();
out.resentAfterASecondDrop = relay.log.length - entries;
const late = makePage("carol"); pump();
out.late = late.text();
console.log(JSON.stringify(out));
`
	var out struct {
		Before, A, B, Late                    string
		Logged, State, ResentAfterASecondDrop int
	}
	runPage(t, script, &out)
	const want = "ept. lost. offline. again."
	if out.Before != "kept. " {
		t.Fatalf("premise: the edits on the dropped connection never arrived: %q", out.Before)
	}
	if out.A != want || out.B != want || out.Late != want {
		t.Errorf("after the page is back: its own %q, the other member's %q, a newcomer's %q; want %q", out.A, out.B, out.Late, want)
	}
	if out.Logged != out.State {
		t.Errorf("the relay's log holds %d of the page's clocks, the page wrote %d: what it held was sent again, or something is missing", out.Logged, out.State)
	}
	if out.ResentAfterASecondDrop != 0 {
		t.Errorf("a second drop with nothing lost logged %d more updates", out.ResentAfterASecondDrop)
	}
}

// More lost than one message holds goes in several, each under the relay's
// limit, which the page's constant is.
func TestWhatAPageSendsAgainFitsTheRelaysMessages(t *testing.T) {
	script := relayHarness(t) + `
const out = {};
const a = makePage("alice"); pump();
const b = makePage("bob"); pump();
a.socket().lossy = true;
for (let i = 0; i < 6; i++) a.type(String(i).repeat(100000));
a.socket().drop(); pump();
const entries = relay.log.length;
a.back();
out.sent = relay.log.length - entries;
out.length = b.text().length;
out.oversize = relay.oversize;
out.limit = typeof MAX_MESSAGE === "number" ? MAX_MESSAGE : 0;
console.log(JSON.stringify(out));
`
	var out struct{ Sent, Length, Oversize, Limit int }
	runPage(t, script, &out)
	if out.Length != 600000 || out.Oversize != 0 || out.Sent < 3 {
		t.Errorf("600000 characters lost: the other member has %d, in %d messages, %d over the limit", out.Length, out.Sent, out.Oversize)
	}
	if want := session.New(session.Options{}).Limits().MaxMessageBytes; out.Limit != want {
		t.Errorf("MAX_MESSAGE is %d, the relay's message limit %d", out.Limit, want)
	}
}

// A paste past what one message holds is refused in the editor, so it never
// stands in the page and nowhere else.
func TestAPasteTooLargeForOneMessageIsRefused(t *testing.T) {
	js := pageScript(t)
	var refuse, filter strings.Builder
	if m := regexp.MustCompile(`(?m)^const MAX_PASTE = .*;$`).FindString(js); m != "" {
		refuse.WriteString(m + "\n" + functionBody(t, js, "utf8Length") + "\n" + functionBody(t, js, "refuseBigEdit") + "\n")
		filter.WriteString("EditorState.transactionFilter.of(refuseBigEdit)")
	}
	script := bundleImport(t, "EditorState") + `
const WORDS = new Proxy({}, { get: (_, k) => String(k) });
const toasts = [];
function toast(t) { toasts.push(t); }
` + refuse.String() + `
const state = EditorState.create({ doc: "", extensions: [` + filter.String() + `] });
const after = (text, userEvent) => state.update({ changes: { from: 0, insert: text }, userEvent }).newDoc.length;
const out = {
  small: after("x".repeat(100000), "input.paste"),
  large: after("x".repeat(300000), "input.paste"),
  drop: after("x".repeat(300000), "input.drop"),
  wide: after("\u20ac".repeat(100000), "input.paste"),
  remote: after("x".repeat(300000)),
  toasts,
};
console.log(JSON.stringify(out));
`
	var out struct {
		Small, Large, Drop, Wide, Remote int
		Toasts                           []string
	}
	runPage(t, script, &out)
	if out.Small != 100000 || out.Remote != 300000 {
		t.Errorf("a paste of 100000 bytes left %d, a change from another page %d: want both taken", out.Small, out.Remote)
	}
	if out.Large != 0 || out.Drop != 0 || out.Wide != 0 {
		t.Errorf("a paste, a drop and a paste of three-byte characters past the message limit left %d, %d, %d: want each refused", out.Large, out.Drop, out.Wide)
	}
	if !slices.Equal(out.Toasts, []string{"pasteTooBig", "pasteTooBig", "pasteTooBig"}) {
		t.Errorf("the person is told %v", out.Toasts)
	}
	if !strings.Contains(functionBody(t, js, "openFile"), "EditorState.transactionFilter.of(refuseBigEdit)") {
		t.Error("the editor does not take the filter")
	}
}
