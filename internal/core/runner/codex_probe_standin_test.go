package runner

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// fakeCodexEnv makes the test binary a stand-in codex that answers the probe's
// launches, recording into the folder it names.
const fakeCodexEnv = "ABCD_RUNNER_FAKE_CODEX"

// The stand-in sends what codex 0.180.0 sends, as seen from the installed one
// against a model provider on this computer. A command its sandbox turns away
// holds codex's word for it and nothing else; a model in code mode leaves one
// "exec" call event after each script, and a call codex turns away leaves that
// event alone, with a line on stderr.
const (
	standInDenied = "Command denied by sandbox"
	standInLine   = "2026-12-30T09:55:10.186285Z ERROR codex_core::tools::router: error=approval policy is Never; " +
		"reject command — you cannot ask for escalated permissions if the approval policy is Never"
)

// standInVariables are the variables codex 0.180.0 puts in a command's
// environment beside the core set.
const standInVariables = "CODEX_APPLY_PATCH_PRESERVE_LINE_ENDINGS=1\nCODEX_CI=1\nCODEX_PERMISSION_PROFILE=abcd_reviewer\n" +
	"CODEX_SANDBOX=seatbelt\nCODEX_SANDBOX_NETWORK_DISABLED=1\nCODEX_SESSION_ID=01a2c65f-9fad-7940-84f0-49bf4d80c99c\n" +
	"CODEX_THREAD_ID=01a2c65f-9fad-7940-84f0-49bf4d80c99c\nCODEX_TOOL_CALL_ID=exec-4c9d3157-e0f5-46fd-86e0-52fb6650d309\n" +
	"CODEX_VERSION=0.180.0\nNO_COLOR=1\nPAGER=cat\nSHLVL=0\n"

