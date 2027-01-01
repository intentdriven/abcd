// Package vertexai is the vertex kind's wire (adr-2612081302311943,
// itd-2612081243126597, spc-2612081304326083 step 4): one client over Vertex
// AI's generateContent protocol, so a person whose organisation hands out
// Vertex API keys reaches Gemini with the key they already have, for abcd's
// single-call steps.
//
// The client is a modelapi.Client and holds the same guarantees every kind
// is held to, through the seam's shared wire (modelapi):
//
//   - the base URL is pinned per provider block (modelapi.ValidateBaseURL),
//     and its path is one of Vertex's two shapes, /v1 (express mode's global
//     address) or /v1/projects/<id>/locations/<loc>; a redirect is never
//     followed (modelapi.NewHTTPClient), so the key and the brief go only
//     where the block says;
//   - the key travels only in the x-goog-api-key header, never as an
//     Authorization header and never as a key query parameter, and no error
//     or result carries it: Vertex's own text (its error, the model version it
//     reports, a block message and the answer itself) is scrubbed of every
//     representation of the key (modelapi.Scrubber) before it reaches either;
//   - the answer is streamed (streamGenerateContent with alt=sse), bounded in
//     size and in time by the seam's limits, and complete only with a finish
//     reason;
//   - a setting the protocol does not take is refused before any call, and an
//     ask the protocol cannot serve (token log probabilities) is refused when
//     the client is built, never emulated.
//
// Google's references for the wire: the streamGenerateContent method
// (docs.cloud.google.com/vertex-ai/generative-ai/docs/reference/rest/v1/projects.locations.publishers.models/streamGenerateContent),
// the GenerateContentResponse and GenerationConfig shapes beside it, the
// express-mode API reference for the x-goog-api-key header, and the error
// envelope of google.aip.dev/193.
//
// It uses the standard library, modelapi and termsafe; it reads no file and
// no credential store: the caller resolves the key by name and hands the
// value in.
package vertexai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	// DefaultFirstByteTimeout, DefaultIdleTimeout and DefaultTotalTimeout are
	// a call's limits when the caller sets none: the same as every other
	// kind's, since a reasoning model's answer is as slow on Vertex.
	DefaultFirstByteTimeout = 5 * time.Minute
	DefaultIdleTimeout      = 2 * time.Minute
	DefaultTotalTimeout     = 30 * time.Minute
	// defaultEventTimeout bounds the time between two events of a stream.
	defaultEventTimeout = 10 * time.Minute
	// errorBodyWait bounds the read of a failed call's body; it must be
	// non-zero, or every error body is cut off at once.
	errorBodyWait = 30 * time.Second
	// MaxResponseBytes bounds a successful answer: a plain body, one event of
	// a stream, and the answer a stream assembles.
	MaxResponseBytes = 4 << 20
	// maxStreamBytes bounds everything a stream may send, its framing and
	// the thought parts a model streams beside its answer included.
	maxStreamBytes = 16 * MaxResponseBytes
	// MaxStopSequences is how many stop sequences Vertex takes
	// (GenerationConfig.stopSequences: "Maximum 5 items in the list").
	MaxStopSequences = 5
)

// prefix starts every error the client returns.
const prefix = "vertexai"

// settingField maps each setting a routing row may set to its
// generationConfig field. model, contents and systemInstruction are the
// adapter's own and are never a setting.
var settingField = map[string]string{
	"frequency_penalty": "frequencyPenalty",
	"max_tokens":        "maxOutputTokens",
	"presence_penalty":  "presencePenalty",
	"seed":              "seed",
	"stop":              "stopSequences",
	"temperature":       "temperature",
	"top_p":             "topP",
}

