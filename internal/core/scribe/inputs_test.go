package scribe

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func TestOutputTypeCarriesOutputSchemaVersion(t *testing.T) {
	if want := "/" + strconv.Itoa(OutputSchemaVersion); !strings.HasSuffix(OutputType, want) {
		t.Errorf("OutputType %q does not end in %q, the version the input registry names", OutputType, want)
	}
}

func TestOutputExamplePassesCheck(t *testing.T) {
	if err := CheckOutput(t.TempDir(), []byte(OutputExample)); err != nil {
		t.Fatalf("OutputExample: %v", err)
	}
	if err := CheckOutput(t.TempDir(), []byte(strings.Replace(OutputExample, `"refusals"`, `"refused"`, 1))); err == nil {
		t.Error("CheckOutput accepted a key the scribe may not author")
	}
}

// TestParkedDocumentsRefuseAStrayCloserAfterTheDocument: a parked manifest or
// context followed by a stray '}' or ']', and anything after it, carries
// trailing content, and is refused rather than read as the document alone.
func TestParkedDocumentsRefuseAStrayCloserAfterTheDocument(t *testing.T) {
	root := t.TempDir()
	manifest, err := json.Marshal(Manifest{Type: ManifestType, SchemaVersion: SchemaVersion})
	if err != nil {
		t.Fatal(err)
	}
	contextDoc, err := json.Marshal(Context{Type: ContextType, SchemaVersion: SchemaVersion})
	if err != nil {
		t.Fatal(err)
	}
	decoders := []struct {
		name   string
		doc    []byte
		decode func([]byte) error
	}{
		{"manifest", manifest, func(b []byte) error { _, err := decodeManifest(b, root); return err }},
		{"context", contextDoc, func(b []byte) error { _, err := decodeContext(b, root); return err }},
	}
	for _, d := range decoders {
		t.Run(d.name, func(t *testing.T) {
			if err := d.decode(d.doc); err != nil {
				t.Fatalf("precondition: the %s does not decode: %v", d.name, err)
			}
			for _, tail := range []string{`}`, `]`, "}\n" + string(d.doc)} {
				err := d.decode([]byte(string(d.doc) + tail))
				if err == nil || !strings.Contains(err.Error(), "trailing content") {
					t.Errorf("the %s followed by %q: err = %v, want it refused as trailing content", d.name, tail, err)
				}
			}
		})
	}
}