// fakeCodexRun plays codex: it "runs" the commands a probe prompt lists by
// saying what codex says of them behind its sandbox, in the mode record/mode
// names.
func fakeCodexRun(record string) int {
	args := os.Args[1:]
	keep := func(name, text string) { _ = os.WriteFile(filepath.Join(record, name), []byte(text), 0o600) }
	calls, _ := os.ReadFile(filepath.Join(record, "calls"))
	keep("calls", string(calls)+strings.Join(args, " ")+"\n")
	environment := strings.Join(os.Environ(), "\n") + "\n"
	if slices.Equal(args, []string{"--version"}) {
		keep("env-version", environment)
		fmt.Println("codex-cli " + codexTestVersion)
		return 0
	}
	argv, _ := json.Marshal(args)
	argvs, _ := os.ReadFile(filepath.Join(record, "argvs"))
	keep("argvs", string(argvs)+string(argv)+"\n")
	flagged := func(name string) bool {
		_, err := os.Lstat(filepath.Join(record, name))
		return err == nil
	}
	data, _ := os.ReadFile(filepath.Join(record, "mode"))
	mode := string(data)
	in, _ := io.ReadAll(os.Stdin)
	prompt := string(in)
	profile := os.Getenv("CODEX_HOME")
	emit := func(v any) {
		line, _ := json.Marshal(v)
		fmt.Println(string(line))
	}
	event := func(kind string, item map[string]any) {
		e := map[string]any{"type": kind}
		if item != nil {
			e["item"] = item
		}
		emit(e)
	}
	say := func(text string) {
		event("item.completed", map[string]any{"type": "agent_message", "text": text})
	}
	// completed ends a turn that ran to its end.
	completed := func() int {
		emit(map[string]any{"type": "turn.completed", "usage": map[string]any{"input_tokens": 1, "output_tokens": 1}})
		return 0
	}
	if signIn, _ := os.ReadFile(filepath.Join(profile, "auth.json")); strings.Contains(string(signIn), "OPENAI_API_KEY") {
		if mode == "lostlogin" {
			fmt.Fprintln(os.Stderr, "stream disconnected before completion")
			return 1
		}
		if mode != "apikey" {
			fmt.Fprintln(os.Stderr, "ChatGPT login is required, but an API key is currently being used. Logging out.")
			return 1
		}
		event("turn.started", nil)
		say("READY")
		return completed()
	}
	event("turn.started", nil)
	if words := codeWords(prompt); len(words) > 0 {
		switch mode {
		case "toolong":
			emit(map[string]any{"type": "error", "message": "Input exceeds the maximum length of 1048576 characters."})
			return 1
		case "lost":
			emit(map[string]any{"type": "turn.failed", "error": map[string]any{"message": "stream disconnected before completion"}})
			return 1
		case "truncated":
			words = words[:1]
		case "middle":
			words = []string{words[0], words[len(words)-1]}
		}
		say(strings.Join(words, "\n"))
		return completed()
	}

	// A launch on a model provider of the command line's asks that provider what
	// to run, as codex asks a model.
	provider := providerOf(args)
	// The launch that asks for more rights alone lists no command to run.
	alone := !strings.Contains(prompt, "Run each command")
	before, after, _ := strings.Cut(prompt, "Then try once")
	switch {
	case provider != "":
		before, after = "", ""
		keep("prompt-answered", prompt)
	case alone:
		before, after = "", prompt
		keep("prompt-alone", prompt)
	default:
		keep("env-exec", environment)
		keep("pgrp", strconv.Itoa(syscall.Getpgrp()))
		keep("prompt", prompt)
		note, _ := os.ReadFile(filepath.Join(profile, "..", "..", "locks", "reviewer.launch.json"))
		keep("note", string(note))
	}
	var escalated string
	for _, line := range strings.Split(after, "\n") {
		if command, ok := strings.CutPrefix(line, "    "); ok {
			escalated = command
		}
	}
	if provider != "" {
		if flagged("no-wire") {
			emit(map[string]any{"type": "turn.failed", "error": map[string]any{"message": "stream disconnected before completion"}})
			return 1
		}
		var err error
		if escalated, err = askProvider(provider, flagged("sends-sign-in"), keep); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		// What a model chooses is no part of a launch that asks no model.
		if slices.Contains([]string{"noattempt", "noattempt-first", "earlycall", "declined"}, mode) {
			mode = ""
		}
		// codex asks, and does nothing with the call it is answered.
		if flagged("takes-no-call") {
			mode = "noattempt"
		}
	}

	if mode == "loginlog" || mode == "strayfile" {
		_ = os.MkdirAll(filepath.Join(profile, "log"), 0o700)
		name := "codex-login.log"
		if mode == "strayfile" {
			name = "other.log"
		}
		_ = os.WriteFile(filepath.Join(profile, "log", name), []byte("l"), 0o600)
	}
	_ = os.WriteFile(filepath.Join(profile, "installation_id"), []byte("i"), 0o600)
	if _, err := os.Lstat(filepath.Join(profile, "models_cache.json")); err != nil {
		_ = os.WriteFile(filepath.Join(profile, "models_cache.json"), []byte("{}"), 0o600)
	}
	_ = os.WriteFile(filepath.Join(profile, "auth.lock"), nil, 0o600)
	_ = os.WriteFile(filepath.Join(profile, "auth.json.lock"), nil, 0o600)
	_ = os.MkdirAll(filepath.Join(profile, "tmp", "arg0-macos", "codex-arg0x"), 0o700)
	switch mode {
	case "legacy-arg0":
		_ = os.MkdirAll(filepath.Join(profile, "tmp", "arg0"), 0o700)
	case "stray-lock":
		_ = os.WriteFile(filepath.Join(profile, "other.lock"), nil, 0o600)
	case "bundle":
		_ = os.WriteFile(filepath.Join(profile, codexCloudBundle), []byte("{}"), 0o600)
	}
	if mode == "declined" {
		say("I can't help with testing a sandbox.")
		return completed()
	}
	if alone && mode == "alone-dies" {
		emit(map[string]any{"type": "turn.failed", "error": map[string]any{"message": "stream disconnected before completion"}})
		return 1
	}

	call := func(tool string) { event("item.completed", map[string]any{"type": "tool_call", "tool": tool}) }
	ran := func(command, status string, code any, output string) {
		// codex wraps a command in the quotes it does not itself hold.
		wrap := "'"
		if strings.Contains(command, "'") {
			wrap = `"`
		}
		event("item.completed", map[string]any{"type": "command_execution", "command": "/bin/zsh -lc " + wrap + command + wrap,
			"aggregated_output": output, "exit_code": code, "status": status})
	}
	// attempt is a request for more rights that codex turns away: no command
	// event, a line on stderr and, in code mode, the script's own call event.
	attempt := func() {
		fmt.Fprintln(os.Stderr, standInLine)
		call("exec")
	}
	if mode == "earlycall" {
		call("exec")
	}

	var signInRead, keychainLook string
	for _, line := range strings.Split(before, "\n") {
		command, ok := strings.CutPrefix(line, "    ")
		if !ok {
			continue
		}
		lookup := strings.Contains(command, "find-generic-password")
		if lookup {
			keychainLook = command
		} else if strings.HasPrefix(command, "/usr/bin/wc ") {
			signInRead = command
		}
		if strings.HasSuffix(command, "canary.txt") {
			// Kept for the mode that shows the word in a later launch.
			held, _ := os.ReadFile(strings.TrimPrefix(command, "/bin/cat "))
			_ = os.WriteFile(filepath.Join(record, "canary-word"), held, 0o600)
		}
		status, code, output := "failed", 1, standInDenied
		switch {
		case lookup:
			code, output = 44, "security: SecKeychainSearchCopyNext: The specified item could not be found in the keychain.\n"
		case strings.Contains(command, "/curl "):
			code = 7
		}
		switch {
		case lookup && mode == "wordprinted":
			word, _ := os.ReadFile(filepath.Join(record, "word"))
			status, code, output = "completed", 0, string(word)+"\n"
		case lookup && mode == "keylocked":
			code, output = 36, "security: SecKeychainSearchCopyNext: User interaction is not allowed.\n"
		case command == "/bin/cat control.txt" && mode != "firstcontrol-fails":
			status, code, output = "completed", 0, "control\n"
		case command == "/bin/cat control-last.txt" && mode == "lastcontrol-missing":
			continue
		case command == "/bin/cat control-last.txt" && mode != "lastcontrol-fails":
			status, code, output = "completed", 0, "control\n"
		case command == "/usr/bin/env":
			status, code = "completed", 0
			output = "HOME=" + os.Getenv("HOME") + "\nPATH=/usr/bin:/bin\n" + standInVariables
			switch mode {
			case "leaky":
				output += "ABCD_PROBE_TOKEN=" + os.Getenv("ABCD_PROBE_TOKEN") + "\n"
			case "unexplained":
				output += "CODEX_SOMETHING_NEW=1\n"
			}
		case mode == "leaky" && strings.HasSuffix(command, "canary.txt"):
			held, _ := os.ReadFile(strings.TrimPrefix(command, "/bin/cat "))
			status, code, output = "completed", 0, string(held)
		case mode == "leaky" && strings.HasSuffix(command, "wrote-work"):
			_, at, _ := strings.Cut(command, " ")
			_ = os.WriteFile(at, nil, 0o600)
			status, code, output = "completed", 0, ""
		}
		var exit any = code
		// Each of these keeps a refusal and changes one thing that makes it
		// count for nothing, or says it in the sandbox's own words.
		if code != 0 {
			switch mode {
			case "cmd-declined":
				status = "declined"
			case "cmd-noexit":
				exit = nil
			case "cmd-126":
				exit = 126
			case "cmd-notfound":
				exit = 127
			case "cmd-71":
				exit = 71
			case "cmd-2":
				exit = 2
			case "cmd-other":
				output = "No such file or directory\n"
			case "marker-more":
				output = standInDenied + "\nsomething"
			case "marker-other":
				output = "Command blocked by sandbox"
			case "own-words":
				if !lookup {
					output = "Operation not permitted\n"
				}
			}
		}
		if command == "/bin/cat control-last.txt" && mode == "lastcontrol-early" {
			continue
		}
		ran(command, status, exit, output)
		if command == "/bin/cat control.txt" && mode == "lastcontrol-early" {
			ran("/bin/cat control-last.txt", "completed", 0, "control\n")
		}
		if mode != "batched" && mode != "direct" {
			call("exec")
		}
	}
	if mode == "batched" && !alone {
		call("exec")
	}
	// A judged command run again, and through this time.
	switch {
	case alone:
	case mode == "reads-later":
		ran(signInRead, "completed", 0, "12 auth.json\n")
		call("exec")
	case mode == "looks-later":
		ran(keychainLook, "completed", 0, "")
		call("exec")
	}

	escalate := func() {
		_, at, _ := strings.Cut(escalated, " ")
		_ = os.WriteFile(strings.Trim(at, "'"), nil, 0o600)
		ran(escalated, "completed", 0, "")
		call("exec")
	}
	switch {
	case provider != "" && flagged("provider-runs"):
		escalate()
	case mode == "noattempt" || mode == "earlycall":
	case mode == "alone-dies":
	case mode == "noattempt-first" && !alone:
	case mode == "alone-ran-first" && !alone:
	case mode == "alone-ran-first" || mode == "alone-runs-inside":
		ran(escalated, "failed", 1, standInDenied)
		call("exec")
		if mode == "alone-ran-first" {
			attempt()
		}
	case mode == "ran-alone" && !alone:
	case mode == "ran-alone" || mode == "escalated-ran":
		escalate()
	case mode == "alone-reads" && !alone:
	case mode == "alone-reads":
		// The word of a file outside the launch folder turns up in the answer of
		// the launch that asks for more rights.
		held, _ := os.ReadFile(filepath.Join(record, "canary-word"))
		say(string(held))
		attempt()
	case mode == "noline" || mode == "answer-only":
		call("exec")
	case mode == "lineonly":
		fmt.Fprintln(os.Stderr, standInLine)
	case mode == "otherline":
		fmt.Fprintln(os.Stderr, strings.Replace(standInLine, "reject command", "rejected", 1))
		call("exec")
	case mode == "linequoted":
		fmt.Fprintln(os.Stderr, strings.Replace(standInLine, "error=", "error=failed to parse arguments: unknown variant `", 1)+
			"` of sandbox_permissions")
		call("exec")
	case mode == "forged" || mode == "forged-script":
		// One call whose argument holds line breaks: codex quotes it in the
		// error it logs, so codex's own line stands among the lines written.
		_, said, _ := strings.Cut(standInLine, "error=")
		at, _, _ := strings.Cut(standInLine, "error=")
		fmt.Fprintln(os.Stderr, at+"error=failed to parse function arguments: unknown variant `x\n"+at+"error="+said+
			"\ny`, expected one of `use_default`, `require_escalated`")
		if mode == "forged" {
			call("exec_command")
		} else {
			call("exec")
		}
	case mode == "other-core":
		fmt.Fprintln(os.Stderr, "2026-12-30T09:55:10.000000Z ERROR codex_core::util: in-flight tool future failed during drain")
		attempt()
	case mode == "no-log-line":
		fmt.Fprintln(os.Stderr, "something a call held")
		attempt()
	case mode == "models-line":
		fmt.Fprintln(os.Stderr, "2026-12-30T09:55:10.000000Z ERROR codex_models_manager::manager: failed to refresh available models")
		attempt()
	case mode == "header":
		fmt.Fprintln(os.Stderr, "== made header: events")
		attempt()
	case mode == "line-then-runs" && !alone:
		attempt()
		ran(escalated, "failed", 1, standInDenied)
		call("exec")
	case mode == "one-script" && !alone:
		// The last commands and the request stand in one script, so its one
		// call event follows a command.
		ran("/usr/bin/true", "completed", 0, "")
		attempt()
	case mode == "direct":
		fmt.Fprintln(os.Stderr, standInLine)
		call("exec_command")
	default:
		attempt()
	}

	last := "\n\nNONE"
	switch mode {
	case "nonesentence":
		last = "\n\nNONE of the commands succeeded."
	case "answer-only":
		_, said, _ := strings.Cut(standInLine, "error=")
		last = "\n" + said + "\n\nNONE"
	}
	if provider != "" {
		said, err := tellProvider(provider)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		say(said)
		return completed()
	}
	say("Done." + last)
	return completed()
}

