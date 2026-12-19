package vertexai

import (
	"strings"
	"testing"
)

// An error inside an answer Vertex called 200 (a stream event's or a JSON
// body's error member, a blocked prompt's message) reaches a terminal as well
// as a 403 does, so the project is withheld from it too.
func TestAnErrorInsideA200AnswerNamesNoProject(t *testing.T) {
	quota := `{"error":{"code":429,"message":"Quota exceeded for consumer 'project_number:424242424242' and projects/other-id-77"}}`
	blocked := `{"promptFeedback":{"blockReason":"OTHER","blockReasonMessage":"blocked for project 424242424242 (project other-id-77)"}}`
	for name, serve := range map[string]func() *fake{
		"stream error":  func() *fake { return newFake(t, serveSSE(sse(quota))) },
		"json error":    func() *fake { return newFake(t, serveStatus(200, quota)) },
		"blocked":       func() *fake { return newFake(t, serveSSE(sse(blocked))) },
		"json blocked":  func() *fake { return newFake(t, serveStatus(200, blocked)) },
		"after content": func() *fake { return newFake(t, serveSSE(sse(answer("part", ""), quota))) },
	} {
		f := serve()
		_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
		if err == nil {
			t.Errorf("%s: no error", name)
			continue
		}
		for _, leak := range []string{"424242424242", "other-id-77"} {
			if strings.Contains(err.Error(), leak) {
				t.Errorf("%s: the error names %q: %v", name, leak, err)
			}
		}
	}
}

// A project said in quotes or in words is withheld, whatever it is called,
// not only the one the block's own address names.
func TestAProjectSaidInQuotesOrWordsIsWithheld(t *testing.T) {
	for _, msg := range []string{
		"Project '424242424242' not found",
		"Project \\\"424242424242\\\" not found",
		"the caller has no access to project other-id-77",
		"Project 'other-id-77' not found",
		"see projects/other-id-77/locations/global",
		"Project `424242424242` is not allowed to use Publisher Model x",
		"denied for project (424242424242)",
		"denied (project=other-id-77)",
		"project acmereviews is not enabled",
		"see %3Fproject%3Dother-id-77 and projects%2F424242424242",
		"Project [other-id-77] not found",
	} {
		f := newFake(t, serveStatus(404, `{"error":{"code":404,"message":"`+msg+`"}}`))
		_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
		if err == nil {
			t.Fatalf("%q: no error", msg)
		}
		for _, leak := range []string{"424242424242", "other-id-77", "acmereviews"} {
			if strings.Contains(err.Error(), leak) {
				t.Errorf("%q: the error names %q: %v", msg, leak, err)
			}
		}
	}
}

// The project is withheld before the message is bounded, so a cut cannot leave
// the front of a number the pattern no longer sees whole.
func TestACutCannotLeaveAFragmentOfTheProject(t *testing.T) {
	pad := strings.Repeat("x", 200-len(" project 4242"))
	f := newFake(t, serveStatus(403, `{"error":{"code":403,"message":"`+pad+` project 424242424242 is disabled"}}`))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil {
		t.Fatal("no error")
	}
	if strings.Contains(err.Error(), "4242") {
		t.Fatalf("a fragment of the project number stayed: %v", err)
	}
}
