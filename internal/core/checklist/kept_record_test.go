package checklist_test

import (
	"encoding/json"
	"path"
	"testing"
)

// kept_record_test.go — how the tests lay the record of what is still to be
// told.

// keptEntry is one file the record names, what it is, and the entries it is
// about. A name with a folder in it that is not the tier's is written whole.
type keptEntry struct {
	kind, file string
	ids        []string
}

// recordOf is the record's bytes for entries.
func recordOf(t *testing.T, entries ...keptEntry) []byte {
	t.Helper()
	files := []map[string]any{}
	for _, e := range entries {
		name := e.file
		if path.Clean(name) == name && path.Dir(name) == ".abcd/.work.local" {
			name = path.Base(name)
		}
		file := map[string]any{"name": name, "kind": e.kind}
		if len(e.ids) > 0 {
			file["ids"] = e.ids
		}
		files = append(files, file)
	}
	data, err := json.Marshal(map[string]any{"schema": "abcd/checklist-untold/v1", "files": files})
	if err != nil {
		t.Fatal(err)
	}
	return data
}