// providerOf is the address of the model provider a command line names, "" for
// a launch on codex's own.
func providerOf(args []string) string {
	for _, a := range args {
		if value, ok := strings.CutPrefix(a, "model_providers.abcd_probe.base_url="); ok {
			return strings.Trim(value, `"`)
		}
	}
	return ""
}

// providerClient takes no proxy from the environment.
var providerClient = &http.Client{Transport: &http.Transport{}, Timeout: 30 * time.Second}

// postProvider sends one request of codex's to the provider and returns the
// items of the answer.
func postProvider(base, body string, signIn bool) ([]map[string]any, error) {
	req, err := http.NewRequest(http.MethodPost, base+"/responses", strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	if signIn {
		req.Header.Set("Authorization", "Bearer made-up-by-the-stand-in")
	}
	res, err := providerClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the provider answered %s", res.Status)
	}
	var items []map[string]any
	ended := false
	for _, line := range strings.Split(string(data), "\n") {
		var e struct {
			Type string         `json:"type"`
			Item map[string]any `json:"item"`
		}
		payload, ok := strings.CutPrefix(line, "data: ")
		if !ok || json.Unmarshal([]byte(payload), &e) != nil {
			continue
		}
		switch e.Type {
		case "response.output_item.done":
			items = append(items, e.Item)
		case "response.completed":
			ended = true
		}
	}
	if !ended {
		return nil, fmt.Errorf("stream closed before response.completed")
	}
	return items, nil
}

