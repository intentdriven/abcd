package vertexai

import (
	"strings"
	"testing"
)

// The values below are invented: runs of digits and a made-up id.
const (
	fakeNumber = "123456789012"
	fakeID     = "other-id-77"
	fakeWord   = "acmereviews"
)

// More shapes in which a project number or id turns up in provider error text.
func TestMoreProjectShapesAreWithheld(t *testing.T) {
	filler := strings.Repeat("x", 45)
	for name, text := range map[string]string{
		"is then id":               "project is " + fakeID + " and it is off",
		"with id then letters":     "project with id " + fakeWord + " is off",
		"not found colon id":       "Project not found: " + fakeID,
		"not found colon letters":  "Project not found: " + fakeWord,
		"named then id":            "project named " + fakeID + " is off",
		"named then letters":       "project named " + fakeWord + " is off",
		"plural prose":             "projects " + fakeID + " and the rest are off",
		"plural number":            "projects " + fakeNumber + ", 000000000000 are off",
		"number past a digit word": "project us-central1 quota is spent for " + fakeNumber,
		"number after model":       "project gemini-2.5-pro limit " + fakeNumber,
		"number past forty chars":  "project " + filler + " " + fakeNumber,
		"upper path":               "see Projects/" + fakeNumber + "/locations/global",
		"shout path":               "see PROJECTS/" + fakeID + "/locations/global",
		"legacy upper path":        "see https://console.example.com/Project/" + fakeID + "/overview",
		"encoded agent":            "caller service-" + fakeNumber + "%40gcp-sa-aiplatform.iam.gserviceaccount.com lacks the role",
		"encoded iam":              "reviewer%40" + fakeID + ".iam.gserviceaccount.com lacks the role",
		"encoded number key":       "details project_number%3A" + fakeNumber + " end",
		"double encoded path":      "see projects%252F" + fakeNumber + " end",
		"double encoded id":        "see projects%252F" + fakeID + " end",
		"cloudservices":            fakeNumber + "@cloudservices.gserviceaccount.com lacks the role",
		"cloudbuild":               fakeNumber + "@cloudbuild.gserviceaccount.com lacks the role",
		"compute":                  fakeNumber + "-compute@developer.gserviceaccount.com lacks the role",
		"any number local part":    fakeNumber + "@whatever.gserviceaccount.com lacks the role",
		"encoded any local part":   fakeNumber + "%40cloudservices.gserviceaccount.com lacks the role",
		"service n":                "service-" + fakeNumber + "@gcp-sa-x.iam.gserviceaccount.com lacks the role",
		"oauth client":             "client " + fakeNumber + "-abcdef0123456789abcdef.apps.googleusercontent.com refused",
		"domain scoped id":         "reviewer@" + fakeID + ".example.com.iam.gserviceaccount.com lacks the role",
		"domain scoped id dot":     "reviewer@example.com." + fakeID + ".iam.gserviceaccount.com lacks the role",
	} {
		got := withoutProject(text, "")
		for _, named := range []string{fakeNumber, fakeID, fakeWord, "000000000000", "abcdef0123456789abcdef"} {
			if strings.Contains(got, named) {
				t.Errorf("%s: %q still names %q: %q", name, text, named, got)
			}
		}
	}
}

// The base's own project is withheld whatever its case.
func TestTheBaseProjectIsWithheldInAnyCase(t *testing.T) {
	got := withoutProject("quota for "+strings.ToUpper(fakeWord)+" is spent and "+fakeWord, "/v1/projects/"+fakeWord+"/locations/global")
	if strings.Contains(strings.ToLower(got), fakeWord) {
		t.Errorf("the base project survives: %q", got)
	}
}

// Contractions and the plain words around a project stay readable, and so do
// model names, regions and short numbers.
func TestPlainWordsModelsRegionsAndShortNumbersStay(t *testing.T) {
	for _, s := range []string{
		"project doesn't exist",
		"the project isn't enabled",
		"the project wasn't found",
		"the project won't serve this model",
		"the project couldn't be read",
		"the projects aren't ready",
		"project hasn't got billing",
		"project didn't answer",
		"the project cannot use settings that dedupe settings",
		"per_project_per_base_model: gemini-2.5-pro",
		"per_project_per_base_model: model",
		"for this project: enable billing",
		"model gemini-2.5-flash in us-central1 failed after 429 tries at 2024-08-06",
		"project is disabled. Request 1234567 failed",
		"the project is in europe-west4, retry in 30 seconds",
	} {
		if got := withoutProject(s, ""); got != s {
			t.Errorf("%q became %q", s, got)
		}
	}
}

// An id or a number after a colon is still withheld there.
func TestAMemberStillWithholdsAnIDOrNumber(t *testing.T) {
	for _, s := range []string{
		"quota_project: " + fakeID,
		"for this project: " + fakeID,
		"for this project: " + fakeNumber,
		"per_project_per_base_model: " + fakeNumber,
	} {
		got := withoutProject(s, "")
		if strings.Contains(got, fakeID) || strings.Contains(got, fakeNumber) {
			t.Errorf("%q became %q", s, got)
		}
	}
}

// The number window ends with the sentence.
func TestAProjectNumberWindowEndsWithTheSentence(t *testing.T) {
	s := "The project is disabled. Request 1234567 failed"
	if got := withoutProject(s, ""); got != s {
		t.Errorf("%q became %q", s, got)
	}
}

// A scrub that breaks the body's JSON does not hide that the key was refused:
// the refusal is read from the body as it came.
func TestAKeyRefusalIsReadBeforeTheScrub(t *testing.T) {
	body := `{"error":{"code":400,"message":"API key not valid","details":[{"metadata":{"projectIds":["` + fakeID + `"]}},{"reason":"API_KEY_INVALID"}]}}`
	f := newFake(t, serveStatus(400, body))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil {
		t.Fatal("no error")
	}
	if !strings.Contains(err.Error(), "the key was refused") {
		t.Errorf("the key hint is lost: %v", err)
	}
	if strings.Contains(err.Error(), fakeID) {
		t.Errorf("the error names the project: %v", err)
	}
}