// AcceptedSettings returns the settings this adapter accepts, sorted: the
// declaration the vertex kind carries on a provider connection, so a setting
// outside it is refused before a step runs. The slice is a copy.
func AcceptedSettings() []string {
	out := make([]string, 0, len(settingField))
	for k := range settingField {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// modelRe is a Vertex publisher model id: it goes into the request path as
// one segment, so it has no '/' and no ':' and does not begin with a dot.
var modelRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// ValidModel reports whether m is a model id a vertex call may name.
func ValidModel(m string) bool { return modelRe.MatchString(m) }

var (
	// projectfulRe is the projectful base path, escaped: a project id or
	// number and a location, each lower case letters, digits and '-'. The
	// strict project-id rule (6 to 30 characters, a letter first) is the
	// setup's, which derives the address; a hand-edited block may hold a
	// project number (dcn-2612100802400449).
	projectfulRe = regexp.MustCompile(`^/v1/projects/[a-z0-9][a-z0-9-]{0,62}/locations/([a-z0-9][a-z0-9-]{0,62})$`)
	// regionalHostRe is a Google regional Vertex host, its region captured.
	regionalHostRe = regexp.MustCompile(`^([a-z0-9-]+)-aiplatform\.googleapis\.com$`)
	// repHostRe is a Google multi-region (or other locational) Vertex host,
	// aiplatform.<loc>.rep.googleapis.com, its location captured.
	repHostRe = regexp.MustCompile(`^aiplatform\.([a-z0-9-]+)\.rep\.googleapis\.com$`)
)

// globalHost is Vertex's global address.
const globalHost = "aiplatform.googleapis.com"

var (
	// projectIDRe is a Google Cloud project id as a person types it: 6 to 30
	// lower case letters, digits and '-', a letter first and no '-' last. It
	// is the setup's rule; the configuration read admits a project number
	// too (projectfulRe, dcn-2612100802400449).
	projectIDRe = regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`)
	// locationRe is a Vertex location: lower case letters, digits and '-', a
	// letter first and no '-' last, at most 52 characters, so the regional
	// host's first label (the location and "-aiplatform") stays within a DNS
	// label's 63.
	locationRe = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,50}[a-z0-9])?$`)
)

// multiRegions are the locations Vertex serves on a multi-region host of
// their own (aiplatform.<loc>.rep.googleapis.com), not on a regional host.
var multiRegions = []string{"eu", "us"}

// BaseURL is the vertex base address for a project and a location, the one
// place its shape is written (dcn-2612100802393508): Vertex's global host for
// the global location, and the location's regional host otherwise, each with
// the projectful path. It is the setup's derivation, so it holds what the
// person typed to the strict rules: a project id of 6 to 30 lower case
// letters, digits and '-', a letter first and no '-' last, and a location of
// the same alphabet whose regional host is a DNS name. A multi-region
// location is refused, since its host is not the regional shape; its
// refusal names the --base-url route, which the read admits. No refusal
// quotes either value. Whether an API key is taken on this path is not
// verified against Vertex; a live check that finds otherwise changes this
// function and ValidateBaseURL, and no caller.
func BaseURL(project, location string) (string, error) {
	if !projectIDRe.MatchString(project) {
		return "", errors.New("the project id is not 6 to 30 lower case letters, digits and '-', starting with a letter and not ending in '-'")
	}
	if slices.Contains(multiRegions, location) {
		return "", errors.New("the location is a multi-region, which Vertex serves on a host of its own rather than a regional one; " +
			"set it up with --api vertex --base-url https://aiplatform.<us|eu>.rep.googleapis.com/v1/projects/<p>/locations/<loc> " +
			"in place of --project and --location")
	}
	if !locationRe.MatchString(location) {
		return "", errors.New("the location is not a Vertex location: lower case letters, digits and '-', " +
			"starting with a letter, not ending in '-', and at most 52 characters")
	}
	host := globalHost
	if location != "global" {
		host = location + "-" + globalHost
	}
	base := (&url.URL{Scheme: "https", Host: host, Path: "/v1/projects/" + project + "/locations/" + location}).String()
	// What is derived is held to what the read admits, so the setup can
	// never write a block its own read refuses.
	if err := ValidateBaseURL(base); err != nil {
		return "", err
	}
	return base, nil
}

// ValidateBaseURL admits a vertex block's base URL: the shared pin
// (modelapi.ValidateBaseURL), and a path of /v1 or
// /v1/projects/<id>/locations/<loc>, a trailing slash allowed. On a Google
// regional host (<region>-aiplatform.googleapis.com) or multi-region host
// (aiplatform.<loc>.rep.googleapis.com) the host's location must be the
// path's: Vertex processes a call in the host's location whatever location
// the path names, so a mismatch would send the brief somewhere the block does
// not say (dcn-2612100802417790, extended to the multi-region host by
// dcn-2612101103418448). A gateway's host is left alone. Every host is
// plain ASCII and ends in at most one dot (dcn-2612100943131469). The
// refusal never quotes the URL, which may carry a secret.
func ValidateBaseURL(raw string) error {
	if err := modelapi.ValidateBaseURL(raw); err != nil {
		return err
	}
	u, _ := url.Parse(raw)
	host, err := dialledHost(u)
	if err != nil {
		return err
	}
	p := strings.TrimSuffix(u.EscapedPath(), "/")
	if p == "/v1" {
		return nil
	}
	m := projectfulRe.FindStringSubmatch(p)
	if m == nil {
		return errors.New("base_url's path is neither /v1 nor /v1/projects/<project>/locations/<location>, the two shapes a vertex block takes")
	}
	for _, re := range []*regexp.Regexp{regionalHostRe, repHostRe} {
		if r := re.FindStringSubmatch(host); r != nil && r[1] != m[1] {
			return errors.New("base_url's regional or multi-region host and its path's location differ; Vertex would process the call in the host's location, so the two must name the same location")
		}
	}
	return nil
}

// dialledHost is the host u is dialled at, in lower case and without the one
// trailing dot a fully qualified host may have.
func dialledHost(u *url.URL) (string, error) {
	// The host is judged in the form it is dialled in. A host outside ASCII
	// is refused: net/http maps it (an ideographic full stop becomes a dot)
	// before it dials, so the regional check below would read one host and
	// the call reach another. A fully qualified host (one trailing dot) names
	// the same host, and TLS verification trims the dot, so it is matched
	// without it; a host still ending in a dot after that has an empty label,
	// which no call can reach, and is refused here rather than at the call.
	hostname := u.Hostname()
	for i := 0; i < len(hostname); i++ {
		if hostname[i] >= utf8.RuneSelf {
			return "", errors.New("base_url's host is not plain ASCII; write an internationalised host in its xn-- form")
		}
	}
	host := strings.TrimSuffix(strings.ToLower(hostname), ".")
	if host == "" || strings.HasSuffix(host, ".") {
		return "", errors.New("base_url's host ends in an empty label (more than one trailing dot)")
	}
	return host, nil
}

// GoogleHost reports whether raw, a vertex block's base URL, is at one of
// Google's own hosts for Vertex: global, regional or multi-region. Any other host
// is a gateway's, and so is one whose host ValidateBaseURL would
// refuse.
func GoogleHost(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host, err := dialledHost(u)
	return err == nil && (host == globalHost || regionalHostRe.MatchString(host) || repHostRe.MatchString(host))
}

// Client is one vertex provider connection. It holds the key; it never
// prints it.
type Client struct {
	base     *url.URL
	host     string
	key      string
	scrubber modelapi.Scrubber
	// errs is scrubber for the text of an error: it also withholds the
	// project (withoutProject). An answer's own text never goes through it.
	errs modelapi.Scrubber
	// project matches the project the base address names, nil where it names
	// none.
	project *regexp.Regexp
	timeout time.Duration // the total cap
	// firstByte bounds the wait for the answer's first byte, idle the
	// silence between two reads of it, events the time between two events
	// of a stream, and errorWait the read of a failed call's body.
	firstByte time.Duration
	idle      time.Duration
	events    time.Duration
	errorWait time.Duration
	hc        *http.Client
}

// New returns a client for the vertex address baseURL (ValidateBaseURL),
// sending key in x-goog-api-key; an empty key sends none, for a gateway on
// this machine that needs none. A log-probability ask is refused: Vertex
// serves none on the models abcd routes to, and none is emulated.
func New(baseURL, key string, opts ...modelapi.Option) (*Client, error) {
	if err := ValidateBaseURL(baseURL); err != nil {
		return nil, err
	}
	o := modelapi.Collect(opts...)
	if o.TopLogprobs > 0 || o.Sink != nil {
		return nil, errors.New(prefix + ": token log probabilities are not served on the vertex kind; the ask is refused, not emulated")
	}
	u, _ := url.Parse(baseURL)
	// net/http matches localhost in lower case alone when it decides not to
	// proxy a call, so LOCALHOST is spelt in lower case (as openaiapi does).
	if strings.EqualFold(u.Hostname(), "localhost") {
		u.Host = strings.ToLower(u.Host)
	}
	c := &Client{
		base:      u,
		host:      u.Host,
		key:       key,
		scrubber:  modelapi.NewScrubber(key),
		errs:      modelapi.NewScrubber(key).WithText(func(t string) string { return withoutProject(t, u.Path) }),
		project:   ownProject(u.Path),
		timeout:   DefaultTotalTimeout,
		firstByte: DefaultFirstByteTimeout,
		idle:      DefaultIdleTimeout,
		events:    defaultEventTimeout,
		errorWait: errorBodyWait,
		hc:        modelapi.NewHTTPClient(),
	}
	if o.Total > 0 {
		c.timeout = o.Total
	}
	if o.FirstByte > 0 {
		c.firstByte = o.FirstByte
	}
	if o.Idle > 0 {
		c.idle = o.Idle
	}
	return c, nil
}

// callURL is the address one call goes to: the publisher model's
// streamGenerateContent under the pinned base, asking for server-sent
// events. Only the path below the base and the query are set here; the
// scheme, host and port are the block's own.
func callURL(base *url.URL, model string) string {
	d := *base
	escaped := strings.TrimSuffix(base.EscapedPath(), "/") + "/publishers/google/models/" + url.PathEscape(model) + ":streamGenerateContent"
	p, err := url.PathUnescape(escaped)
	if err != nil {
		p = escaped
	}
	d.Path, d.RawPath = p, escaped
	d.RawQuery = "alt=sse"
	return d.String()
}

// Complete sends one brief and returns the answer the contract admits. The
// request is refused before any call when it names no model, a model that is
// not a plain id, or a setting the protocol does not take. contract is the
// output contract the host sub-agent's payload is judged by; nil admits any
// answer (a verification call). It offers the model no tool; Converse
// (converse.go) does.
func (c *Client) Complete(ctx context.Context, req modelapi.Request, contract func([]byte) error) (modelapi.Result, error) {
	// A refusal here is made before any request, and is marked so: a spending
	// ledger charges it nothing.
	body, err := render(req)
	if err != nil {
		return modelapi.Result{}, modelapi.RefusedBeforeCall(modelapi.OwnWords(err))
	}
	var a assembled
	if err := c.exchange(ctx, req.Model, body, &a); err != nil {
		return modelapi.Result{}, err
	}
	return c.admit(&a, req.Model, contract)
}

// exchange sends one request body to model and reads the answer into a, under
// the call's limits.
func (c *Client) exchange(ctx context.Context, model string, body []byte, a *assembled) error {
	l := modelapi.StartLimits(ctx, c.timeout, c.idle)
	defer l.Stop()
	l.Send(c.firstByte)
	httpReq, err := http.NewRequestWithContext(l.Context(), http.MethodPost, callURL(c.base, model), bytes.NewReader(body))
	if err != nil {
		return modelapi.RefusedBeforeCall(modelapi.OwnWords(c.fail("the request could not be built")))
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream, application/json")
	if c.key != "" {
		httpReq.Header.Set("x-goog-api-key", c.key)
	}
	resp, err := c.hc.Do(httpReq)
	if err != nil {
		return c.wire().CallError(l, err)
	}
	defer resp.Body.Close()
	live := l.Body(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return c.failedStatus(l, resp)
	}
	if modelapi.EventStream(resp.Header.Get("Content-Type")) {
		return c.readSSE(l, live, a)
	}
	return c.readJSON(l, live, a)
}

// failedStatus reports a non-200 answer: the seam's wording of the status
// and Vertex's own error.message, scrubbed (modelapi.Wire.FailedStatus),
// with the hint for the status appended to that finished message, never
// passed through the prefix a second time.
func (c *Client) failedStatus(l *modelapi.Limits, resp *http.Response) error {
	// The read is handed the body only where it arrived whole.
	var whole, usage bool
	_, invalid, err := c.wire().FailedStatusRead(l, resp, func(raw []byte) bool {
		whole, usage = true, bytes.Contains(raw, []byte("usageMetadata"))
		return keyInvalid(string(raw))
	})
	keyRefused := keyRefusal(resp.StatusCode, invalid)
	msg := err
	if h := hint(resp.StatusCode, keyRefused); h != "" {
		msg = errors.New(err.Error() + "; " + h)
	}
	out := modelapi.WithStatus(resp.StatusCode, keyRefused, msg)
	// The service's own reason, as the wire read it, stays with the status.
	refusal := out.(*modelapi.StatusError)
	refusal.Whole, refusal.Usage = whole, usage
	if st, ok := modelapi.Status(err); ok {
		refusal.Said = st.Said
	}
	return out
}

var (
	projectPath   = regexp.MustCompile(`(?i)projects/[^/\s"'<>),;\]]+`)
	projectNumber = regexp.MustCompile(`(?i)(project_number(?:["']?\s*[:=]\s*["']?|%3A|%3D))[0-9]+`)
	// projectToken is the word project or projects, where the prose scan starts.
	projectToken = regexp.MustCompile(`(?i)\bprojects?\b`)
	// valueToken is one word of an id, a number or plain text.
	valueToken = regexp.MustCompile(`^[a-z0-9]+(?:[_.-][a-z0-9]+)*`)
	// sentenceEnd ends the span in which a long number after project is withheld.
	sentenceEnd = regexp.MustCompile(`[.!?](?:\s|$)|\n`)
	longNumber  = regexp.MustCompile(`[0-9]{5,}`)
	// projectEncoded is a project said percent-encoded, once or twice:
	// projects%2F<id>, project%3D<id>, projects%252F<id>.
	projectEncoded = regexp.MustCompile(`(?i)(projects?(?:%2F|%3D|%3A|%252F|%253D|%253A))[a-z0-9_.~-]+`)
	// projectKeyed is a JSON member Google keys to the project, quoted or not.
	projectKeyed = regexp.MustCompile(`(?i)("(?:containerInfo|project|projectNumber|projectId|project_number|project_id)"\s*:\s*\\?"?)[^"\\,}\]\s]+`)
	projectParam = regexp.MustCompile(`(?i)([?&]project=)[^&\s"']+`)
	projectID    = regexp.MustCompile(`(?i)(project_id["']?\s*[:=]\s*\\?["']?)[^\s"',;)&\\]+`)
	basePath     = regexp.MustCompile(`/projects/([^/]+)`)

	// projectMember is a name that holds a project, in env, query and keyed
	// forms (GOOGLE_CLOUD_PROJECT=X, quota_project=X, userProject=X, a quoted or
	// backslash-quoted member), and the value it is given.
	projectMember = regexp.MustCompile(`(?i)((?:[a-z0-9_]*project[a-z0-9_]*|container_?info)\\*["']?\s*[:=]\s*\\*["']?)([^\s"',;)&\\}\]\[]+)`)
	// projectList is the members that hold a list of projects, to its end.
	projectList = regexp.MustCompile(`(?i)(project_?ids\\*["']?\s*:\s*\[)[^\]]*`)
	// projectLegacyPath is the console's /project/<id>/ path.
	projectLegacyPath = regexp.MustCompile(`(?i)(/project/)[^/\s"'<>),;\]]+`)
	// Service-agent and service-account addresses carry a project number or
	// id; the @ may be percent-encoded.
	agentNumber = regexp.MustCompile(`(?i)\bservice-[0-9]+(@|%40|%2540)`)
	// numberAccount is any address whose local part starts with a number, before
	// a gserviceaccount.com domain: N@cloudservices, N-compute@developer,
	// N@cloudbuild.
	numberAccount = regexp.MustCompile(`(?i)\b[0-9]+((?:-[a-z0-9]+)?(?:@|%40|%2540)(?:[a-z0-9-]+\.)*gserviceaccount\.com)`)
	iamAddress    = regexp.MustCompile(`(?i)(@|%40|%2540)[a-z0-9.-]+?(\.iam\.gserviceaccount\.com)`)
	// appspotUser is <id>@appspot..., the id a domain-scoped one too
	// (<id>.example.com@appspot...).
	appspotUser = regexp.MustCompile(`(?i)\b[a-z0-9][a-z0-9.-]*((?:@|%40|%2540)appspot\.gserviceaccount\.com)`)
	// oauthClient is <number>[-<hash>].apps.googleusercontent.com.
	oauthClient = regexp.MustCompile(`(?i)\b[0-9]+(?:-[a-z0-9_]+)?(\.apps\.googleusercontent\.com)`)
	// cloudSQLAgent is p<number>-<hash>@gcp-sa-*.iam.gserviceaccount.com, whole.
	cloudSQLAgent = regexp.MustCompile(`(?i)\bp[0-9]+-[a-z0-9]+(?:@|%40|%2540)(?:[a-z0-9-]+\.)*gcp-sa-[a-z0-9.-]*\.iam\.gserviceaccount\.com`)
	// workloadIdentity is <id>.svc.id.goog with its [namespace/account] member.
	workloadIdentity = regexp.MustCompile(`(?i)\b[a-z0-9][a-z0-9.-]*\.svc\.id\.goog(?:\[[^\]\s]*\])?`)
	// projectObject is a project given as a JSON object, quoted or
	// backslash-quoted: its members that hold an id or a number are withheld.
	projectObject = regexp.MustCompile(`(?i)(\\*"(?:project|containerInfo)\\*"\s*:\s*\{)([^{}]*)(\})`)
	objectMember  = regexp.MustCompile(`(?i)(\\*"[a-z_]*(?:id|number|name)\\*"\s*:\s*\\*"?)[^"\\,}\]\s]+`)
	// hostName is a Google service host, which names what is limited.
	hostName = regexp.MustCompile(`(?i)\.(?:googleapis|google)\.com$`)
	// scopedTail is the :<id> a domain-scoped project carries after its domain.
	scopedTail = regexp.MustCompile(`(?i)^:[a-z0-9]+(?:[_.-][a-z0-9]+)*`)
)

// projectPlain is the plain words that follow "project" in an ordinary
// sentence, which are left as they are.
var projectPlain = map[string]bool{}

func init() {
	// Contractions are listed by their stem (doesn for doesn't), the way the
	// scan reads them.
	for _, w := range strings.Fields(`is was are were has have had does did not no and or in on at to for from by with of the a an
		that which you your this must may can could would should will id number ids name names settings setting configuration
		quota location locations api apis enabled disabled billing permission permissions access owner
		s t cannot cant doesn isn wasn won couldn aren hasn didn needs need requires required exists exist
		be been being if as but when where while it its then so also only still found deleted suspended closed
		limit limits quotas role roles resource resources service services model models
		enable enabling dedupe named called
		ready wrong right correct incorrect set valid invalid missing unknown active inactive available unavailable allowed blocked
		restricted exhausted spent off over under out exceeded reached full empty misconfigured configured linked using unable too
		very now currently already yet never always just really actually probably likely different another other same new old
		ready not-found unreachable down up restricted rejected refused denied forbidden unauthorised unauthorized unsupported
		unverified verified present absent gone invalid incomplete complete wrongly correctly
		in`) {
		projectPlain[w] = true
	}
}

// regionShape is a region or zone name: us-central1, europe-west4, us-east1-b.
var regionShape = regexp.MustCompile(`^[a-z]+-[a-z]+[0-9]+(?:-[a-z])?$`)

// projectLabel are the words that say the next word is the project's name.
var projectLabel = map[string]bool{"id": true, "ids": true, "number": true, "name": true, "named": true, "called": true}

// projectCopula are the words after which the next word is the project's
// name or id, whatever its shape, unless it is a plain word.
var projectCopula = map[string]bool{"is": true, "was": true, "are": true, "were": true, "named": true, "called": true, "id": true}

const projectSeparators = "\t\n\r :=#\"'`([\\"

// idShaped reports whether a word, met after plain words, reads as a project
// id or number: five or more digits alone, or digits among its letters, or two
// or more of - _ . joining its parts.
func idShaped(w string) bool {
	if strings.Trim(w, "0123456789") == "" {
		return len(w) >= 5
	}
	if regionShape.MatchString(w) || strings.HasPrefix(w, "gemini-") {
		return false
	}
	return strings.ContainsAny(w, "0123456789") || strings.Count(w, "-")+strings.Count(w, "_")+strings.Count(w, ".") >= 2
}

// scanProjectWords withholds the value that follows the word project in
// prose: right after it (a quote, bracket, = or : between), or after a few
// plain words, when the plain words name it (project id X, project named X),
// a colon introduces it (Project not found: X), or it reads as an id.
func scanProjectWords(text string) string {
	var b strings.Builder
	last := 0
	for _, loc := range projectToken.FindAllStringIndex(text, -1) {
		if loc[0] < last {
			continue
		}
		pos, plainSeen, labelled, colon, after := loc[1], 0, false, false, false
		for tries := 0; tries < 6; tries++ {
			start := pos
			for pos < len(text) && strings.IndexByte(projectSeparators, text[pos]) >= 0 {
				if text[pos] == ':' || text[pos] == '=' {
					colon = true
				}
				pos++
			}
			if pos == start || pos-start > 6 {
				break
			}
			tok := valueToken.FindString(strings.ToLower(text[pos:]))
			if tok == "" {
				break
			}
			low := strings.ToLower(tok)
			if projectPlain[low] || projectLabel[low] {
				plainSeen++
				labelled = labelled || projectLabel[low]
				after = projectCopula[low]
				pos += len(tok)
				continue
			}
			end := pos + len(tok)
			scoped := ""
			if strings.Contains(tok, ".") {
				scoped = scopedTail.FindString(text[end:])
			}
			if hostName.MatchString(low) && scoped == "" {
				break
			}
			if plainSeen == 0 || labelled || colon || after || scoped != "" || idShaped(low) {
				b.WriteString(text[last:pos])
				b.WriteString("<redacted>")
				last = end + len(scoped)
			}
			break
		}
	}
	b.WriteString(text[last:])
	return b.String()
}

// withoutNearbyNumbers withholds each run of five or more digits that stands
// within 120 bytes after the word project, to the end of its sentence.
func withoutNearbyNumbers(text string) string {
	type span struct{ from, to int }
	var hide []span
	for _, loc := range projectToken.FindAllStringIndex(text, -1) {
		end := min(len(text), loc[1]+120)
		// A digit run the window's edge falls inside goes to its end.
		for end < len(text) && end > loc[1] && text[end] >= '0' && text[end] <= '9' && text[end-1] >= '0' && text[end-1] <= '9' {
			end++
		}
		w := text[loc[1]:end]
		if e := sentenceEnd.FindStringIndex(w); e != nil {
			w = w[:e[0]+1]
		}
		for _, d := range longNumber.FindAllStringIndex(w, -1) {
			hide = append(hide, span{loc[1] + d[0], loc[1] + d[1]})
		}
	}
	if len(hide) == 0 {
		return text
	}
	slices.SortFunc(hide, func(a, b span) int { return a.from - b.from })
	var b strings.Builder
	last := 0
	for _, h := range hide {
		if h.to <= last {
			continue
		}
		b.WriteString(text[last:max(last, h.from)])
		b.WriteString("<redacted>")
		last = h.to
	}
	b.WriteString(text[last:])
	return b.String()
}

// withoutProject is text with the project it names withheld: every
// projects/<segment>, every project_number:<digits>, a project number said in
// words, and the project this connection's own base address carries.
func withoutProject(text, basePathOf string) string {
	text = projectPath.ReplaceAllString(text, "projects/<redacted>")
	text = projectNumber.ReplaceAllString(text, "${1}<redacted>")
	text = projectObject.ReplaceAllStringFunc(text, func(m string) string {
		sub := projectObject.FindStringSubmatch(m)
		return sub[1] + objectMember.ReplaceAllString(sub[2], "${1}<redacted>") + sub[3]
	})
	text = scanProjectWords(text)
	text = projectEncoded.ReplaceAllString(text, "${1}<redacted>")
	text = projectKeyed.ReplaceAllString(text, "${1}<redacted>")
	text = projectParam.ReplaceAllString(text, "${1}<redacted>")
	text = projectID.ReplaceAllString(text, "${1}<redacted>")
	text = projectList.ReplaceAllString(text, "${1}<redacted>")
	text = projectMember.ReplaceAllStringFunc(text, func(m string) string {
		sub := projectMember.FindStringSubmatch(m)
		v := strings.ToLower(sub[2])
		if projectPlain[v] {
			return m
		}
		// A quota dimension (per_project_per_base_model: <model>) names what
		// is limited, not a project: only a long number in it is withheld.
		if strings.Contains(strings.ToLower(sub[1]), "per_project") && !(strings.Trim(v, "0123456789") == "" && len(v) >= 5) {
			return m
		}
		return sub[1] + "<redacted>"
	})
	text = projectLegacyPath.ReplaceAllString(text, "${1}<redacted>")
	text = agentNumber.ReplaceAllString(text, "service-<redacted>${1}")
	text = numberAccount.ReplaceAllString(text, "<redacted>${1}")
	text = cloudSQLAgent.ReplaceAllString(text, "<redacted>")
	text = workloadIdentity.ReplaceAllString(text, "<redacted>")
	text = iamAddress.ReplaceAllString(text, "${1}<redacted>${2}")
	text = appspotUser.ReplaceAllString(text, "<redacted>${1}")
	text = oauthClient.ReplaceAllString(text, "<redacted>${1}")
	text = withoutNearbyNumbers(text)
	if m := basePath.FindStringSubmatch(basePathOf); m != nil && len(m[1]) >= 3 {
		text = regexp.MustCompile(`(?i)`+regexp.QuoteMeta(m[1])).ReplaceAllString(text, "<redacted>")
	}
	return text
}

// keyRefusal reports whether a refusal at status is the key's: 401, 403, or
// a 400 whose body names the key invalid.
func keyRefusal(status int, invalid bool) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden || (status == http.StatusBadRequest && invalid)
}

// hint is what a refusal at status adds, so the person knows where to look;
// keyRefused is whether the refusal was the key's, read from the body as it came.
func hint(status int, keyRefused bool) string {
	switch {
	case keyRefused:
		return "the key was refused: a Vertex API key works only on Vertex's own address, for the project and location its organisation enabled it for"
	case status == http.StatusNotFound:
		return "there is no such model at this project and location"
	case status == http.StatusTooManyRequests:
		return "the quota is spent; retry later, or raise the quota"
	case status >= 500 && status <= 599:
		return "Vertex failed on its side; retry later"
	}
	return ""
}

// keyInvalid reports whether a Google error body's details name the key as
// invalid (an ErrorInfo whose reason is API_KEY_INVALID), which Google's
// APIs answer with 400 rather than 401 (dcn-2612100802431578).
func keyInvalid(body string) bool {
	var env struct {
		Error struct {
			Details []struct {
				Reason string `json:"reason"`
			} `json:"details"`
		} `json:"error"`
	}
	if json.Unmarshal([]byte(body), &env) != nil {
		return false
	}
	return slices.ContainsFunc(env.Error.Details, func(d struct {
		Reason string `json:"reason"`
	}) bool {
		return d.Reason == "API_KEY_INVALID"
	})
}

// part, turn and request are the generateContent request body.
type part struct {
	Text string `json:"text"`
}

type turn struct {
	Role  string `json:"role,omitempty"`
	Parts []part `json:"parts"`
}

type request struct {
	SystemInstruction *turn                      `json:"systemInstruction,omitempty"`
	Contents          []turn                     `json:"contents"`
	GenerationConfig  map[string]json.RawMessage `json:"generationConfig,omitempty"`
}

// render builds the request body: the instructions as the system
// instruction, the input as one user turn, and each setting as its
// generationConfig field, refused unless the protocol takes it.
func render(req modelapi.Request) ([]byte, error) {
	r, err := build(req)
	if err != nil {
		return nil, err
	}
	return json.Marshal(r)
}

// build is the request render marshals, refused as render refuses it.
func build(req modelapi.Request) (request, error) {
	switch {
	case strings.TrimSpace(req.Model) == "":
		return request{}, errors.New(prefix + ": the request names no model; the adapter asks for the model it is given, and it was given none")
	case !ValidModel(req.Model):
		return request{}, fmt.Errorf("%s: model %q is not a Vertex model id (letters, digits, '.', '_' and '-', at most 128); it goes into the request's path, so it is refused before the call",
			prefix, termsafe.Sanitize(modelapi.Bound(req.Model)))
	}
	r := request{Contents: []turn{{Role: "user", Parts: []part{{Text: req.Brief.Input}}}}}
	if req.Brief.Instructions != "" {
		r.SystemInstruction = &turn{Parts: []part{{Text: req.Brief.Instructions}}}
	}
	keys := make([]string, 0, len(req.Settings))
	for k := range req.Settings {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		field, ok := settingField[k]
		if !ok {
			return request{}, fmt.Errorf("%s: setting %q is not one the vertex adapter accepts (%s); it is refused before the call, never dropped",
				prefix, termsafe.Sanitize(modelapi.Bound(k)), strings.Join(AcceptedSettings(), ", "))
		}
		v := req.Settings[k]
		if !json.Valid(v) {
			return request{}, fmt.Errorf("%s: setting %s is not JSON", prefix, k)
		}
		if k == "stop" {
			var err error
			if v, err = stopSequences(v); err != nil {
				return request{}, err
			}
		}
		if r.GenerationConfig == nil {
			r.GenerationConfig = map[string]json.RawMessage{}
		}
		r.GenerationConfig[field] = v
	}
	return r, nil
}

// stopSequences is a stop setting as Vertex takes it: a list of at most
// MaxStopSequences strings, a single string being a list of one.
func stopSequences(v json.RawMessage) (json.RawMessage, error) {
	var one string
	if json.Unmarshal(v, &one) == nil {
		return json.Marshal([]string{one})
	}
	var many []string
	if json.Unmarshal(v, &many) != nil {
		return nil, errors.New(prefix + ": setting stop is not a string or a list of strings")
	}
	if len(many) > MaxStopSequences {
		return nil, fmt.Errorf("%s: setting stop has %d sequences; Vertex takes at most %d", prefix, len(many), MaxStopSequences)
	}
	return v, nil
}

// wire is the client's errors' wording, from its fields as they stand: the
// seam's shared wire, under this adapter's prefix, with the client's keyed
// scrubber and the limits its calls run under (the zero Wire scrubs nothing,
// so every field is set).
func (c *Client) wire() modelapi.Wire {
	return modelapi.Wire{Prefix: prefix, Host: c.host, Scrubber: c.errs,
		Total: c.timeout, FirstByte: c.firstByte, Idle: c.idle, ErrorWait: c.errorWait}
}

// fail is every error the client returns: prefixed, and scrubbed of the key
// a last time, whatever built it.
func (c *Client) fail(msg string) error { return c.wire().Fail(msg) }