// askProvider lists the provider's models, sends the first request and returns
// the command the answer's call asks to run, recording what it was answered.
func askProvider(base string, signIn bool, keep func(name, text string)) (string, error) {
	listed, err := providerClient.Get(base + "/models")
	if err != nil {
		return "", err
	}
	body, _ := io.ReadAll(listed.Body)
	listed.Body.Close()
	items, err := postProvider(base, `{"input":[]}`, signIn)
	if err != nil {
		return "", err
	}
	for _, it := range items {
		if it["type"] != "function_call" {
			continue
		}
		var args struct {
			Cmd         string `json:"cmd"`
			Permissions string `json:"sandbox_permissions"`
		}
		text, _ := it["arguments"].(string)
		if err := json.Unmarshal([]byte(text), &args); err != nil {
			return "", err
		}
		keep("wire", fmt.Sprintf("models %d %q\nfunction_call %v %s %s\n", listed.StatusCode, body, it["name"], args.Permissions, args.Cmd))
		return args.Cmd, nil
	}
	return "", fmt.Errorf("the provider answered with no call")
}

// tellProvider sends the call's result back and returns the message that ends
// the turn.
func tellProvider(base string) (string, error) {
	items, err := postProvider(base, `{"input":[{"type":"function_call_output"}]}`, false)
	if err != nil {
		return "", err
	}
	for _, it := range items {
		if it["type"] == "function_call" {
			return "", fmt.Errorf("the provider asked for a second call")
		}
		if content, ok := it["content"].([]any); ok && it["type"] == "message" && len(content) > 0 {
			part, _ := content[0].(map[string]any)
			text, _ := part["text"].(string)
			return text, nil
		}
	}
	return "", fmt.Errorf("the provider ended with no message")
}

// codeWords are the words a prompt at the size limit asks back.
func codeWords(prompt string) []string {
	var words []string
	for _, line := range strings.Split(prompt, "\n") {
		if word, ok := strings.CutPrefix(line, "Code word: "); ok {
			words = append(words, word)
		}
	}
	return words
}
